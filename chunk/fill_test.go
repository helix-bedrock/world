package chunk

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// fillCases are sections of one to a few hundred values, with and without 0 among them.
func fillCases() map[string]*[sectionCells]uint16 {
	r := rand.New(rand.NewPCG(1, 2))
	out := map[string]*[sectionCells]uint16{"zero": {}, "one": {}, "layers": {}}
	for i := range sectionCells {
		out["one"][i] = 7
		out["layers"][i] = uint16(3 - min(i>>10, 3)) //nolint:gosec // 0 to 3
	}
	for name, n := range map[string]int{"2": 2, "3": 3, "5": 5, "9": 9, "17": 17, "33": 33, "65": 65, "300": 300} {
		zero, none := new([sectionCells]uint16), new([sectionCells]uint16)
		for i := range sectionCells {
			v := uint16(r.IntN(n)) //nolint:gosec // small
			zero[i], none[i] = v, v+1
		}
		out[name], out[name+" without 0"] = zero, none
	}
	return out
}

// TestFillMatchesSet fills sections at once and cell by cell: after Compact both are the same,
// indices, palettes and all, and FillBlocks leaves nothing for Compact to do.
func TestFillMatchesSet(t *testing.T) {
	for name, cells := range fillCases() {
		filled, set := New(newTestRegistry(), testRange), New(newTestRegistry(), testRange)
		for _, layer := range []uint8{1, 0} {
			filled.FillBlocks(3, layer, cells)
		}
		filled.FillBiomes(3, cells)
		base := filled.SubY(3)
		for i, v := range cells {
			x, y, z := uint8(i&15), base+int16(i>>8), uint8(i>>4&15) //nolint:gosec // a cell
			for _, layer := range []uint8{0, 1} {
				if uint32(v) != set.air {
					set.SetBlock(x, y, z, layer, uint32(v))
				}
			}
			set.SetBiome(x, y, z, uint32(v))
			for _, layer := range []uint8{0, 1} {
				if got := filled.Block(x, y, z, layer); got != uint32(v) {
					t.Fatalf("%s: layer %d cell %d is %d, want %d", name, layer, i, got, v)
				}
			}
			if got := filled.Biome(x, y, z); got != uint32(v) {
				t.Fatalf("%s: biome %d is %d, want %d", name, i, got, v)
			}
		}
		same := func(what string, a, b *PalettedStorage) {
			t.Helper()
			if a.bitsPerIndex != b.bitsPerIndex || a.palette.size != b.palette.size || !slices.Equal(a.indices, b.indices) || !slices.Equal(a.palette.values, b.palette.values) {
				t.Errorf("%s: %s differs: %d bits %v, set %d bits %v", name, what, a.bitsPerIndex, a.palette.values, b.bitsPerIndex, b.palette.values)
			}
		}
		set.Compact()
		set.biomes[3].compact()
		if len(filled.sub[3].storages) != len(set.sub[3].storages) {
			t.Fatalf("%s: %d layers, set %d", name, len(filled.sub[3].storages), len(set.sub[3].storages))
		}
		for l := range set.sub[3].storages {
			same("blocks", filled.sub[3].storages[l], set.sub[3].storages[l])
		}
		same("biomes", filled.biomes[3], set.biomes[3])
		if filled.HeightMap() == nil || !slices.Equal(filled.HeightMap(), set.HeightMap()) {
			t.Errorf("%s: height maps differ", name)
		}
	}
}

// TestFillKeepsSnapshot fills a section a snapshot shares: the snapshot keeps its blocks.
func TestFillKeepsSnapshot(t *testing.T) {
	c := New(newTestRegistry(), testRange)
	var one, two [sectionCells]uint16
	for i := range one {
		one[i], two[i] = 1, 2
	}
	c.FillBlocks(0, 0, &one)
	c.FillBiomes(0, &one)
	snap := c.Snapshot()
	c.FillBlocks(0, 0, &two)
	c.FillBiomes(0, &two)
	y := c.SubY(0)
	if a, b := snap.Block(3, y, 3, 0), snap.Biome(3, y, 3); a != 1 || b != 1 {
		t.Errorf("snapshot has block %d, biome %d, want 1", a, b)
	}
	if a, b := c.Block(3, y, 3, 0), c.Biome(3, y, 3); a != 2 || b != 2 {
		t.Errorf("chunk has block %d, biome %d, want 2", a, b)
	}
}

// BenchmarkFillSection fills a section of nine blocks at once and cell by cell.
func BenchmarkFillSection(b *testing.B) {
	cells, br := fillCases()["9"], newTestRegistry()
	b.Run("fill", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			New(br, testRange).FillBlocks(3, 0, cells)
		}
	})
	b.Run("set", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			c := New(br, testRange)
			base := c.SubY(3)
			for i, v := range cells {
				c.SetBlock(uint8(i&15), base+int16(i>>8), uint8(i>>4&15), 0, uint32(v)) //nolint:gosec // a cell
			}
			c.Compact()
		}
	})
}
