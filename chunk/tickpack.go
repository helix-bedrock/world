package chunk

import (
	"encoding/binary"
	"errors"
	"slices"

	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/world/cube"
)

// A long tick queue is a machine's backlog: up to millions of ticks for a few blocks, which take
// over 100 bytes each the way BDS stores them. Packed, one takes 2 to 4: the block states and
// the blocks are listed once, then each tick names its block and how much later than the one
// before it is due. The order is kept, as it decides which of two equal ticks runs first.
//
// Layout: packedTicks, the queue's clock as an int32, the block states (count, then length and
// NBT payload each), the blocks (count, then x, y, z and state number each), the ticks (count,
// then block number and time difference each). Numbers are varints.

const (
	// packedTicks starts a packed queue. One in BDS's form starts with a compound tag.
	packedTicks = 1
	// packFrom is how many ticks a queue holds for AppendStoredTicks to pack it. Generated
	// terrain stays below it, so an ordinary chunk is stored as BDS stores it.
	packFrom = 4096
)

// errPackedTicks is returned for a packed tick queue that is cut short or names what it does
// not list.
var errPackedTicks = errors.New("tick queue: damaged packed form")

// errTickForm is returned for a tick queue in a form this version does not know, such as one a
// later version wrote.
var errTickForm = errors.New("tick queue: unknown form")

// AppendStoredTicks appends a tick queue to dst for a store of our own: as AppendTicks writes
// it, or packed when it is long. DecodeTicks reads both and UnpackTicks gives BDS's form back.
func AppendStoredTicks(dst []byte, bpe BlockPaletteEncoding, tick int32, updates []ScheduledBlockUpdate) ([]byte, error) {
	if at := slices.IndexFunc(updates, func(u ScheduledBlockUpdate) bool { return u.Backlog != nil }); at >= 0 {
		return appendBacklog(dst, bpe, tick, updates, at)
	}
	if len(updates) < packFrom {
		return AppendTicks(dst, bpe, tick, updates)
	}
	return appendPacked(dst, bpe, tick, updates)
}

// blockTable lists blocks and their states for a packed queue.
type blockTable struct {
	bpe BlockPaletteEncoding
	// states is the number of each state listed, and stateBytes their payloads.
	states     map[uint32]int
	stateBytes []byte
	// blocks is how many blocks are listed in blockBytes.
	blocks     int
	blockBytes []byte
}

// newBlockTable returns an empty table.
func newBlockTable(bpe BlockPaletteEncoding) *blockTable {
	return &blockTable{bpe: bpe, states: map[uint32]int{}}
}

// add lists a block, which gets the next number.
func (t *blockTable) add(pos cube.Pos, block uint32) error {
	s, ok := t.states[block]
	if !ok {
		b, err := tickStatePayload(t.bpe, block)
		if err != nil {
			return err
		}
		s = len(t.states)
		t.states[block] = s
		t.stateBytes = append(binary.AppendUvarint(t.stateBytes, uint64(len(b))), b...)
	}
	t.blocks++
	for _, c := range pos {
		t.blockBytes = binary.AppendVarint(t.blockBytes, int64(c))
	}
	t.blockBytes = binary.AppendUvarint(t.blockBytes, uint64(s)) //nolint:gosec // a count
	return nil
}

// append appends the table to b.
func (t *blockTable) append(b []byte) []byte {
	b = append(binary.AppendUvarint(b, uint64(len(t.states))), t.stateBytes...)
	return append(binary.AppendUvarint(b, uint64(t.blocks)), t.blockBytes...) //nolint:gosec // a count
}

// appendPacked appends a queue in the packed form.
func appendPacked(dst []byte, bpe BlockPaletteEncoding, tick int32, updates []ScheduledBlockUpdate) ([]byte, error) {
	type tickBlock struct {
		pos   cube.Pos
		block uint32
	}
	table, blocks := newBlockTable(bpe), map[tickBlock]uint64{}
	ticks := make([]byte, 0, 4*len(updates))
	var last int64
	for i := range updates {
		u := &updates[i]
		k := tickBlock{u.Pos, u.Block}
		n, ok := blocks[k]
		if !ok {
			n = uint64(len(blocks))
			blocks[k] = n
			if err := table.add(u.Pos, u.Block); err != nil {
				return nil, err
			}
		}
		ticks = binary.AppendUvarint(ticks, n)
		ticks = binary.AppendVarint(ticks, u.Tick-last)
		last = u.Tick
	}
	b := slices.Grow(dst, 5+4*binary.MaxVarintLen64+len(table.stateBytes)+len(table.blockBytes)+len(ticks))
	b = append(b, packedTicks)
	b = binary.LittleEndian.AppendUint32(b, uint32(tick)) //nolint:gosec // two's complement
	b = table.append(b)
	return append(binary.AppendUvarint(b, uint64(len(updates))), ticks...), nil
}

// tickStatePayload is block's state as the payload of a tick's blockState field.
func tickStatePayload(bpe BlockPaletteEncoding, block uint32) ([]byte, error) {
	b, err := nbt.MarshalEncoding(bpe.EncodeBlockState(block), nbt.LittleEndian)
	if err != nil {
		return nil, err
	}
	// Without the root's type byte and empty name.
	return b[3:], nil
}

// packedBlock is a block a packed queue lists.
type packedBlock struct {
	pos cube.Pos
	// state is the number of its state.
	state int
}

// packedQueue is a packed tick queue read up to its ticks.
type packedQueue struct {
	current int32
	// states are the block states' NBT payloads, within the data read.
	states [][]byte
	blocks []packedBlock
	// n is how many ticks follow, in rest.
	n    int
	rest []byte
}

// readPacked reads a packed queue up to its ticks. The counts are checked against the bytes
// left, so a damaged one cannot ask for more memory than it has.
func readPacked(data []byte) (*packedQueue, error) {
	if len(data) < 5 || data[0] != packedTicks {
		return nil, errPackedTicks
	}
	q := &packedQueue{current: int32(binary.LittleEndian.Uint32(data[1:])), rest: data[5:]} //nolint:gosec // two's complement
	err := q.readTable()
	if err != nil {
		return nil, err
	}
	q.n, err = q.count(2)
	return q, err
}

// readTable reads the states and blocks a blockTable wrote.
func (q *packedQueue) readTable() error {
	n, err := q.count(1)
	if err != nil {
		return err
	}
	for range n {
		size, err := q.count(1)
		if err != nil {
			return err
		}
		q.states = append(q.states, q.rest[:size])
		q.rest = q.rest[size:]
	}
	if n, err = q.count(4); err != nil {
		return err
	}
	q.blocks = make([]packedBlock, n)
	for i := range q.blocks {
		b := &q.blocks[i]
		for a := range b.pos {
			c, err := q.varint()
			if err != nil || int64(int32(c)) != c { //nolint:gosec // that is the check
				return errPackedTicks
			}
			b.pos[a] = int(c)
		}
		s, err := q.uvarint()
		if err != nil || s >= uint64(len(q.states)) {
			return errPackedTicks
		}
		b.state = int(s) //nolint:gosec // below a length
	}
	return nil
}

// uvarint reads a number.
func (q *packedQueue) uvarint() (uint64, error) {
	v, n := binary.Uvarint(q.rest)
	if n <= 0 {
		return 0, errPackedTicks
	}
	q.rest = q.rest[n:]
	return v, nil
}

// varint reads a number that may be negative.
func (q *packedQueue) varint() (int64, error) {
	v, n := binary.Varint(q.rest)
	if n <= 0 {
		return 0, errPackedTicks
	}
	q.rest = q.rest[n:]
	return v, nil
}

// count reads how many entries of at least size bytes follow.
func (q *packedQueue) count(size int) (int, error) {
	v, err := q.uvarint()
	if err != nil || v > uint64(len(q.rest)/size) { //nolint:gosec // a length
		return 0, errPackedTicks
	}
	return int(v), nil //nolint:gosec // at most a length
}

// each calls fn for every tick in order with the number of its block and its time. Bytes after
// the last one are an error: they would be lost.
func (q *packedQueue) each(fn func(block int, time int64)) error {
	var time int64
	for range q.n {
		b, err := q.uvarint()
		if err != nil || b >= uint64(len(q.blocks)) {
			return errPackedTicks
		}
		d, err := q.varint()
		if err != nil {
			return err
		}
		time += d
		fn(int(b), time) //nolint:gosec // below a length
	}
	if len(q.rest) != 0 {
		return errPackedTicks
	}
	return nil
}

// decodePacked is DecodeTicks for a packed queue. outside is how many entries were left out.
func decodePacked(data []byte, bpe BlockPaletteEncoding, pos [2]int32, r cube.Range, report func(error)) (updates []ScheduledBlockUpdate, current int32, outside int, err error) {
	q, err := readPacked(data)
	if err != nil {
		return nil, 0, 0, err
	}
	states := make([]tickState, len(q.states))
	for i, s := range q.states {
		if states[i] = decodeTickState(bpe, s); states[i].err != nil {
			report(states[i].err)
		}
	}
	updates = make([]ScheduledBlockUpdate, 0, q.n)
	err = q.each(func(block int, time int64) {
		b := &q.blocks[block]
		switch s := &states[b.state]; {
		case !tickInside(b.pos, pos, r):
			outside++
		case s.err == nil:
			updates = append(updates, ScheduledBlockUpdate{Pos: b.pos, Block: s.block, Tick: time})
		}
	})
	return updates, q.current, outside, err
}

// UnpackTicks returns a tick queue AppendStoredTicks wrote as BDS stores it: data itself unless
// it is packed. A form it does not know is an error.
func UnpackTicks(data []byte) ([]byte, error) {
	switch {
	case len(data) == 0 || data[0] == tagCompound:
		return data, nil
	case data[0] == backlogTicks:
		return unpackBacklog(data)
	case data[0] != packedTicks:
		return nil, errTickForm
	}
	q, err := readPacked(data)
	if err != nil {
		return nil, err
	}
	size := tickQueueFixed
	ticks := *q
	if err := ticks.each(func(block int, _ int64) { size += tickEntryFixed + len(q.states[q.blocks[block].state]) }); err != nil {
		return nil, err
	}
	b := appendTickQueueHead(make([]byte, 0, size), q.current, q.n)
	err = q.each(func(block int, time int64) {
		k := &q.blocks[block]
		b = appendTickEntry(b, q.states[k.state], k.pos, time)
	})
	return append(b, tagEnd), err
}
