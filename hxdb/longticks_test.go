package hxdb

import (
	"slices"
	"sync"
	"testing"

	"github.com/helix-bedrock/world/chunk"
	"github.com/helix-bedrock/world/cube"
	"github.com/helix-bedrock/world/mcdb"
)

// TestLongTickLists saves chunks with thousands of waiting ticks from several goroutines, over
// and over with other ticks, and reads each back: their long records share memory between save
// rounds, and none may end up with the ticks of another.
func TestLongTickLists(t *testing.T) {
	const (
		workers, chunks, turns = 4, 4, 5
		ticks                  = 9000
	)
	dir, reg := t.TempDir(), newTestRegistry()
	db := openTest(t, dir, reg)
	list := func(x, z int32, turn int) []chunk.ScheduledBlockUpdate {
		out := make([]chunk.ScheduledBlockUpdate, 0, ticks)
		for i := range ticks {
			out = append(out, chunk.ScheduledBlockUpdate{
				Pos:   cube.Pos{int(x)<<4 | i&15, i>>8 - 20, int(z)<<4 | i>>4&15},
				Block: 1 + uint32(turn&1), Tick: int64(i*7 + turn*1000 + int(x)*31 + int(z)*17),
			})
		}
		return out
	}
	check := func(db *DB, x, z int32, turn int) {
		got, err := db.LoadColumn(mcdb.ChunkPos{x, z}, mcdb.Overworld)
		if err != nil {
			t.Error(err)
			return
		}
		if !slices.Equal(got.ScheduledBlocks, list(x, z, turn)) {
			t.Errorf("chunk %d %d came back with other ticks than saved in turn %d", x, z, turn)
		}
	}
	var wg sync.WaitGroup
	for w := range int32(workers) {
		wg.Go(func() {
			for turn := range turns {
				for z := range int32(chunks) {
					col := &chunk.Column{Chunk: chunk.New(reg, cube.Range{-64, 319}), ScheduledBlocks: list(w, z, turn)}
					if err := db.StoreColumn(mcdb.ChunkPos{w, z}, mcdb.Overworld, col); err != nil {
						t.Error(err)
					}
				}
				for z := range int32(chunks) {
					check(db, w, z, turn)
				}
			}
		})
	}
	wg.Wait()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openTest(t, dir, reg)
	defer func() { _ = db.Close() }()
	for x := range int32(workers) {
		for z := range int32(chunks) {
			check(db, x, z, turns-1)
		}
	}
}
