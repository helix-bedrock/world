package store

import (
	"bytes"
	"fmt"
	"testing"
)

// TestBatchMemory fills a batch past several blocks with values of every size, checks that each
// key and value reads back whatever was put after it, and that a reset batch holds no memory.
func TestBatchMemory(t *testing.T) {
	var b Batch
	for round := range 3 {
		type kv struct{ k, v []byte }
		want := make([]kv, 0, 400)
		size := 0
		for i := range 400 {
			n := i * 7
			if i%50 == 0 {
				n = blockLen/4*(i/50) + i%3
			}
			if i == 399 {
				n = maxBig + round // around the longest value whose memory is used again
			}
			k, v := []byte(fmt.Sprint("key", round, i)), bytes.Repeat([]byte{byte(i), byte(round)}, (n+1)/2)
			b.Put(0, 1, k, v)
			want = append(want, kv{bytes.Clone(k), bytes.Clone(v)})
			clear(k)
			clear(v)
			size += len(k) + len(v)
		}
		if b.Size() != size || b.Len() != len(want) {
			t.Fatalf("size %d and %d writes, want %d and %d", b.Size(), b.Len(), size, len(want))
		}
		for i, w := range want {
			if o := &b.ops[i]; !bytes.Equal(o.key, w.k) || !bytes.Equal(o.value, w.v) {
				t.Fatalf("round %d: write %d changed", round, i)
			}
		}
		if held := len(b.blocks) * blockLen; held > 2*size {
			t.Errorf("%d bytes of blocks for %d of writes", held, size)
		}
		b.Reset()
		if b.Size() != 0 || b.Len() != 0 || len(b.blocks) != 0 || len(b.big) != 0 {
			t.Fatalf("after Reset: %d bytes, %d writes, %d blocks", b.Size(), b.Len(), len(b.blocks))
		}
	}
}
