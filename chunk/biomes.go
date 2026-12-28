package chunk

import "slices"

// FillBiome sets every cell of the section at index to biome. It takes no memory for the
// cells, unlike setting them one by one.
func (chunk *Chunk) FillBiome(index int, biome uint32) {
	chunk.biomes[index] = emptyStorage(biome)
	if chunk.shared != nil {
		chunk.shared[index] &^= sharedBiome
	}
}

// CompactBiomes makes the chunk's biomes as small as they can be: palettes lose the biomes no
// cell has, a section of one biome keeps no cells, and a section equal to the one below shares
// its storage. A chunk loaded from disk has compact biomes; call it once a new chunk's biomes
// are set. Storages a Snapshot shares are left alone.
func (chunk *Chunk) CompactBiomes() {
	for i, b := range chunk.biomes {
		if chunk.shared != nil && chunk.shared[i]&sharedBiome != 0 {
			continue
		}
		if i > 0 && b == chunk.biomes[i-1] {
			chunk.aliasedBiomes = true
			continue
		}
		b.compact()
		if i > 0 && b.same(chunk.biomes[i-1]) {
			chunk.biomes[i], chunk.aliasedBiomes = chunk.biomes[i-1], true
			if chunk.shared != nil {
				chunk.shared[i] |= chunk.shared[i-1] & sharedBiome
			}
		}
	}
}

// biomeAliased reports whether another section has the biome storage of the one at index.
func (chunk *Chunk) biomeAliased(index int) bool {
	if !chunk.aliasedBiomes {
		return false
	}
	for i, b := range chunk.biomes {
		if i != index && b == chunk.biomes[index] {
			return true
		}
	}
	return false
}

// same reports whether both storages hold the same indices and palette.
func (storage *PalettedStorage) same(other *PalettedStorage) bool {
	return storage.bitsPerIndex == other.bitsPerIndex && slices.Equal(storage.palette.values, other.palette.values) &&
		slices.Equal(storage.indices, other.indices)
}

// usedValues marks in used which palette entries the storage's cells have.
func (storage *PalettedStorage) usedValues(used []bool) {
	if storage.bitsPerIndex == 0 {
		used[0] = true
		return
	}
	bits, mask := storage.bitsPerIndex, storage.indexMask
	per := uint32BitSize / int(bits)
	left := 4096
	for i, w := range storage.indices {
		n := min(per, left)
		left -= n
		if i > 0 && w == storage.indices[i-1] && n == per {
			continue // the same cells again, as in most of a section
		}
		for range n {
			used[w&mask] = true
			w >>= bits
		}
	}
}
