package store

import (
	"bytes"
	"cmp"
	"io"
	"math/bits"
	"slices"
	"sync"
)

// Batch is a set of writes committed as one save round. Reset it to fill it again. Not safe for
// concurrent use.
type Batch struct {
	ops []op
	// blocks hold the keys and values, blockLen bytes each, the last one filled up to used. They
	// never move, so a round that grows copies nothing and leaves nothing behind.
	blocks []*block
	used   int
	// big holds the memory of the values too long for a block's rest, from bigPools.
	big []*[]byte
	// size is how many bytes the keys and values are, big values included.
	size int
}

const (
	// blockLen is how much of a batch's keys and values one block holds.
	blockLen = 256 << 10
	// ownLen is the length from which a value gets memory of its own instead of a place in a
	// block, which it would leave part of the last one unused for.
	ownLen = blockLen / 4
	// maxBig is the longest value whose memory is used again after the round.
	maxBig = ownLen << (len(bigPools{}) - 1)
	// keepOps is the longest list of writes a batch keeps across Reset.
	keepOps = 1 << 14
)

// block is a piece of a batch's memory. Batches take them from blockPool and give them back when
// they are reset: between save rounds that memory is free for whatever else runs.
type block [blockLen]byte

var blockPool = sync.Pool{New: func() any { return new(block) }}

// bigPools hold memory for values of ownLen bytes and more, each pool's twice as long as those
// of the one before: a chunk of sea with thousands of ticks waiting has a record of 300 KB, and a
// save round has dozens of them.
type bigPools [7]sync.Pool

var bigPool bigPools

// placeBig returns n bytes, from ownLen to maxBig, that Reset gives back to bigPool.
func (b *Batch) placeBig(n int) []byte {
	class := bits.Len(uint(n-1) / ownLen) //nolint:gosec // n is positive
	p, ok := bigPool[class].Get().(*[]byte)
	if !ok {
		v := make([]byte, ownLen<<class)
		p = &v
	}
	b.big = append(b.big, p)
	return (*p)[:n:n]
}

// place returns n bytes of the batch's memory to write to.
func (b *Batch) place(n int) []byte {
	b.size += n
	if n > maxBig {
		return make([]byte, n)
	}
	if n >= ownLen {
		return b.placeBig(n)
	}
	if len(b.blocks) == 0 || b.used+n > blockLen {
		bl, _ := blockPool.Get().(*block)
		b.blocks, b.used = append(b.blocks, bl), 0
	}
	at := b.used
	b.used += n
	return b.blocks[len(b.blocks)-1][at : at+n : at+n]
}

// keep copies v into the batch's memory.
func (b *Batch) keep(v []byte) []byte {
	c := b.place(len(v))
	copy(c, v)
	return c
}

// OpenFunc opens the body of a streamed record. It is called once by each commit
// of the batch.
type OpenFunc func() (io.ReadCloser, error)

type op struct {
	open OpenFunc
	size int64
	// key and value lie in the batch's memory; value is nil for a streamed body.
	key, value []byte
	file       FileID
	kind       byte
	del        bool
	// raw is set for a record copied as stored (PutRaw), described by rawh.
	raw  bool
	rawh RawHeader
}

// Put stores value under key in file f, with kind (1 to 255) saying what it is.
// key and value are copied.
func (b *Batch) Put(f FileID, kind byte, key, value []byte) {
	o := b.newOp(f, kind, key)
	o.value = b.keep(value)
	b.ops = append(b.ops, o)
}

// PutStream stores a body of exactly size bytes that open reads during the
// commit, never held whole in memory: for records of megabytes.
func (b *Batch) PutStream(f FileID, kind byte, key []byte, size int64, open OpenFunc) {
	o := b.newOp(f, kind, key)
	o.open, o.size = open, size
	b.ops = append(b.ops, o)
}

// Delete removes key from file f.
func (b *Batch) Delete(f FileID, key []byte) {
	o := b.newOp(f, 0, key)
	o.del = true
	b.ops = append(b.ops, o)
}

// Value returns the value the batch puts under key in file f, valid until Reset, and false when
// it puts none there or a streamed or raw one. It looks at every write: for the rare read of what
// waits to be committed.
func (b *Batch) Value(f FileID, key []byte) ([]byte, bool) {
	for i := len(b.ops) - 1; i >= 0; i-- {
		if o := &b.ops[i]; o.file == f && bytes.Equal(o.key, key) {
			return o.value, !o.del && !o.raw && o.open == nil
		}
	}
	return nil, false
}

func (b *Batch) newOp(f FileID, kind byte, key []byte) op {
	return op{file: f, kind: kind, key: b.keep(key)}
}

// Size is about how many bytes the batch holds: its keys and values, not
// streamed bodies.
func (b *Batch) Size() int { return b.size }

// Len is the number of writes in the batch.
func (b *Batch) Len() int { return len(b.ops) }

// Reset empties the batch and gives its memory back.
func (b *Batch) Reset() {
	clear(b.ops) // drop the OpenFuncs and big values
	b.ops = b.ops[:0]
	if cap(b.ops) > keepOps {
		b.ops = nil
	}
	for i, bl := range b.blocks {
		blockPool.Put(bl)
		b.blocks[i] = nil
	}
	for i, p := range b.big {
		bigPool[bits.Len(uint(len(*p)-1)/ownLen)].Put(p) //nolint:gosec // never empty
		b.big[i] = nil
	}
	b.big = b.big[:0]
	b.blocks, b.used, b.size = b.blocks[:0], 0, 0
}

// sort orders the writes by file and key, keeping the order of writes to the
// same key so the last one wins.
func (b *Batch) sort() {
	slices.SortStableFunc(b.ops, func(x, y op) int {
		if c := cmp.Compare(x.file, y.file); c != 0 {
			return c
		}
		return bytes.Compare(x.key, y.key)
	})
}
