package chunk

import "slices"

// sectionCells is how many cells a section has.
const sectionCells = 16 * 16 * 16

// FillBlocks sets a layer of the whole section at index from cells, whose cell (x, y, z) is at
// y<<8 | z<<4 | x. The section then takes what Compact would leave of it, and is built once
// instead of growing with every new block, as setting the cells one by one has it do. Light is left alone.
func (chunk *Chunk) FillBlocks(index int, layer uint8, cells *[sectionCells]uint16) {
	st := storageOf(chunk.air, cells)
	if len(st.indices) == 0 && st.palette.values[0] == chunk.air && len(chunk.sub[index].storages) <= int(layer) {
		return // no layer there is air already
	}
	sub := chunk.WritableSub(index)
	if layer > 0 {
		sub.Layer(layer - 1)
	}
	if int(layer) < len(sub.storages) {
		sub.storages[layer] = st
	} else {
		sub.storages = append(sub.storages, st)
	}
	chunk.recalculateHeightMap = true
}

// FillBiomes sets the biomes of the whole section at index from cells, laid out as FillBlocks's.
func (chunk *Chunk) FillBiomes(index int, cells *[sectionCells]uint16) {
	chunk.biomes[index] = storageOf(0, cells)
	if chunk.shared != nil {
		chunk.shared[index] &^= sharedBiome
	}
}

// storageOf returns the smallest storage of cells. Its palette has the values in the order they
// come in, but first before all others when a cell has it.
func storageOf(first uint32, cells *[sectionCells]uint16) *PalettedStorage {
	last := cells[0]
	if !slices.ContainsFunc(cells[1:], func(v uint16) bool { return v != last }) {
		return emptyStorage(uint32(last))
	}
	var (
		idx     [sectionCells]uint16
		scratch [64]uint32
		// first keeps index 0 until all cells are read: it may turn out to have none.
		values  = append(scratch[:0], first)
		lastIdx = uint16(0)
		used    = false
	)
	last = uint16(first) //nolint:gosec // cells hold 16 bits, so a larger first has no cell
	hasFirst := uint32(last) == first
	if !hasFirst {
		last, lastIdx = cells[0], 1
		values = append(values, uint32(last))
	}
	for i, v := range cells {
		if v != last {
			k := slices.Index(values, uint32(v))
			if k < 0 {
				k = len(values)
				values = append(values, uint32(v))
			}
			last, lastIdx = v, uint16(k) //nolint:gosec // at most sectionCells values
		}
		used = used || lastIdx == 0
		idx[i] = lastIdx
	}
	drop := uint16(1)
	if used {
		drop = 0
	}
	values = slices.Clone(values[drop:])
	size := paletteSizeFor(len(values))
	st := newPalettedStorage(make([]uint32, size.uint32s()), newPalette(size, values))
	bits, perWord := uint(size), 32/int(size)
	word, at := uint32(0), 0
	n := 0
	for x := range 16 {
		for z := range 16 {
			for y := range 16 {
				word |= uint32(idx[y<<8|z<<4|x]-drop) << (bits * uint(at)) //nolint:gosec // at is below 32
				if at++; at == perWord {
					st.indices[n] = word
					word, at = 0, 0
					n++
				}
			}
		}
	}
	if at > 0 {
		st.indices[n] = word
	}
	return st
}
