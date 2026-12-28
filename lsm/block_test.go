package lsm

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// TestSeekBadRestart checks that a block whose only restart point lies past its
// entries reports corruption instead of a key that is not there.
func TestSeekBadRestart(t *testing.T) {
	var bb blockBuilder
	bb.reset()
	bb.add([]byte("abc"), []byte("1"))
	b := bytes.Clone(bb.finish())
	// The restart array of one entry sits just before the count.
	binary.LittleEndian.PutUint32(b[len(b)-8:], 200)
	blk, err := parseBlock(b)
	if err != nil {
		t.Fatal(err)
	}
	it := newBlockIter(blk, bytes.Compare)
	if it.seek([]byte("abc")) {
		t.Fatal("seek found a key in a corrupt block")
	}
	if it.err == nil {
		t.Fatal("seek in a corrupt block gave no error")
	}
}
