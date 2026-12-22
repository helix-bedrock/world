package chunk

import (
	"math/rand/v2"
	"testing"
)

// biomeModel fills c's biomes and returns them cell by cell: sections of one biome, equal
// sections, and mixed ones.
func biomeModel(c *Chunk, rng *rand.Rand) map[[3]int]uint32 {
	want := map[[3]int]uint32{}
	r := c.Range()
	for sec := range len(c.biomes) {
		kind, base := rng.IntN(4), uint32(rng.IntN(3)) //nolint:gosec // small
		for i := range 4096 {
			x, y, z := i>>8, i&15, i>>4&15
			b := base
			switch kind {
			case 0:
				b = 5
			case 1:
				b += uint32(x >> 2) //nolint:gosec // small
			case 2:
				b += uint32(rng.IntN(20)) //nolint:gosec // small
			}
			wy := r[0] + sec<<4 + y
			c.SetBiome(uint8(x), int16(wy), uint8(z), b) //nolint:gosec // small
			want[[3]int{x, wy, z}] = b
		}
	}
	return want
}

func checkBiomes(t *testing.T, name string, c *Chunk, want map[[3]int]uint32) {
	t.Helper()
	for at, b := range want {
		if got := c.Biome(uint8(at[0]), int16(at[1]), uint8(at[2])); got != b { //nolint:gosec // small
			t.Fatalf("%s: biome at %v is %d, want %d", name, at, got, b)
		}
	}
}

// TestCompactBiomes checks that compact and shared storages hold the same biomes through a
// save, a send and writes, and that a write never reaches another section or a snapshot.
func TestCompactBiomes(t *testing.T) {
	for seed := range uint64(20) {
		rng := rand.New(rand.NewPCG(seed, 1)) //nolint:gosec // test randomness
		c := New(newTestRegistry(), testRange)
		want := biomeModel(c, rng)
		c.CompactBiomes()
		c.biomeSections = len(c.biomes) // saved in full, however high the blocks reach
		checkBiomes(t, "compacted", c, want)
		for i, b := range c.biomes {
			used := make([]bool, b.palette.Len())
			b.usedValues(used)
			for v, u := range used {
				if !u {
					t.Fatalf("section %d keeps the unused biome %d", i, b.palette.values[v])
				}
			}
		}
		loaded := New(newTestRegistry(), testRange)
		if err := DecodeDiskBiomes(loaded, EncodeBiomes(c, DiskEncoding)); err != nil {
			t.Fatal(err)
		}
		checkBiomes(t, "loaded", loaded, want)

		snap := loaded.Snapshot()
		changed := map[[3]int]uint32{}
		for at, b := range want {
			changed[at] = b
		}
		r := c.Range()
		for range 200 {
			at := [3]int{rng.IntN(16), r[0] + rng.IntN(r[1]-r[0]+1), rng.IntN(16)}
			b := uint32(rng.IntN(40))                                    //nolint:gosec // small
			loaded.SetBiome(uint8(at[0]), int16(at[1]), uint8(at[2]), b) //nolint:gosec // small
			changed[at] = b
		}
		checkBiomes(t, "written", loaded, changed)
		checkBiomes(t, "snapshot", snap, want)
		loaded.CompactBiomes()
		checkBiomes(t, "compacted again", loaded, changed)
		checkBiomes(t, "snapshot after compacting", snap, want)
	}
}

// TestFillBiome checks that filling a section leaves the others and a snapshot alone.
func TestFillBiome(t *testing.T) {
	c := New(newTestRegistry(), testRange)
	want := biomeModel(c, rand.New(rand.NewPCG(9, 9))) //nolint:gosec // test randomness
	c.CompactBiomes()
	snap := c.Snapshot()
	c.FillBiome(1, 30)
	checkBiomes(t, "snapshot", snap, want)
	for at := range want {
		if (at[1]-c.Range()[0])>>4 == 1 {
			want[at] = 30
		}
	}
	checkBiomes(t, "filled", c, want)
}

// BenchmarkDecodeBiomes loads the biomes of a chunk as they are saved: compact, and with the
// unused first palette entry of chunks saved by older versions.
func BenchmarkDecodeBiomes(b *testing.B) {
	for _, name := range []string{"compact", "old"} {
		c := New(newTestRegistry(), testRange)
		for i := range 4096 * len(c.biomes) {
			sec := i >> 12
			c.SetBiome(uint8(i>>8&15), int16(c.Range()[0]+sec<<4+i&15), uint8(i>>4&15), uint32(1+sec/8)) //nolint:gosec // small
		}
		if name == "compact" {
			c.CompactBiomes()
		}
		c.biomeSections = len(c.biomes)
		data := EncodeBiomes(c, DiskEncoding)
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := DecodeDiskBiomes(New(c.br, c.r), data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
