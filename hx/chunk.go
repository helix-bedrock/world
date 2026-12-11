package hx

import (
	"encoding/binary"
	"fmt"
	"slices"

	"github.com/helix-bedrock/world/chunk"
	"github.com/helix-bedrock/world/cube"
)

// heightMapSize is the 16x16 int16 height map in front of the biomes in
// Data3D, as BDS stores it.
const heightMapSize = 512

// subChunkVersion is the BDS sub chunk version AppendChunk records.
const subChunkVersion = chunk.SubChunkVersion

// DecodeChunk builds a chunk of range r from a decoded terrain record. Block
// palettes resolve through table; raw sub chunks, kept in BDS's form, decode
// with up, which may be nil if every state in them is current. The chunk is
// marked as holding legacy states if any entry it uses is older than
// chunk.CurrentBlockVersion. Blocks whose entry loads as unknown are listed in
// the chunk's Kept, so AppendChunk writes their saved state back.
func DecodeChunk(t *Terrain, table *BlockTable, up *chunk.Upgrader, r cube.Range) (*chunk.Chunk, error) {
	c := chunk.New(table.reg, r)
	if len(t.Data3D) > heightMapSize {
		if err := chunk.DecodeDiskBiomes(c, t.Data3D[heightMapSize:]); err != nil {
			return nil, fmt.Errorf("hx: decode biomes: %w", err)
		}
	}
	bottom := r[0] >> 4
	legacy := false
	var kept []chunk.KeptBlock
	for i := range t.Subs {
		s := &t.Subs[i]
		index := int(s.Index) - bottom
		if s.Raw != nil {
			at, sub, err := chunk.DecodeDiskSubChunk(c, up, s.Raw, index)
			if err != nil {
				return nil, fmt.Errorf("hx: decode raw sub chunk %d: %w", s.Index, err)
			}
			c.SetSubChunk(at, sub)
			continue
		}
		sub, old, err := decodeSub(s, table, &kept)
		if err != nil {
			return nil, fmt.Errorf("hx: sub chunk %d: %w", s.Index, err)
		}
		legacy = legacy || old
		if !c.SetSubChunk(index, sub) {
			return nil, fmt.Errorf("hx: sub chunk %d outside the chunk range", s.Index)
		}
	}
	if legacy {
		c.MarkLegacyStates()
	}
	c.SetKept(kept)
	return c, nil
}

// decodeSub builds a sub chunk from its layers, adding the blocks whose entry
// loads as unknown to kept. All the words and palettes of the sub chunk share
// one allocation.
func decodeSub(s *Sub, table *BlockTable, kept *[]chunk.KeptBlock) (*chunk.SubChunk, bool, error) {
	n := 0
	for _, l := range s.Layers {
		n += len(l.Words)/4 + len(l.Palette)
	}
	mem := make([]uint32, n)
	layers := make([]*chunk.PalettedStorage, len(s.Layers))
	legacy := false
	for i, l := range s.Layers {
		words := mem[: len(l.Words)/4 : len(l.Words)/4]
		mem = mem[len(words):]
		for j := range words {
			words[j] = binary.LittleEndian.Uint32(l.Words[4*j:])
		}
		values := mem[:len(l.Palette):len(l.Palette)]
		mem = mem[len(values):]
		anyKept := false
		for j, id := range l.Palette {
			rid, old, err := table.RuntimeID(id)
			if err != nil {
				return nil, false, err
			}
			values[j] = rid
			legacy = legacy || old
			anyKept = anyKept || table.Kept(id)
		}
		storage, err := chunk.NewRawStorage(l.Bits, words, values)
		if err != nil {
			return nil, false, fmt.Errorf("layer %d: %w", i, err)
		}
		layers[i] = storage
		if anyKept {
			keepUnknown(storage, l.Palette, table, int16(s.Index)<<4, uint8(i), kept) //nolint:gosec // at most maxLayers
		}
	}
	return chunk.NewSubChunkWith(table.reg.AirRuntimeID(), layers), legacy, nil
}

// keepUnknown adds every block of a layer whose palette entry loads as unknown
// to kept. Only runs for a layer that has one, so never on the usual load.
func keepUnknown(storage *chunk.PalettedStorage, palette []uint32, table *BlockTable, y0 int16, layer uint8, kept *[]chunk.KeptBlock) {
	for x := range byte(16) {
		for z := range byte(16) {
			for y := range byte(16) {
				id := palette[storage.PaletteIndex(x, y, z)]
				if table.Kept(id) {
					*kept = append(*kept, chunk.KeptBlock{X: x, Z: z, Y: y0 + int16(y), Layer: layer, ID: id})
				}
			}
		}
	}
}

// AppendChunk appends the terrain record of c to dst. keys are the chunk's
// other small BDS keys, written as given. savedData3D is the Data3D the chunk
// was loaded with, or nil: its height map keeps columns BDS left higher than
// the blocks (see appendHeightMap). Palette entries the table does not have
// yet are added to it.
func AppendChunk(dst []byte, c *chunk.Chunk, table *BlockTable, keys []ChunkKey, savedData3D []byte) ([]byte, error) {
	dst = append(dst, terrainVersion)
	for _, k := range keys {
		dst = appendSection(dst, secKey, 1+len(k.Value))
		dst = append(dst, k.Tag)
		dst = append(dst, k.Value...)
	}
	biomes := chunk.EncodeBiomes(c, chunk.DiskEncoding)
	dst = appendSection(dst, secData3D, heightMapSize+len(biomes))
	dst = appendHeightMap(dst, c, savedData3D, table.reg)
	dst = append(dst, biomes...)

	bottom := c.Range()[0] >> 4
	for i, sub := range c.Sub() {
		if sub == nil || len(sub.Layers()) == 0 {
			continue
		}
		layers := sub.Layers()
		if k := c.Kept(); len(k) != 0 {
			layers = withKept(c, layers, k, int16(i+bottom), table) //nolint:gosec // sub chunk Y fits int16
		}
		var err error
		if dst, err = appendChunkSub(dst, int8(i+bottom), layers, table); err != nil { //nolint:gosec // sub chunk Y fits int8
			return dst, fmt.Errorf("hx: sub chunk %d: %w", i+bottom, err)
		}
	}
	return dst, nil
}

// keptMark marks a palette value that is a block table entry kept for an unknown
// block rather than a runtime ID; registries have far fewer states.
const keptMark = uint32(1) << 31

// withKept returns the layers of sub chunk index with every kept block that is
// still unknown set to its saved entry (keptMark | entry), copying the layers
// it changes. A block changed since it loaded is saved as it is now.
func withKept(c *chunk.Chunk, layers []*chunk.PalettedStorage, kept []chunk.KeptBlock, index int16, table *BlockTable) []*chunk.PalettedStorage {
	copied := false
	for _, k := range kept {
		if k.Y>>4 != index || int(k.Layer) >= len(layers) || !table.isUnknown(c.Block(k.X, k.Y, k.Z, k.Layer)) {
			continue
		}
		if !copied {
			layers, copied = slices.Clone(layers), true
			for i := range layers {
				layers[i] = layers[i].Clone()
			}
		}
		layers[k.Layer].Set(k.X, byte(k.Y&15), k.Z, keptMark|k.ID)
	}
	return layers
}

// entryOf is the block table entry of palette value v.
func entryOf(table *BlockTable, v uint32) (uint32, error) {
	if v&keptMark != 0 {
		return v &^ keptMark, nil
	}
	return table.ID(v)
}

// appendChunkSub writes one sub chunk section: a pass for its length, then one
// for its bytes.
func appendChunkSub(dst []byte, index int8, layers []*chunk.PalettedStorage, table *BlockTable) ([]byte, error) {
	if len(layers) > maxLayers {
		return dst, fmt.Errorf("%d layers", len(layers))
	}
	n := 3
	for _, l := range layers {
		_, words := l.Raw()
		p := l.Palette()
		n += 1 + 4*len(words) + uvarintLen(uint64(p.Len())) //nolint:gosec // palette length
		for j := range p.Len() {
			id, err := entryOf(table, p.Value(uint16(j))) //nolint:gosec // at most 4096
			if err != nil {
				return dst, err
			}
			n += uvarintLen(uint64(id))
		}
	}
	dst = appendSection(dst, secSub, n)
	dst = append(dst, byte(index), subChunkVersion, byte(len(layers))) //nolint:gosec // at most maxLayers
	for _, l := range layers {
		bits, words := l.Raw()
		dst = append(dst, byte(bits)) //nolint:gosec // at most 16
		for _, w := range words {
			dst = binary.LittleEndian.AppendUint32(dst, w)
		}
		p := l.Palette()
		dst = binary.AppendUvarint(dst, uint64(p.Len())) //nolint:gosec // palette length
		for j := range p.Len() {
			id, _ := entryOf(table, p.Value(uint16(j))) //nolint:gosec // found in the first pass
			dst = binary.AppendUvarint(dst, uint64(id))
		}
	}
	return dst, nil
}
