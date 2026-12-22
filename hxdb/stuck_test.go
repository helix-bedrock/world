package hxdb

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/helix-bedrock/world/chunk"
	"github.com/helix-bedrock/world/mcdb"
)

// TestFailedFlushKeepsRound makes a commit fail as a full or locked disk does: what it held
// must reach the disk once a later flush can write, with newer writes on top.
func TestFailedFlushKeepsRound(t *testing.T) {
	reg, dir := newTestRegistry(), t.TempDir()
	db := openTest(t, dir, reg)
	column := func(b uint32) *chunk.Column {
		r, _ := mcdb.Nether.Range()
		c := chunk.New(reg, r)
		c.SetBlock(1, 2, 3, 0, b)
		return &chunk.Column{Chunk: c}
	}
	first, second := mcdb.ChunkPos{1, 2}, mcdb.ChunkPos{3, 4}
	if err := db.StoreColumn(first, mcdb.Nether, column(7)); err != nil {
		t.Fatal(err)
	}
	if err := db.StoreLevel("helix_test", []byte("old")); err != nil {
		t.Fatal(err)
	}
	// A file where the dimension's folder belongs: nothing can be written under it.
	block := filepath.Join(db.World().Dir(), "nether")
	if err := os.WriteFile(block, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := db.Flush(); err == nil {
		t.Fatal("the flush worked; the test does not block the disk")
	}
	if err := db.StoreLevel("helix_test", []byte("new")); err != nil {
		t.Fatal(err)
	}
	if err := db.StoreColumn(second, mcdb.Nether, column(8)); err == nil {
		t.Fatal("a column was taken while a failed round waits")
	}
	if _, err := db.LoadColumn(first, mcdb.Nether); !errors.Is(err, mcdb.ErrUnsaved) {
		t.Fatalf("load of a waiting column: %v, want ErrUnsaved", err)
	}
	if err := os.Remove(block); err != nil {
		t.Fatal(err)
	}
	db.stuckAt = time.Time{} // the wait between tries is over
	if err := db.StoreColumn(second, mcdb.Nether, column(8)); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openTest(t, dir, reg)
	defer func() { _ = db.Close() }()
	for pos, want := range map[mcdb.ChunkPos]uint32{first: 7, second: 8} {
		col, err := db.LoadColumn(pos, mcdb.Nether)
		if err != nil {
			t.Fatal(err)
		}
		if got := col.Chunk.Block(1, 2, 3, 0); got != want {
			t.Errorf("chunk %v holds block %d, want %d", pos, got, want)
		}
	}
	if v, err := db.LoadLevel("helix_test"); err != nil || string(v) != "new" {
		t.Errorf("level key %q, %v, want the newer value", v, err)
	}
}
