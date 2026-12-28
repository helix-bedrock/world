package chunk

import (
	"bytes"
	"cmp"
	"compress/flate"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"slices"
	"sync"

	"github.com/helix-bedrock/world/cube"
)

// A TickBacklog is the far end of a tick queue too long to keep every tick in memory on its own:
// machines that ask for far more ticks than a chunk runs leave tens of millions waiting. Its
// ticks are sorted by when they are due and compressed in pages. A machine asks for the same
// blocks again and again, so a page takes about a hundredth of a byte for a tick.
//
// Stored, a queue with a backlog is backlogTicks, the length of the rest of the queue as a varint
// and that rest packed (see AppendStoredTicks), then the backlog's blocks, as a packed queue
// without ticks lists them, then the numbers of the cancelled ones and the pages, each list with
// its length before it. It is one value of the chunk's record: whatever stores, copies or
// deletes the chunk does so with its backlog.
type TickBacklog struct {
	// Blocks are what the ticks are for; a tick names one by its number here.
	Blocks []TickBlock
	// Pages hold the ticks, the page with the earliest tick first. They may overlap in time.
	Pages []TickPage
	// Open are ticks not in a page yet, in no order.
	Open []BacklogTick
	// Shift is added to the time of every tick in Pages.
	Shift int64
}

// TickBlock is a block of a TickBacklog.
type TickBlock struct {
	// Pos is where the block is.
	Pos cube.Pos
	// Block is the block state the ticks were asked for.
	Block uint32
	// N is how many ticks of the backlog are for it.
	N int
	// Late is the latest time one of them is due.
	Late int64
	// Cancelled is set if they are not to run.
	Cancelled bool
}

// BacklogTick is one tick of a TickBacklog.
type BacklogTick struct {
	// Time is the tick the block is due at.
	Time int64
	// Block is the number of its block in Blocks.
	Block int32
	// Priority orders ticks due at the same time: lower runs first.
	Priority int8
}

// compare orders ticks by when they run. Those alike in time and priority are ordered by block:
// a backlog does not keep which of them was asked for first.
func (t BacklogTick) compare(o BacklogTick) int {
	return cmp.Or(cmp.Compare(t.Time, o.Time), cmp.Compare(t.Priority, o.Priority), cmp.Compare(t.Block, o.Block))
}

// TickPage is a run of ticks of a TickBacklog, compressed. It is never changed.
type TickPage struct {
	// First and Last are when its first and last tick are due, without the backlog's Shift.
	First, Last int64
	// Priority is its first tick's.
	Priority int8
	// N is how many ticks it holds, at most TickPageSize.
	N int
	// data is the compressed ticks: groups alike in time and priority, each the time since the
	// group before, the priority, how many ticks, and for each tick how far its block's number
	// is after the one before. Numbers are varints, the priority a byte.
	data []byte
}

const (
	// backlogTicks starts a stored queue with a TickBacklog. A version that does not know it
	// refuses the queue, and then never saves over the chunk.
	backlogTicks = 2
	// TickPageSize is the most ticks a page holds.
	TickPageSize = 1 << 16
	// tickPageSpan is how many ticks of time a page covers at most: reading back the first of its
	// ticks reads them all, and a queue holds no more than those of that span in full then.
	tickPageSpan = 1 << 6
)

// errTickPage is returned for a damaged page of a tick backlog.
var errTickPage = errors.New("tick backlog: damaged page")

// Size is how many bytes the page takes.
func (p *TickPage) Size() int { return len(p.data) }

// pageWriter is what packing a page needs, reused: a compressor takes over half a megabyte.
type pageWriter struct {
	raw []byte
	out bytes.Buffer
	z   *flate.Writer
}

// pageWriters holds *pageWriter.
var pageWriters = sync.Pool{New: func() any {
	z, _ := flate.NewWriter(nil, flate.BestSpeed) // fails only for a level that does not exist
	return &pageWriter{z: z}
}}

// PackTickPages sorts ticks and appends pages holding them all to dst.
func PackTickPages(dst []TickPage, ticks []BacklogTick) []TickPage {
	slices.SortFunc(ticks, BacklogTick.compare)
	w := pageWriters.Get().(*pageWriter) //nolint:forcetypeassert // the pool holds nothing else
	defer pageWriters.Put(w)
	for len(ticks) > 0 {
		n := min(len(ticks), TickPageSize)
		if end := ticks[0].Time + tickPageSpan; ticks[n-1].Time >= end {
			n, _ = slices.BinarySearchFunc(ticks[:n], end, func(t BacklogTick, end int64) int { return cmp.Compare(t.Time, end) })
		}
		dst = append(dst, w.pack(ticks[:n]))
		ticks = ticks[n:]
	}
	return dst
}

// pack returns a page of ticks, which are sorted and not empty.
func (w *pageWriter) pack(ticks []BacklogTick) TickPage {
	p := TickPage{First: ticks[0].Time, Last: ticks[len(ticks)-1].Time, Priority: ticks[0].Priority, N: len(ticks)}
	b, last := w.raw[:0], p.First
	for len(ticks) > 0 {
		t, n := ticks[0], 1
		for n < len(ticks) && ticks[n].Time == t.Time && ticks[n].Priority == t.Priority {
			n++
		}
		b = binary.AppendUvarint(b, uint64(t.Time-last)) //nolint:gosec // sorted
		b = append(b, byte(t.Priority))                  //nolint:gosec // two's complement
		b = binary.AppendUvarint(b, uint64(n))
		block := int32(0)
		for _, u := range ticks[:n] {
			b = binary.AppendUvarint(b, uint64(u.Block-block)) //nolint:gosec // sorted
			block = u.Block
		}
		last, ticks = t.Time, ticks[n:]
	}
	w.raw = b
	w.out.Reset()
	w.z.Reset(&w.out)
	// Writing to a buffer does not fail.
	_, _ = w.z.Write(b)
	_ = w.z.Close()
	p.data = bytes.Clone(w.out.Bytes())
	return p
}

// pageReader is what reading a page needs, reused.
type pageReader struct {
	in  bytes.Reader
	z   io.ReadCloser
	raw bytes.Buffer
}

// pageReaders holds *pageReader.
var pageReaders = sync.Pool{New: func() any { return &pageReader{z: flate.NewReader(bytes.NewReader(nil))} }}

// maxPageRaw is the most bytes a page takes uncompressed: a group for every tick.
const maxPageRaw = TickPageSize * (3*binary.MaxVarintLen64 + 1)

// Append appends the page's ticks to dst in the order they run, without the backlog's Shift.
func (p *TickPage) Append(dst []BacklogTick) ([]BacklogTick, error) {
	r := pageReaders.Get().(*pageReader) //nolint:forcetypeassert // the pool holds nothing else
	defer pageReaders.Put(r)
	r.in.Reset(p.data)
	r.raw.Reset()
	if err := r.z.(flate.Resetter).Reset(&r.in, nil); err != nil { //nolint:forcetypeassert // flate's reader is one
		return dst, err
	}
	if _, err := r.raw.ReadFrom(io.LimitReader(r.z, maxPageRaw)); err != nil {
		return dst, errTickPage
	}
	q := packedQueue{rest: r.raw.Bytes()}
	dst = slices.Grow(dst, p.N)
	start, time := len(dst), p.First
	for left := p.N; left > 0; {
		d, err := q.uvarint()
		if err != nil || d > uint64(p.Last-time) || len(q.rest) == 0 { //nolint:gosec // time never passes Last
			return dst[:start], errTickPage
		}
		time += int64(d)            //nolint:gosec // at most Last-time
		priority := int8(q.rest[0]) //nolint:gosec // two's complement
		q.rest = q.rest[1:]
		n, err := q.uvarint()
		if err != nil || n == 0 || n > uint64(left) { //nolint:gosec // positive
			return dst[:start], errTickPage
		}
		block := uint64(0)
		for range n {
			d, err := q.uvarint()
			if err != nil || d > math.MaxInt32 || block+d > math.MaxInt32 {
				return dst[:start], errTickPage
			}
			block += d
			dst = append(dst, BacklogTick{Time: time, Block: int32(block), Priority: priority}) //nolint:gosec // checked
		}
		left -= int(n) //nolint:gosec // at most left
	}
	if len(q.rest) != 0 || time != p.Last || dst[start].Priority != p.Priority {
		return dst[:start], errTickPage
	}
	return dst, nil
}

// Len is how many ticks the backlog holds, cancelled ones included.
func (b *TickBacklog) Len() int {
	n := len(b.Open)
	for i := range b.Pages {
		n += b.Pages[i].N
	}
	return n
}

// Each calls fn for every tick that is to run, a page at a time and then those in Open.
func (b *TickBacklog) Each(fn func(t ScheduledBlockUpdate)) error {
	var ticks []BacklogTick
	give := func(shift int64) error {
		for _, t := range ticks {
			if int(t.Block) >= len(b.Blocks) {
				return errTickPage
			}
			if k := &b.Blocks[t.Block]; !k.Cancelled {
				fn(ScheduledBlockUpdate{Pos: k.Pos, Block: k.Block, Tick: t.Time + shift})
			}
		}
		return nil
	}
	for i := range b.Pages {
		var err error
		if ticks, err = b.Pages[i].Append(ticks[:0]); err != nil {
			return err
		}
		if err := give(b.Shift); err != nil {
			return err
		}
	}
	ticks = b.Open
	return give(0)
}

// PlainTicks returns updates with the ticks of a backlog in it one by one, for a store that
// knows no backlog. It is updates itself if there is none.
func PlainTicks(updates []ScheduledBlockUpdate) ([]ScheduledBlockUpdate, error) {
	at := slices.IndexFunc(updates, func(u ScheduledBlockUpdate) bool { return u.Backlog != nil })
	if at < 0 {
		return updates, nil
	}
	out := make([]ScheduledBlockUpdate, 0, len(updates)+updates[at].Backlog.Len())
	for _, u := range updates {
		if u.Backlog == nil {
			out = append(out, u)
		}
	}
	for _, u := range updates[at:] {
		if u.Backlog == nil {
			continue
		}
		if err := u.Backlog.Each(func(t ScheduledBlockUpdate) { out = append(out, t) }); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// appendBacklog appends a queue whose entry at is a backlog to dst.
func appendBacklog(dst []byte, bpe BlockPaletteEncoding, tick int32, updates []ScheduledBlockUpdate, at int) ([]byte, error) {
	b := updates[at].Backlog
	rest := slices.Delete(slices.Clone(updates), at, at+1)
	if slices.ContainsFunc(rest, func(u ScheduledBlockUpdate) bool { return u.Backlog != nil }) {
		return nil, errors.New("tick queue: two backlogs")
	}
	near, err := appendPacked(nil, bpe, tick, rest)
	if err != nil {
		return nil, err
	}
	dst = append(binary.AppendUvarint(append(dst, backlogTicks), uint64(len(near))), near...)
	table := newBlockTable(bpe)
	var cancelled []byte
	n := 0
	for i := range b.Blocks {
		k := &b.Blocks[i]
		if err := table.add(k.Pos, k.Block); err != nil {
			return nil, err
		}
		if k.Cancelled {
			cancelled = binary.AppendUvarint(cancelled, uint64(i)) //nolint:gosec // an index
			n++
		}
	}
	dst = append(binary.AppendUvarint(table.append(dst), uint64(n)), cancelled...) //nolint:gosec // a count
	pages := b.Pages
	if len(b.Open) > 0 {
		open := slices.Clone(b.Open)
		for i := range open {
			open[i].Time -= b.Shift
		}
		pages = PackTickPages(slices.Clone(pages), open)
	}
	dst = binary.AppendVarint(dst, b.Shift)
	dst = binary.AppendUvarint(dst, uint64(len(pages)))
	for i := range pages {
		p := &pages[i]
		dst = binary.AppendVarint(dst, p.First)
		dst = binary.AppendUvarint(dst, uint64(p.Last-p.First)) //nolint:gosec // not before it
		dst = append(dst, byte(p.Priority))                     //nolint:gosec // two's complement
		dst = binary.AppendUvarint(dst, uint64(p.N))            //nolint:gosec // a count
		dst = append(binary.AppendUvarint(dst, uint64(len(p.data))), p.data...)
	}
	return dst, nil
}

// storedBacklog is a stored queue with a backlog, read up to its ticks.
type storedBacklog struct {
	// near is the queue's own part, packed.
	near []byte
	// blocks lists the backlog's blocks.
	blocks *packedQueue
	// cancelled are the numbers of the blocks whose ticks are not to run.
	cancelled []int
	pages     []TickPage
	shift     int64
}

// readBacklog reads a stored queue with a backlog. The pages' data stays within data.
func readBacklog(data []byte) (*storedBacklog, error) {
	if len(data) == 0 || data[0] != backlogTicks {
		return nil, errPackedTicks
	}
	in := &packedQueue{rest: data[1:]}
	n, err := in.count(1)
	if err != nil {
		return nil, err
	}
	s := &storedBacklog{near: in.rest[:n]}
	in.rest = in.rest[n:]
	s.blocks = in
	if err := in.readTable(); err != nil {
		return nil, err
	}
	if n, err = in.count(1); err != nil {
		return nil, err
	}
	s.cancelled = make([]int, n)
	for i := range s.cancelled {
		c, err := in.uvarint()
		if err != nil || c >= uint64(len(in.blocks)) {
			return nil, errPackedTicks
		}
		s.cancelled[i] = int(c) //nolint:gosec // below a length
	}
	if s.shift, err = in.varint(); err != nil {
		return nil, err
	}
	if n, err = in.count(5); err != nil {
		return nil, err
	}
	s.pages = make([]TickPage, n)
	for i := range s.pages {
		if err := in.readPage(&s.pages[i]); err != nil {
			return nil, err
		}
	}
	if len(in.rest) != 0 {
		return nil, errPackedTicks
	}
	slices.SortStableFunc(s.pages, func(a, b TickPage) int { return cmp.Compare(a.First, b.First) })
	return s, nil
}

// readPage reads a stored page.
func (q *packedQueue) readPage(p *TickPage) error {
	var err error
	if p.First, err = q.varint(); err != nil {
		return err
	}
	span, err := q.uvarint()
	if err != nil || span >= tickPageSpan || p.First > math.MaxInt64-tickPageSpan || len(q.rest) == 0 {
		return errTickPage
	}
	p.Last, p.Priority = p.First+int64(span), int8(q.rest[0]) //nolint:gosec // checked; two's complement
	q.rest = q.rest[1:]
	n, err := q.uvarint()
	if err != nil || n == 0 || n > TickPageSize {
		return errTickPage
	}
	p.N = int(n) //nolint:gosec // checked
	size, err := q.count(1)
	if err != nil {
		return err
	}
	p.data, q.rest = q.rest[:size:size], q.rest[size:]
	return nil
}

// decodeBacklog is DecodeTicks for a queue with a backlog. Every page is read once, so damage is
// found here and not when its ticks are due.
func decodeBacklog(data []byte, bpe BlockPaletteEncoding, pos [2]int32, r cube.Range, report func(error)) (updates []ScheduledBlockUpdate, current int32, outside int, err error) {
	s, err := readBacklog(data)
	if err != nil {
		return nil, 0, 0, err
	}
	if updates, current, outside, err = decodePacked(s.near, bpe, pos, r, report); err != nil {
		return nil, 0, 0, err
	}
	states := make([]tickState, len(s.blocks.states))
	for i, st := range s.blocks.states {
		if states[i] = decodeTickState(bpe, st); states[i].err != nil {
			report(states[i].err)
		}
	}
	b := &TickBacklog{Blocks: make([]TickBlock, len(s.blocks.blocks)), Pages: s.pages, Shift: s.shift}
	for i := range b.Blocks {
		k := &s.blocks.blocks[i]
		st := &states[k.state]
		b.Blocks[i] = TickBlock{Pos: k.pos, Block: st.block, Cancelled: st.err != nil || !tickInside(k.pos, pos, r)}
	}
	for _, i := range s.cancelled {
		b.Blocks[i].Cancelled = true
	}
	var ticks []BacklogTick
	for i := range b.Pages {
		p := &b.Pages[i]
		if ticks, err = p.Append(ticks[:0]); err != nil {
			return nil, 0, 0, err
		}
		for _, t := range ticks {
			if int(t.Block) >= len(b.Blocks) {
				return nil, 0, 0, errTickPage
			}
			k := &b.Blocks[t.Block]
			if k.N == 0 || t.Time+b.Shift > k.Late {
				k.Late = t.Time + b.Shift
			}
			k.N++
		}
		// The value read may be one buffer with the whole chunk.
		p.data = bytes.Clone(p.data)
	}
	for i := range b.Blocks {
		if k := &b.Blocks[i]; k.N > 0 && !tickInside(k.Pos, pos, r) {
			outside += k.N
		}
	}
	return append(updates, ScheduledBlockUpdate{Backlog: b}), current, outside, nil
}

// unpackBacklog is UnpackTicks for a queue with a backlog.
func unpackBacklog(data []byte) ([]byte, error) {
	s, err := readBacklog(data)
	if err != nil {
		return nil, err
	}
	near, err := readPacked(s.near)
	if err != nil {
		return nil, err
	}
	cancelled := make([]bool, len(s.blocks.blocks))
	for _, i := range s.cancelled {
		cancelled[i] = true
	}
	b := appendTickQueueHead(nil, near.current, 0)
	countAt, n := len(b)-4, near.n
	if err := near.each(func(block int, time int64) {
		k := &near.blocks[block]
		b = appendTickEntry(b, near.states[k.state], k.pos, time)
	}); err != nil {
		return nil, err
	}
	var ticks []BacklogTick
	for i := range s.pages {
		if ticks, err = s.pages[i].Append(ticks[:0]); err != nil {
			return nil, err
		}
		for _, t := range ticks {
			if int(t.Block) >= len(cancelled) {
				return nil, errTickPage
			}
			if cancelled[t.Block] {
				continue
			}
			k := &s.blocks.blocks[t.Block]
			b = appendTickEntry(b, s.blocks.states[k.state], k.pos, t.Time+s.shift)
			n++
		}
	}
	if n > math.MaxInt32 {
		return nil, errors.New("tick queue: more ticks than the Bedrock server's form can list")
	}
	binary.LittleEndian.PutUint32(b[countAt:], uint32(n)) //nolint:gosec // checked
	return append(b, tagEnd), nil
}
