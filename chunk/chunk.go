// Ported from Dragonfly (MIT):
// https://github.com/df-mc/dragonfly/blob/1793369709ceed934675d69e86ff6c828e4216c8/server/world/chunk/chunk.go

package chunk

import (
	"slices"

	"github.com/helix-bedrock/world/cube"
)

// Chunk is a segment in the world with a size of 16x16x256 blocks. A chunk contains multiple sub chunks
// and stores other information such as biomes.
// It is not safe to call methods on Chunk simultaneously from multiple goroutines.
type Chunk struct {
	// r holds the (vertical) range of the Chunk. It includes both the minimum and maximum coordinates.
	r cube.Range
	// br is the block registry used for this chunk.
	br BlockRegistry
	// air is the runtime ID of air.
	air uint32
	// recalculateHeightMap is true if the chunk's height map should be recalculated on the next call to the HeightMap
	// function.
	recalculateHeightMap bool
	// legacyStates is true if the Chunk was decoded holding a block entry older than CurrentBlockVersion.
	legacyStates bool
	// heightMap is the height map of the chunk.
	heightMap HeightMap
	// sub holds all sub chunks part of the chunk. The pointers held by the array are nil if no sub chunk is
	// allocated at the indices.
	sub []*SubChunk
	// biomes is an array of biome IDs. There is one biome ID for every column in the chunk.
	biomes []*PalettedStorage
	// biomeSections is how many biome storages were stored in full when the
	// chunk was decoded; BDS writes the "copy previous" marker for the rest.
	// Zero for a chunk that was not decoded.
	biomeSections int
	// aliasedBiomes is set once sections may share one biome storage: the next
	// write to such a section copies it first.
	aliasedBiomes bool
	// shared marks, per section, the sub chunk and biome storage that a
	// Snapshot still shares: the next write to it copies it first.
	shared []uint8
	// kept are the blocks that loaded as unknown, with the saved states they
	// came from. Never changed in place: SetKept replaces it.
	kept []KeptBlock
}

// KeptBlock is a block that loaded as unknown because no registry or upgrade
// knows the state it was saved as. ID is the store's own number for that saved
// state, so a save can write it back while the block is still unknown and a
// later version that knows the state loads the block again.
type KeptBlock struct {
	X, Z  uint8
	Y     int16
	Layer uint8
	ID    uint32
}

// Kept returns the blocks that loaded as unknown. The slice belongs to the
// chunk: never change it.
func (chunk *Chunk) Kept() []KeptBlock { return chunk.kept }

// SetKept sets the blocks that loaded as unknown; the chunk keeps l.
func (chunk *Chunk) SetKept(l []KeptBlock) { chunk.kept = l }

const (
	sharedSub uint8 = 1 << iota
	sharedBiome
)

// New initialises a new chunk and returns it, so that it may be used.
// The BlockRegistry passed must be finalized and must correspond to the runtime IDs used in the chunk's storages.
func New(br BlockRegistry, r cube.Range) *Chunk {
	n := (r.Height() >> 4) + 1
	sub, biomes := make([]*SubChunk, n), make([]*PalettedStorage, n)
	air := br.AirRuntimeID()
	for i := 0; i < n; i++ {
		sub[i] = NewSubChunk(air)
		biomes[i] = emptyStorage(0)
	}
	return &Chunk{
		r:                    r,
		br:                   br,
		air:                  air,
		sub:                  sub,
		biomes:               biomes,
		recalculateHeightMap: true,
		heightMap:            make(HeightMap, 256),
	}
}

// Clone returns an independent copy of the Chunk.
func (chunk *Chunk) Clone() *Chunk {
	clone := &Chunk{
		r:                    chunk.r,
		br:                   chunk.br,
		air:                  chunk.air,
		recalculateHeightMap: chunk.recalculateHeightMap,
		legacyStates:         chunk.legacyStates,
		biomeSections:        chunk.biomeSections,
		kept:                 slices.Clone(chunk.kept),
		heightMap:            slices.Clone(chunk.heightMap),
		sub:                  make([]*SubChunk, len(chunk.sub)),
		biomes:               make([]*PalettedStorage, len(chunk.biomes)),
	}
	for i, sub := range chunk.sub {
		clone.sub[i] = sub.Clone()
	}
	for i, biomes := range chunk.biomes {
		clone.biomes[i] = biomes.Clone()
	}
	return clone
}

// Snapshot returns a copy of the Chunk that shares its sub chunks and
// biomes with it until either side writes to one: the writer then copies
// that section first. A snapshot costs one slice per field, so a chunk can
// be handed to another goroutine to encode or save while its owner keeps
// changing it; only the sections changed afterwards are ever copied. The
// two may be used from different goroutines, each by one at a time.
func (chunk *Chunk) Snapshot() *Chunk {
	if chunk.shared == nil {
		chunk.shared = make([]uint8, len(chunk.sub))
	}
	for i := range chunk.shared {
		chunk.shared[i] = sharedSub | sharedBiome
	}
	s := *chunk
	s.sub = slices.Clone(chunk.sub)
	s.biomes = slices.Clone(chunk.biomes)
	s.heightMap = slices.Clone(chunk.heightMap)
	s.shared = slices.Clone(chunk.shared)
	return &s
}

// WritableSub returns the sub chunk at index for writing, copying it first
// if a Snapshot shares it. Write to sub chunks only through it (or the
// Chunk's own setters); Sub and SubChunk are for reading.
func (chunk *Chunk) WritableSub(index int) *SubChunk {
	if chunk.shared != nil && chunk.shared[index]&sharedSub != 0 {
		chunk.sub[index] = chunk.sub[index].Clone()
		chunk.shared[index] &^= sharedSub
	}
	return chunk.sub[index]
}

// writableBiomes returns the biome storage at index for writing, copying it
// first if a Snapshot or another section shares it.
func (chunk *Chunk) writableBiomes(index int) *PalettedStorage {
	shared := chunk.shared != nil && chunk.shared[index]&sharedBiome != 0
	if shared || chunk.biomeAliased(index) {
		chunk.biomes[index] = chunk.biomes[index].Clone()
	}
	if shared {
		chunk.shared[index] &^= sharedBiome
	}
	return chunk.biomes[index]
}

// ReplaceBiomes replaces every biome ID b with f(b), as when saved biomes
// were deleted from the server.
func (chunk *Chunk) ReplaceBiomes(f func(b uint32) uint32) {
	for i, b := range chunk.biomes {
		changed := false
		for _, v := range b.palette.values {
			if f(v) != v {
				changed = true
				break
			}
		}
		if changed {
			chunk.writableBiomes(i).palette.Replace(f)
		}
	}
}

// Equals returns if the chunk passed is equal to the current one
func (chunk *Chunk) Equals(c *Chunk) bool {
	if !chunk.recalculateHeightMap && !c.recalculateHeightMap && !slices.Equal(c.heightMap, chunk.heightMap) {
		return false
	}

	if c.r != chunk.r || c.air != chunk.air || len(c.sub) != len(chunk.sub) {
		return false
	}

	for i, s := range c.sub {
		if !s.Equals(chunk.sub[i]) {
			return false
		}
	}

	return true
}

// LegacyStates returns true if the Chunk holds block entries older than CurrentBlockVersion, whose
// states derived from surrounding blocks were defaulted rather than stored.
func (chunk *Chunk) LegacyStates() bool {
	return chunk.legacyStates
}

// MarkStatesUpgraded clears the flag returned by LegacyStates.
func (chunk *Chunk) MarkStatesUpgraded() {
	chunk.legacyStates = false
}

// MarkLegacyStates sets the flag returned by LegacyStates, for a Chunk that was saved before its
// derived states could be recalculated.
func (chunk *Chunk) MarkLegacyStates() {
	chunk.legacyStates = true
}

// Range returns the cube.Range of the Chunk as passed to New.
func (chunk *Chunk) Range() cube.Range {
	return chunk.r
}

// Sub returns a list of all sub chunks present in the chunk.
func (chunk *Chunk) Sub() []*SubChunk {
	return chunk.sub
}

// Block returns the runtime ID of the block at a given x, y and z in a chunk at the given layer. If no
// sub chunk exists at the given y, the block is assumed to be air.
func (chunk *Chunk) Block(x uint8, y int16, z uint8, layer uint8) uint32 {
	sub := chunk.SubChunk(y)
	if sub.Empty() || uint8(len(sub.storages)) <= layer {
		return chunk.air
	}
	return sub.storages[layer].At(x, uint8(y), z)
}

// SetBlock sets the runtime ID of a block at a given x, y and z in a chunk at the given layer. If no
// SubChunk exists at the given y, a new SubChunk is created and the block is set.
func (chunk *Chunk) SetBlock(x uint8, y int16, z uint8, layer uint8, block uint32) {
	i := int(chunk.SubIndex(y))
	if uint8(len(chunk.sub[i].storages)) <= layer && block == chunk.air {
		// Air was set at n layer, but there were less than n layers, so there already was air there.
		// Don't do anything with this, just return.
		return
	}
	sub := chunk.WritableSub(i)
	sub.Layer(layer).Set(x, uint8(y), z, block)
	chunk.recalculateHeightMap = true
}

// Biome returns the biome ID at a specific column in the chunk.
func (chunk *Chunk) Biome(x uint8, y int16, z uint8) uint32 {
	return chunk.biomes[chunk.SubIndex(y)].At(x, uint8(y), z)
}

// SetBiome sets the biome ID at a specific column in the chunk.
func (chunk *Chunk) SetBiome(x uint8, y int16, z uint8, biome uint32) {
	chunk.writableBiomes(int(chunk.SubIndex(y))).Set(x, uint8(y), z, biome)
}

// Light returns the light level at a specific position in the chunk.
func (chunk *Chunk) Light(x uint8, y int16, z uint8) uint8 {
	ux, uy, uz, sub := x&0xf, uint8(y&0xf), z&0xf, chunk.SubChunk(y)
	sky := sub.SkyLight(ux, uy, uz)
	if sky == 15 {
		// The skylight was already on the maximum value, so return it without checking block light.
		return sky
	}
	if block := sub.BlockLight(ux, uy, uz); block > sky {
		return block
	}
	return sky
}

// SkyLight returns the skylight level at a specific position in the chunk.
func (chunk *Chunk) SkyLight(x uint8, y int16, z uint8) uint8 {
	return chunk.SubChunk(y).SkyLight(x&15, uint8(y&15), z&15)
}

// BlockLight returns the block light level at a specific position in the chunk.
func (chunk *Chunk) BlockLight(x uint8, y int16, z uint8) uint8 {
	return chunk.SubChunk(y).BlockLight(x&15, uint8(y&15), z&15)
}

// HighestLightBlocker iterates from the highest non-empty sub chunk downwards to find the Y value of the
// highest block that completely blocks any light from going through. If none is found, the value returned is
// the minimum height.
func (chunk *Chunk) HighestLightBlocker(x, z uint8) int16 {
	return chunk.highestLightBlocker(x, z, false)
}

// highestLightBlocker iterates from the highest non-empty sub chunk downwards
// to find the Y value of the highest block that completely blocks any light
// from going through. If none is found, the value returned is the minimum
// height. If addOne is true, one is added to the Y returned if a block was
// found.
func (chunk *Chunk) highestLightBlocker(x, z uint8, addOne bool) int16 {
	var plus int16
	if addOne {
		plus++
	}
	for index := int16(len(chunk.sub) - 1); index >= 0; index-- {
		if sub := chunk.sub[index]; !sub.Empty() {
			for y := 15; y >= 0; y-- {
				if chunk.br.FilteringBlock(sub.storages[0].At(x, uint8(y), z)) == 15 {
					return int16(y) | chunk.SubY(index) + plus
				}
			}
		}
	}
	return int16(chunk.r[0])
}

// HighestBlock iterates from the highest non-empty sub chunk downwards to find the Y value of the highest
// non-air block at an x and z. If no blocks are present in the column, the minimum height is returned.
func (chunk *Chunk) HighestBlock(x, z uint8) int16 {
	for index := int16(len(chunk.sub) - 1); index >= 0; index-- {
		if sub := chunk.sub[index]; !sub.Empty() {
			for y := 15; y >= 0; y-- {
				if rid := sub.storages[0].At(x, uint8(y), z); rid != chunk.air {
					return int16(y) | chunk.SubY(index)
				}
			}
		}
	}
	return int16(chunk.r[0])
}

// HeightMap returns the height map of the chunk. If the chunk is edited, the height map will be recalculated on the
// next call to this function.
func (chunk *Chunk) HeightMap() HeightMap {
	if chunk.recalculateHeightMap {
		for x := uint8(0); x < 16; x++ {
			for z := uint8(0); z < 16; z++ {
				chunk.heightMap.Set(x, z, chunk.highestLightBlocker(x, z, true))
			}
		}
		chunk.recalculateHeightMap = false
	}
	return chunk.heightMap
}

// Compact compacts the chunk as much as possible, getting rid of any sub chunks that are empty, and compacts
// all storages in the sub chunks to occupy as little space as possible.
// Compact should be called right before the chunk is saved in order to optimise the storage space.
func (chunk *Chunk) Compact() {
	for i := range chunk.sub {
		if chunk.shared != nil && chunk.shared[i]&sharedSub != 0 {
			continue // compacting would change a sub chunk a snapshot reads
		}
		chunk.sub[i].compact()
	}
}

// SubChunk finds the correct SubChunk in the Chunk by a Y value.
func (chunk *Chunk) SubChunk(y int16) *SubChunk {
	return chunk.sub[chunk.SubIndex(y)]
}

// SubIndex returns the sub chunk Y index matching the y value passed.
func (chunk *Chunk) SubIndex(y int16) int16 {
	return (y - int16(chunk.r[0])) >> 4
}

// SubY returns the sub chunk Y value matching the index passed.
func (chunk *Chunk) SubY(index int16) int16 {
	return (index << 4) + int16(chunk.r[0])
}

// HighestFilledSubChunk returns the number of sub chunks up to and including the
// highest sub chunk in the chunk that has any blocks in it. 0 is returned if no
// subchunks have any blocks.
func (chunk *Chunk) HighestFilledSubChunk() uint16 {
	for i, sub := range slices.Backward(chunk.sub) {
		if !sub.Empty() {
			return uint16(i + 1)
		}
	}
	return 0
}

// highestNonEmptySub returns the index of the highest sub chunk holding any
// block, or -1 if all are empty.
func (chunk *Chunk) highestNonEmptySub() int {
	for i := len(chunk.sub) - 1; i >= 0; i-- {
		if sub := chunk.sub[i]; sub != nil && !sub.Empty() {
			return i
		}
	}
	return -1
}
