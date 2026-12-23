// Ported from Dragonfly (MIT):
// https://github.com/df-mc/dragonfly/blob/1793369709ceed934675d69e86ff6c828e4216c8/server/world/mcdb/db.go
//
// Changed for Helix: plain ChunkPos/Dimension types instead of engine ones,
// level.dat data exposed directly, player IDs as strings, no panics, length
// checks on data read from disk, and keys, values and write timing matching
// BDS 1.26.60 (buffered 5-second batches, actor key byte order, chunk
// metadata, finalisation, digests and legacy key cleanup).

package mcdb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/world/chunk"
	"github.com/helix-bedrock/world/cube"
	"github.com/helix-bedrock/world/dbkey"
	"github.com/helix-bedrock/world/leveldb"
	"github.com/helix-bedrock/world/mcdb/leveldat"
	"github.com/helix-bedrock/world/nbtkey"
)

// DB reads and writes a Bedrock world: the LevelDB database in its db
// folder and its level.dat.
//
// Writes are buffered and reach LevelDB as one batch every FlushInterval,
// as BDS does; reads see buffered writes at once. LoadColumn, StoreColumn,
// Flush and the player methods may be called from any goroutine. Callers
// must not store the same column from two goroutines at once. LevelDat and
// Close must not run concurrently with anything else.
type DB struct {
	conf Config
	kv   KV
	buf  *writeBuffer
	meta *metaDictionary
	dir  string
	ldat *leveldat.Data
	// ldatFile keeps every level.dat field, including ones Data does not
	// know, so they are written back unchanged.
	ldatFile *leveldat.LevelDat
	// entityMu orders the entity part of chunk saves: reading the old digp and actor records,
	// deciding what to delete and applying the writes happen as one step, so a chunk an entity
	// walked out of always sees the record the chunk it walked into wrote.
	entityMu sync.Mutex

	stop, stopped chan struct{}
	// gate keeps big chunk loads under Config.LoadBudget; nil for no limit.
	gate *loadGate
}

// Open opens the world in dir with the block registry passed and default
// options. blocks may be nil; see Config.Blocks.
func Open(dir string, blocks chunk.BlockRegistry) (*DB, error) {
	return Config{Blocks: blocks}.Open(dir)
}

// LevelDat returns the world's level.dat values. Changes are saved by Close.
func (db *DB) LevelDat() *leveldat.Data {
	return db.ldat
}

// flushLoop flushes buffered writes every FlushInterval until Close.
func (db *DB) flushLoop() {
	defer close(db.stopped)
	if db.conf.FlushInterval < 0 {
		<-db.stop
		return
	}
	t := time.NewTicker(db.conf.FlushInterval)
	defer t.Stop()
	for {
		select {
		case <-db.stop:
			return
		case <-t.C:
			if err := db.Flush(); err != nil {
				db.conf.Log.Error(err.Error())
			}
		}
	}
}

// Flush writes every buffered write to LevelDB now, as one batch.
func (db *DB) Flush() error {
	var extra *txn
	if b, changed, err := db.meta.encode(); err != nil {
		db.conf.Log.Error("flush: " + err.Error())
	} else if changed {
		extra = &txn{}
		extra.Put([]byte(dbkey.ChunkMetaData), b)
	}
	if err := db.buf.flush(extra); err != nil {
		if extra != nil {
			db.meta.markDirty()
		}
		return fmt.Errorf("mcdb: %w", err)
	}
	return nil
}

// ErrNoBlocks is returned by column calls on a DB opened without
// Config.Blocks.
var ErrNoBlocks = errors.New("no block registry: Config.Blocks is not set")

// LoadColumn reads the column at a position in a dimension. If no column
// exists there, errors.Is(err, leveldb.ErrNotFound) is true.
func (db *DB) LoadColumn(pos ChunkPos, dim Dimension) (*chunk.Column, error) {
	if db.conf.Blocks == nil {
		return nil, fmt.Errorf("load column %v: %w", pos, ErrNoBlocks)
	}
	if _, ok := dim.Range(); !ok {
		return nil, fmt.Errorf("load column %v: unknown dimension %v", pos, dim)
	}
	k := dbKey{pos: pos, dim: dim}
	col, err := db.column(k)
	if err != nil {
		return nil, fmt.Errorf("load column %v (%v): %w", pos, dim, err)
	}
	return col, nil
}

// chunkVersion is the chunk format version BDS 1.26.60 writes. BDS marks a
// chunk with any other version for upgrade.
const chunkVersion = 42

// legacyEntitiesBelow is the chunk version below which BDS still migrates
// entities from dbkey.TagEntitiesOld.
const legacyEntitiesBelow = 40

func (db *DB) column(k dbKey) (*chunk.Column, error) {
	var cdata chunk.SerialisedData
	col := new(chunk.Column)

	defer db.leaveLoad(db.enterLoad(k))
	rd, err := db.readChunk(k)
	if err != nil {
		return nil, fmt.Errorf("read chunk keys: %w", err)
	}
	released := false
	release := func() {
		if !released {
			released = true
			rd.release()
		}
	}
	defer release()
	ver, err := db.version(rd, k)
	if err != nil {
		return nil, fmt.Errorf("read version: %w", err)
	}
	if ver != chunkVersion {
		db.conf.Log.Debug("column: unsupported chunk version, trying to load anyway", "X", k.pos[0], "Z", k.pos[1], "dimension", fmt.Sprint(k.dim), "ver", ver)
	}
	cdata.Biomes, col.HeightMap, err = db.biomes(rd, k)
	if err != nil && !errors.Is(err, leveldb.ErrNotFound) {
		// Some chunks still use 2D chunk data and might not have this field, in
		// which case we can just move on.
		return nil, fmt.Errorf("read biomes: %w", err)
	}
	cdata.SubChunks, err = db.subChunks(rd, k)
	if err != nil {
		return nil, fmt.Errorf("read sub chunks: %w", err)
	}
	r, _ := k.dim.Range()
	col.Chunk, err = chunk.DiskDecode(db.conf.Blocks, db.conf.Upgrader, cdata, r)
	if err != nil {
		return nil, fmt.Errorf("decode chunk data: %w", err)
	}
	legacy, err := rd.has(k.Sum(dbkey.TagLegacyStates))
	if err != nil {
		return nil, fmt.Errorf("read legacy states: %w", err)
	}
	if legacy {
		col.Chunk.MarkLegacyStates()
	}
	if col.Finalisation, err = db.finalisation(rd, k); err != nil {
		return nil, fmt.Errorf("read finalisation: %w", err)
	}
	if col.MetaDataHash, col.BlendingData, err = db.metaData(rd, k); err != nil {
		return nil, fmt.Errorf("read metadata: %w", err)
	}
	if col.Extra, err = db.extraTags(rd, k); err != nil {
		return nil, fmt.Errorf("read chunk keys: %w", err)
	}
	col.BlockEntities, err = db.blockEntities(k)
	if err != nil && !errors.Is(err, leveldb.ErrNotFound) {
		// Same as with entities, an ErrNotFound is fine here.
		return nil, fmt.Errorf("read block entities: %w", err)
	}
	col.ScheduledBlocks, col.Tick, err = db.scheduledUpdates(rd, k, dbkey.TagPendingTicks)
	if err != nil && !errors.Is(err, leveldb.ErrNotFound) {
		return nil, fmt.Errorf("read scheduled updates: %w", err)
	}
	col.RandomTicks, col.RandomTick, err = db.scheduledUpdates(rd, k, dbkey.TagRandomTicks)
	if err != nil && !errors.Is(err, leveldb.ErrNotFound) {
		return nil, fmt.Errorf("read random ticks: %w", err)
	}
	// Entity records are read one by one through the write buffer, which needs no flush
	// held off, so flushes may run meanwhile: a chunk of hundreds of big records (items
	// holding shulker boxes of books) takes seconds to read, and a flush waiting that long
	// would hold off every other chunk load behind it. A record a flush deletes meanwhile
	// is skipped as missing; the chunk's other keys are already read.
	release()
	col.Entities, err = db.entities(rd, k, ver)
	if err != nil && !errors.Is(err, leveldb.ErrNotFound) {
		// Not all chunks need to have entities, so an ErrNotFound is fine here.
		return nil, fmt.Errorf("read entities: %w", err)
	}
	return col, nil
}

func (db *DB) version(rd *chunkReader, k dbKey) (byte, error) {
	p, err := rd.get(k.Sum(dbkey.TagVersion))
	if errors.Is(err, leveldb.ErrNotFound) {
		// Although the version at `dbkey.TagVersion` may not be found, there is
		// another `dbkey.TagVersionOld` where the version may be found.
		if p, err = rd.get(k.Sum(dbkey.TagVersionOld)); err != nil {
			return 0, err
		}
	}
	if err != nil {
		return 0, err
	}
	if n := len(p); n != 1 {
		return 0, fmt.Errorf("expected 1 version byte, got %v", n)
	}
	return p[0], nil
}

// finalisation reads dbkey.TagFinalisation. Like BDS, a chunk without one is
// finished.
func (db *DB) finalisation(rd *chunkReader, k dbKey) (chunk.Finalisation, error) {
	p, err := rd.get(k.Sum(dbkey.TagFinalisation))
	if errors.Is(err, leveldb.ErrNotFound) {
		return chunk.DefaultFinalisation(), nil
	}
	if err != nil {
		return 0, err
	}
	if len(p) != 4 {
		return 0, fmt.Errorf("expected 4 bytes, got %v", len(p))
	}
	return chunk.Finalisation(int32(binary.LittleEndian.Uint32(p))), nil //nolint:gosec // raw int32 bits
}

// metaData reads dbkey.TagMetaDataHash and dbkey.TagBlendingData. Missing keys give
// zero values: BDS infers metadata for such chunks.
func (db *DB) metaData(rd *chunkReader, k dbKey) (uint64, []byte, error) {
	var h uint64
	p, err := rd.get(k.Sum(dbkey.TagMetaDataHash))
	if err == nil {
		if len(p) != 8 {
			return 0, nil, fmt.Errorf("expected 8 hash bytes, got %v", len(p))
		}
		h = binary.LittleEndian.Uint64(p)
	} else if !errors.Is(err, leveldb.ErrNotFound) {
		return 0, nil, err
	}
	blend, err := rd.get(k.Sum(dbkey.TagBlendingData))
	if errors.Is(err, leveldb.ErrNotFound) {
		return h, nil, nil
	}
	if err != nil {
		return 0, nil, err
	}
	return h, slices.Clone(blend), nil
}

func (db *DB) biomes(rd *chunkReader, k dbKey) ([]byte, []int16, error) {
	biomes, err := rd.get(k.Sum(dbkey.TagData3D))
	if err != nil {
		return nil, nil, err
	}
	// The first 512 bytes are the height map (16*16 int16s), the biomes follow.
	if n := len(biomes); n <= heightMapSize {
		return nil, nil, fmt.Errorf("expected at least 513 bytes for 3D data, got %v", n)
	}
	return biomes[heightMapSize:], decodeHeightMap(biomes), nil
}

func (db *DB) subChunks(rd *chunkReader, k dbKey) ([][]byte, error) {
	r, _ := k.dim.Range()
	sub := make([][]byte, (r.Height()>>4)+1)

	var err error
	for i := range sub {
		y := uint8(i + (r[0] >> 4)) //nolint:gosec // sub chunk Y is stored as a raw byte
		sub[i], err = rd.get(k.Sum(dbkey.TagSubChunk, y))
		if errors.Is(err, leveldb.ErrNotFound) {
			// No sub chunk present at this Y level. We skip this one and move
			// to the next, which might still be present.
			continue
		} else if err != nil {
			return nil, fmt.Errorf("sub chunk %v: %w", int8(i), err) //nolint:gosec // index fits
		}
	}
	return sub, nil
}

func (db *DB) entities(rd *chunkReader, k dbKey, ver byte) ([]chunk.Entity, error) {
	// https://learn.microsoft.com/en-us/minecraft/creator/documents/actorstorage
	ids, err := db.buf.get(append([]byte(dbkey.ActorDigestPrefix), index(k.pos, k.dim)...))
	if err != nil {
		if errors.Is(err, leveldb.ErrNotFound) && ver < legacyEntitiesBelow {
			// BDS only migrates the old entity key for old chunks.
			return db.entitiesOld(rd, k)
		}
		return nil, err
	}
	if len(ids)%actorKeySize != 0 {
		return nil, fmt.Errorf("entity ID list has %d bytes, not a multiple of 8", len(ids))
	}
	entities := make([]chunk.Entity, 0, len(ids)/actorKeySize)
	for i := 0; i < len(ids); i += actorKeySize {
		id := actorIDFromKey(ids[i : i+actorKeySize])
		data, err := db.buf.get(entityIndex(id))
		if errors.Is(err, leveldb.ErrNotFound) {
			// A record another chunk's save deleted (an entity that walked between chunks,
			// before Helix kept track of that): skip it rather than lose every entity here.
			db.conf.Log.Debug("read entity: no record", "ID", id)
			continue
		}
		if err != nil {
			db.conf.Log.Error("read entity: "+err.Error(), "ID", id)
			return nil, err
		}
		ent := chunk.Entity{ID: id, Data: make(map[string]any)}
		if err = nbt.UnmarshalEncoding(data, &ent.Data, nbt.LittleEndian); err != nil {
			db.conf.Log.Error("decode entity nbt: "+err.Error(), "ID", id)
		}
		entities = append(entities, ent)
	}
	return entities, nil
}

func (db *DB) entitiesOld(rd *chunkReader, k dbKey) ([]chunk.Entity, error) {
	data, err := rd.get(k.Sum(dbkey.TagEntitiesOld))
	if err != nil {
		return nil, err
	}
	var entities []chunk.Entity

	buf := bytes.NewBuffer(data)
	dec, ok := nbt.NewDecoderWithEncoding(buf, nbt.LittleEndian), false

	for buf.Len() != 0 {
		ent := chunk.Entity{Data: make(map[string]any)}
		if err := dec.Decode(&ent.Data); err != nil {
			return nil, fmt.Errorf("decode entity nbt: %w", err)
		}
		ent.ID, ok = ent.Data[nbtkey.UniqueID].(int64)
		if !ok {
			db.conf.Log.Error("missing unique ID field, generating random", "data", fmt.Sprint(ent.Data))
			ent.ID = rand.Int64() //nolint:gosec // an entity ID, not a secret
		}
		entities = append(entities, ent)
	}
	return entities, nil
}

func (db *DB) blockEntities(k dbKey) ([]chunk.BlockEntity, error) {
	var blockEntities []chunk.BlockEntity
	if db.conf.SkipBlockEntities {
		return nil, nil
	}
	rc, _, err := db.blockEntityStream(k)
	if err != nil {
		return blockEntities, err
	}
	data, err := io.ReadAll(rc)
	if cerr := rc.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return blockEntities, fmt.Errorf("read: %w", err)
	}
	buf := bytes.NewBuffer(data)
	dec := nbt.NewDecoderWithEncoding(buf, nbt.LittleEndian)

	for buf.Len() != 0 {
		be := chunk.BlockEntity{Data: make(map[string]any)}
		if err := dec.Decode(&be.Data); err != nil {
			return blockEntities, fmt.Errorf("decode nbt: %w", err)
		}
		be.Pos = blockPosFromNBT(be.Data)
		blockEntities = append(blockEntities, be)
	}
	return blockEntities, nil
}

// scheduledUpdates reads a tick queue, pending ticks or random ticks: both
// are {currentTick, tickList}.
func (db *DB) scheduledUpdates(rd *chunkReader, k dbKey, tag byte) ([]chunk.ScheduledBlockUpdate, int64, error) {
	data, err := rd.get(k.Sum(tag))
	if err != nil {
		return nil, 0, err
	}
	r, ok := k.dim.Range()
	if !ok {
		return nil, 0, fmt.Errorf("unknown dimension %v", k.dim)
	}
	bpe := chunk.BlockPaletteEncoding{Blocks: db.conf.Blocks, Upgrader: db.conf.Upgrader}
	return chunk.DecodeTicks(data, bpe, [2]int32{k.pos[0], k.pos[1]}, r, db.conf.Log)
}

// StoreColumn stores a column at a position in a dimension. The column is
// buffered and reaches LevelDB with the next flush, in one batch with
// everything else stored until then. Big block entity values are encoded
// as the flush writes them, so the caller must not change the block
// entities' data after handing it over.
func (db *DB) StoreColumn(pos ChunkPos, dim Dimension, col *chunk.Column) error {
	if db.conf.Blocks == nil {
		return fmt.Errorf("store column %v: %w", pos, ErrNoBlocks)
	}
	if _, ok := dim.Range(); !ok {
		return fmt.Errorf("store column %v: unknown dimension %v", pos, dim)
	}
	if col == nil || col.Chunk == nil {
		return fmt.Errorf("store column %v (%v): no chunk", pos, dim)
	}
	k := dbKey{pos: pos, dim: dim}
	if err := db.storeColumn(k, col); err != nil {
		return fmt.Errorf("store column %v (%v): %w", pos, dim, err)
	}
	return nil
}

// blendingNone is the blending data BDS writes for a chunk it generates.
var blendingNone = []byte{0, 11}

func (db *DB) storeColumn(k dbKey, col *chunk.Column) error {
	data := chunk.Encode(col.Chunk, chunk.DiskEncoding)
	t := &txn{}

	hash, err := db.meta.savedHash(col.MetaDataHash, k.dim, db.ldat.RandomSeed, db.ldat.Generator)
	if err != nil {
		return fmt.Errorf("chunk metadata: %w", err)
	}
	blending := col.BlendingData
	if blending == nil {
		blending = blendingNone
	}

	t.Put(k.Sum(dbkey.TagVersion), []byte{chunkVersion})
	t.Put(k.Sum(dbkey.TagMetaDataHash), binary.LittleEndian.AppendUint64(nil, hash))
	t.Put(k.Sum(dbkey.TagBlendingData), blending)
	db.storeBiomes(t, k, col.Chunk, col.HeightMap, data.Biomes)
	db.storeSubChunks(t, k, data.SubChunks, col.Chunk.Range())
	t.Put(k.Sum(dbkey.TagFinalisation), binary.LittleEndian.AppendUint32(nil, uint32(col.Finalisation))) //nolint:gosec // raw int32 bits
	for _, tag := range legacyChunkTags {
		t.Delete(k.Sum(tag))
	}
	db.storeLegacyStates(t, k, col.Chunk.LegacyStates())
	db.storeExtraTags(t, k, col.Extra)
	if !col.KeepBlockEntities {
		if err := db.storeBlockEntities(t, k, col.BlockEntities, col.KeepBlockEntitiesAt); err != nil {
			return fmt.Errorf("block entities: %w", err)
		}
	}
	db.storeScheduledUpdates(t, k, dbkey.TagPendingTicks, col.Tick, col.ScheduledBlocks)
	db.storeScheduledUpdates(t, k, dbkey.TagRandomTicks, col.RandomTick, col.RandomTicks)

	db.entityMu.Lock()
	defer db.entityMu.Unlock()
	db.storeEntities(t, k, col.Entities)
	db.buf.apply(t)
	return nil
}

// heightMapSize is the 16x16 int16 height map in front of the biomes.
const heightMapSize = 512

func (db *DB) storeBiomes(t *txn, k dbKey, c *chunk.Chunk, saved []int16, biomes []byte) {
	data := appendHeightMap(make([]byte, 0, heightMapSize+len(biomes)), c, saved, db.conf.Blocks)
	t.Put(k.Sum(dbkey.TagData3D), append(data, biomes...))
}

func (db *DB) storeSubChunks(t *txn, k dbKey, subChunks [][]byte, r cube.Range) {
	for i, sub := range subChunks {
		key := k.Sum(dbkey.TagSubChunk, byte(i+(r[0]>>4))) //nolint:gosec // sub chunk Y is stored as a raw byte
		if len(sub) == 0 {
			// No layers: the game stores nothing, so remove any
			// sub chunk previously saved at this Y.
			t.Delete(key)
			continue
		}
		t.Put(key, sub)
	}
}

// storeLegacyStates keeps dbkey.TagLegacyStates while the chunk's derived states are still pending and removes
// it once they were recalculated, so a chunk saved with defaulted states is not mistaken for an upgraded one.
func (db *DB) storeLegacyStates(t *txn, k dbKey, legacy bool) {
	key := k.Sum(dbkey.TagLegacyStates)
	if !legacy {
		t.Delete(key)
		return
	}
	t.Put(key, []byte{1})
}

// storeEntities writes the chunk's digp record (even when empty, as BDS
// does), its digest version and one actorprefix record per entity, and
// deletes the records of entities that left.
func (db *DB) storeEntities(t *txn, k dbKey, entities []chunk.Entity) {
	idsKey := append([]byte(dbkey.ActorDigestPrefix), index(k.pos, k.dim)...)

	var previousIDs []int64
	digpPrev, err := db.buf.get(idsKey)
	if err != nil && !errors.Is(err, leveldb.ErrNotFound) {
		db.conf.Log.Error("store entities: read chunk entity IDs: " + err.Error())
	}
	if err == nil {
		for i := 0; i+actorKeySize <= len(digpPrev); i += actorKeySize {
			previousIDs = append(previousIDs, actorIDFromKey(digpPrev[i:]))
		}
	}

	ids := make([]byte, 0, actorKeySize*len(entities))
	newIDs := make([]int64, 0, len(entities))
	for _, e := range entities {
		e.Data[nbtkey.UniqueID] = e.ID
		b, err := nbt.MarshalEncoding(e.Data, nbt.LittleEndian)
		if err != nil {
			db.conf.Log.Error("store entities: encode NBT: " + err.Error())
			continue
		}
		t.Put(entityIndex(e.ID), b)
		newIDs = append(newIDs, e.ID)
		ids = appendActorKey(ids, e.ID)
	}
	for _, id := range previousIDs {
		if slices.Contains(newIDs, id) || db.heldElsewhere(id, k) {
			continue
		}
		t.Delete(entityIndex(id))
	}
	t.Put(idsKey, ids)
	t.Put(k.Sum(dbkey.TagActorDigestVersion), []byte{0})
}

// heldElsewhere reports whether another chunk now holds the record of entity id, which k's chunk
// listed before: the record's position is in a different chunk and that chunk's digp lists id.
// The entity then walked over and was saved there, so k must not delete the record. Every
// dimension is checked at that chunk position, for an entity that went through a portal. Called
// with db.entityMu held.
func (db *DB) heldElsewhere(id int64, k dbKey) bool {
	data, err := db.buf.get(entityIndex(id))
	if err != nil {
		return false
	}
	var rec map[string]any
	if nbt.UnmarshalEncoding(data, &rec, nbt.LittleEndian) != nil {
		return false
	}
	pos, _ := rec[nbtkey.Pos].([]any)
	if len(pos) < 3 {
		return false
	}
	x, okX := pos[0].(float32)
	z, okZ := pos[2].(float32)
	if !okX || !okZ {
		return false
	}
	at := ChunkPos{int32(math.Floor(float64(x))) >> 4, int32(math.Floor(float64(z))) >> 4}
	for _, dim := range []Dimension{Overworld, Nether, End} {
		if at == k.pos && dim == k.dim {
			continue
		}
		ids, err := db.buf.get(append([]byte(dbkey.ActorDigestPrefix), index(at, dim)...))
		if err != nil {
			continue
		}
		for i := 0; i+actorKeySize <= len(ids); i += actorKeySize {
			if actorIDFromKey(ids[i:]) == id {
				return true
			}
		}
	}
	return false
}

// storeScheduledUpdates writes a tick queue, or deletes it when empty, as
// BDS does.
func (db *DB) storeScheduledUpdates(t *txn, k dbKey, tag byte, tick int64, updates []chunk.ScheduledBlockUpdate) {
	if len(updates) == 0 {
		t.Delete(k.Sum(tag))
		return
	}
	updates, err := chunk.PlainTicks(updates)
	if err != nil {
		db.conf.Log.Error("store scheduled updates: " + err.Error())
		return
	}
	list := make([]map[string]any, len(updates))
	bpe := chunk.BlockPaletteEncoding{Blocks: db.conf.Blocks, Upgrader: db.conf.Upgrader}
	for i, update := range updates {
		list[i] = map[string]any{
			nbtkey.X: int32(update.Pos[0]), nbtkey.Y: int32(update.Pos[1]), nbtkey.Z: int32(update.Pos[2]), //nolint:gosec // block coordinates fit in int32
			nbtkey.Time: update.Tick, nbtkey.BlockState: bpe.EncodeBlockState(update.Block),
		}
	}
	b, err := nbt.MarshalEncoding(scheduledUpdates{CurrentTick: int32(tick), TickList: list}, nbt.LittleEndian) //nolint:gosec // BDS stores the tick as int32
	if err != nil {
		db.conf.Log.Error("store scheduled updates: encode nbt: " + err.Error())
		return
	}
	t.Put(k.Sum(tag), b)
}

type scheduledUpdates struct {
	CurrentTick int32            `nbt:"currentTick"`
	TickList    []map[string]any `nbt:"tickList"`
}

// NewColumnIterator returns a ColumnIterator that may be used to iterate over all
// position/chunk pairs in a database. Buffered writes are flushed first.
// An IteratorRange r may be passed to specify limits in terms of what chunks
// should be read. r may be set to nil to read all chunks from the DB.
func (db *DB) NewColumnIterator(r *IteratorRange) *ColumnIterator {
	if r == nil {
		r = &IteratorRange{}
	}
	it := newColumnIterator(db, r)
	if db.conf.Blocks == nil {
		it.err = ErrNoBlocks
	} else if err := db.Flush(); err != nil {
		it.err = err
	}
	return it
}

// SaveLevelDat writes the level.dat as it is now, so a server that is killed loses little. It goes
// to a new file first, so being killed in the middle cannot ruin the one there. Do not change
// LevelDat while it runs.
func (db *DB) SaveLevelDat() error {
	if err := db.ldatFile.Marshal(*db.ldat); err != nil {
		return fmt.Errorf("save level.dat: %w", err)
	}
	path := filepath.Join(db.dir, dbkey.LevelDatFile)
	unfinished := path + ".new"
	if err := db.ldatFile.WriteFile(unfinished); err != nil {
		return fmt.Errorf("save level.dat: %w", err)
	}
	if err := os.Rename(unfinished, path); err != nil {
		return fmt.Errorf("save level.dat: %w", err)
	}
	return nil
}

// Close flushes buffered writes and closes the provider, saving any file
// that might need to be saved, such as the level.dat.
func (db *DB) Close() error {
	close(db.stop)
	<-db.stopped
	db.ldat.LastPlayed = time.Now().Unix()

	var errs []error
	if err := db.Flush(); err != nil {
		errs = append(errs, fmt.Errorf("close: %w", err))
	}
	if err := db.SaveLevelDat(); err != nil {
		errs = append(errs, fmt.Errorf("close: %w", err))
	}
	if err := os.WriteFile(filepath.Join(db.dir, dbkey.LevelNameFile), []byte(db.ldat.LevelName), 0o644); err != nil { //nolint:gosec // world files are meant to be readable
		errs = append(errs, fmt.Errorf("close: write levelname.txt: %w", err))
	}
	// Always close the database, even if level.dat could not be saved.
	if err := db.kv.Close(); err != nil {
		errs = append(errs, fmt.Errorf("close: leveldb: %w", err))
	}
	return errors.Join(errs...)
}

// dbKey holds a position and dimension.
type dbKey struct {
	pos ChunkPos
	dim Dimension
}

// Sum converts k to its []byte representation and appends p.
func (k dbKey) Sum(p ...byte) []byte {
	return append(index(k.pos, k.dim), p...)
}

// index returns the key prefix for a chunk: X and Z, followed by the
// dimension ID for every dimension except the Overworld.
func index(position ChunkPos, dim Dimension) []byte {
	x, z := uint32(position[0]), uint32(position[1]) //nolint:gosec // raw int32 bits
	b := make([]byte, 12)

	binary.LittleEndian.PutUint32(b, x)
	binary.LittleEndian.PutUint32(b[4:], z)
	if dim == 0 {
		return b[:8]
	}
	binary.LittleEndian.PutUint32(b[8:], uint32(dim)) //nolint:gosec // raw int32 bits
	return b
}

// blockPosFromNBT returns a position from the X, Y and Z components stored in the NBT data map passed. The
// map is assumed to have an 'x', 'y' and 'z' key.
func blockPosFromNBT(data map[string]any) cube.Pos {
	x, _ := data[nbtkey.X].(int32)
	y, _ := data[nbtkey.Y].(int32)
	z, _ := data[nbtkey.Z].(int32)
	return cube.Pos{int(x), int(y), int(z)}
}

// extraTags reads the chunk keys kept raw in Column.Extra. Nil if the chunk
// has none.
func (db *DB) extraTags(rd *chunkReader, k dbKey) (map[byte][]byte, error) {
	var extra map[byte][]byte
	for _, tag := range extraChunkTags {
		v, err := rd.get(k.Sum(tag))
		if errors.Is(err, leveldb.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("tag %q: %w", tag, err)
		}
		if extra == nil {
			extra = map[byte][]byte{}
		}
		extra[tag] = slices.Clone(v)
	}
	return extra, nil
}

// storeExtraTags writes Column.Extra back and deletes the tags BDS deletes
// when a chunk has none of them. Tags this package decodes itself are
// ignored, so Extra cannot overwrite them.
func (db *DB) storeExtraTags(t *txn, k dbKey, extra map[byte][]byte) {
	for _, tag := range extraChunkTags {
		if v, ok := extra[tag]; ok {
			t.Put(k.Sum(tag), v)
		} else if slices.Contains(deletedWhenAbsent[:], tag) {
			t.Delete(k.Sum(tag))
		}
	}
}
