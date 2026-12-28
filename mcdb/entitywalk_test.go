package mcdb

import (
	"errors"
	"testing"

	"github.com/helix-bedrock/world/chunk"
	"github.com/helix-bedrock/world/leveldb"
	"github.com/helix-bedrock/world/nbtkey"
)

// pigAt is entity id at x, z, in the shape a chunk save passes it.
func pigAt(id int64, x, z float32) chunk.Entity {
	return chunk.Entity{ID: id, Data: map[string]any{"identifier": "minecraft:pig", nbtkey.Pos: []float32{x, 64, z}}}
}

// storeWith stores a column at pos in dim holding entities.
func storeWith(t *testing.T, db *DB, pos ChunkPos, dim Dimension, entities ...chunk.Entity) {
	t.Helper()
	col := testColumn(dim, 0)
	col.Entities = entities
	if err := db.StoreColumn(pos, dim, col); err != nil {
		t.Fatal(err)
	}
}

func hasRecord(t *testing.T, db *DB, id int64) bool {
	t.Helper()
	_, err := db.buf.get(entityIndex(id))
	if err != nil && !errors.Is(err, leveldb.ErrNotFound) {
		t.Fatal(err)
	}
	return err == nil
}

// TestEntityWalksBetweenChunks checks that the chunk an entity left never deletes the record
// the chunk it walked into saved, in either save order, while an entity that is gone from every
// chunk loses its record.
func TestEntityWalksBetweenChunks(t *testing.T) {
	a, b := ChunkPos{0, 0}, ChunkPos{1, 0}
	t.Run("new chunk saves first", func(t *testing.T) {
		db := openTest(t, t.TempDir())
		defer func() { _ = db.Close() }()
		storeWith(t, db, a, Overworld, pigAt(7, 3, 3))
		storeWith(t, db, b, Overworld, pigAt(7, 20, 3))
		storeWith(t, db, a, Overworld)
		if !hasRecord(t, db, 7) {
			t.Fatal("old chunk deleted the record the new chunk holds")
		}
		storeWith(t, db, b, Overworld)
		if hasRecord(t, db, 7) {
			t.Fatal("record kept after the entity left every chunk")
		}
	})
	t.Run("old chunk saves first", func(t *testing.T) {
		db := openTest(t, t.TempDir())
		defer func() { _ = db.Close() }()
		storeWith(t, db, a, Overworld, pigAt(7, 3, 3))
		storeWith(t, db, a, Overworld)
		storeWith(t, db, b, Overworld, pigAt(7, 20, 3))
		if !hasRecord(t, db, 7) {
			t.Fatal("record missing after the new chunk saved")
		}
	})
	t.Run("walks back", func(t *testing.T) {
		db := openTest(t, t.TempDir())
		defer func() { _ = db.Close() }()
		storeWith(t, db, a, Overworld, pigAt(7, 3, 3))
		storeWith(t, db, b, Overworld, pigAt(7, 20, 3))
		storeWith(t, db, a, Overworld, pigAt(7, 3, 3))
		storeWith(t, db, b, Overworld)
		if !hasRecord(t, db, 7) {
			t.Fatal("chunk the entity left again deleted its record")
		}
	})
	t.Run("through a portal", func(t *testing.T) {
		db := openTest(t, t.TempDir())
		defer func() { _ = db.Close() }()
		storeWith(t, db, a, Overworld, pigAt(7, 3, 3))
		storeWith(t, db, b, Nether, pigAt(7, 20, 3))
		storeWith(t, db, a, Overworld)
		if !hasRecord(t, db, 7) {
			t.Fatal("overworld chunk deleted the record the nether chunk holds")
		}
	})
	t.Run("killed", func(t *testing.T) {
		db := openTest(t, t.TempDir())
		defer func() { _ = db.Close() }()
		storeWith(t, db, a, Overworld, pigAt(7, 3, 3))
		storeWith(t, db, a, Overworld)
		if hasRecord(t, db, 7) {
			t.Fatal("record of a killed entity kept")
		}
	})
}
