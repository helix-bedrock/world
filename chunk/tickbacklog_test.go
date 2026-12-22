package chunk

import (
	"bytes"
	"io"
	"log/slog"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/helix-bedrock/world/cube"
)

// testBacklog returns a backlog of n ticks for blocks in chunk (2, -3), some cancelled, half of
// the rest in pages and half open, and the ticks of it that are to run.
func testBacklog(n int, seed uint64) (*TickBacklog, []ScheduledBlockUpdate) {
	rnd := rand.New(rand.NewPCG(seed, 2)) //nolint:gosec // test data
	b := &TickBacklog{Shift: -300}
	for i := range 300 {
		b.Blocks = append(b.Blocks, TickBlock{Pos: cube.Pos{32 + i&15, -5 + i>>8, -48 + i>>4&15}, Block: uint32(1 + i%4), Cancelled: i%7 == 0}) //nolint:gosec // small
	}
	var paged []BacklogTick
	var want []ScheduledBlockUpdate
	for i := range n {
		t := BacklogTick{Time: int64(5000 + i/750 + rnd.IntN(3)), Block: int32(rnd.IntN(300)), Priority: int8(rnd.IntN(3) - 1)} //nolint:gosec // small
		if rnd.IntN(50) == 0 {
			t.Time += int64(rnd.IntN(72_000))
		}
		k := &b.Blocks[t.Block]
		k.N++
		k.Late = max(k.Late, t.Time)
		if !k.Cancelled {
			want = append(want, ScheduledBlockUpdate{Pos: k.Pos, Block: k.Block, Tick: t.Time})
		}
		if rnd.IntN(2) == 0 {
			b.Open = append(b.Open, t)
			continue
		}
		t.Time -= b.Shift
		paged = append(paged, t)
	}
	b.Pages = PackTickPages(nil, paged)
	slices.SortStableFunc(b.Pages, func(a, b TickPage) int { return int(a.First - b.First) })
	return b, want
}

// sortTicks orders ticks so that two lists of the same ones are equal.
func sortTicks(u []ScheduledBlockUpdate) []ScheduledBlockUpdate {
	slices.SortFunc(u, func(a, b ScheduledBlockUpdate) int {
		if a.Tick != b.Tick {
			return int(a.Tick - b.Tick)
		}
		return slices.Compare(append(a.Pos[:], int(a.Block)), append(b.Pos[:], int(b.Block)))
	})
	return u
}

// TestStoredBacklog checks that a queue with a backlog comes back with every tick, stored,
// unpacked and listed plainly, and that a damaged one is refused.
func TestStoredBacklog(t *testing.T) {
	bpe := BlockPaletteEncoding{Blocks: newTestRegistry()}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	pos := [2]int32{2, -3}
	for _, n := range []int{1, 100, 200_000} {
		b, want := testBacklog(n, uint64(n)) //nolint:gosec // positive
		near := machineTicks(20)
		all := sortTicks(append(slices.Clone(near), want...))
		stored, err := AppendStoredTicks(nil, bpe, 77, slices.Insert(slices.Clone(near), 3, ScheduledBlockUpdate{Backlog: b}))
		if err != nil {
			t.Fatal(err)
		}
		got, clock, err := DecodeTicks(stored, bpe, pos, testRange, log)
		if err != nil || clock != 77 {
			t.Fatalf("%d ticks: clock %d, %v", n, clock, err)
		}
		last := len(got) - 1
		if !slices.Equal(got[:last], near) {
			t.Fatalf("%d ticks: the near part changed", n)
		}
		for i, k := range got[last].Backlog.Blocks {
			if w := b.Blocks[i]; k != w {
				t.Fatalf("%d ticks: block %d is %+v, want %+v", n, i, k, w)
			}
		}
		plain, err := PlainTicks(got)
		if err != nil || !slices.Equal(sortTicks(plain), all) {
			t.Fatalf("%d ticks: %d came back, want %d, or others: %v", n, len(plain), len(all), err)
		}
		bds, err := UnpackTicks(stored)
		if err != nil {
			t.Fatal(err)
		}
		if got, _, err = DecodeTicks(bds, bpe, pos, testRange, log); err != nil || !slices.Equal(sortTicks(got), all) {
			t.Fatalf("%d ticks: unpacked has %d, want %d, or others: %v", n, len(got), len(all), err)
		}
		again, err := AppendStoredTicks(nil, bpe, 77, append(slices.Clone(near), ScheduledBlockUpdate{Backlog: b}))
		if err != nil || !bytes.Equal(again, stored) {
			t.Fatalf("%d ticks: storing twice differs: %v", n, err)
		}
		for _, bad := range [][]byte{stored[:len(stored)-1], append(slices.Clone(stored), 0), stored[:1]} {
			if _, _, err := DecodeTicks(bad, bpe, pos, testRange, log); err == nil {
				t.Fatalf("%d ticks: %d of %d bytes were read", n, len(bad), len(stored))
			}
			if _, err := UnpackTicks(bad); err == nil {
				t.Fatalf("%d ticks: %d of %d bytes were unpacked", n, len(bad), len(stored))
			}
		}
	}
}

// TestTickPages checks that pages keep every tick in order and stay within their bounds.
func TestTickPages(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // test data
	ticks := make([]BacklogTick, 0, 200_002)
	for range 200_000 {
		ticks = append(ticks, BacklogTick{Time: int64(rnd.IntN(3000)) - 1000, Block: rnd.Int32N(1 << 24), Priority: int8(rnd.IntN(256) - 128)}) //nolint:gosec // in range
	}
	ticks = append(ticks, BacklogTick{Time: math.MaxInt32, Block: math.MaxInt32}, BacklogTick{Time: math.MinInt32})
	pages := PackTickPages(nil, ticks) // sorts ticks
	var got []BacklogTick
	var err error
	for i := range pages {
		p := &pages[i]
		if p.N > TickPageSize || p.Last-p.First >= tickPageSpan {
			t.Fatalf("page %d holds %d ticks from %d to %d", i, p.N, p.First, p.Last)
		}
		if got, err = p.Append(got); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(got, ticks) {
		t.Fatal("ticks changed")
	}
}

// BenchmarkTickPage packs and reads a full page of a machine's ticks.
func BenchmarkTickPage(b *testing.B) {
	ticks := make([]BacklogTick, TickPageSize)
	for i := range ticks {
		ticks[i] = BacklogTick{Time: int64(i / 3700), Block: int32(i % 3700 * 3)} //nolint:gosec // small
	}
	pages := PackTickPages(nil, ticks)
	b.Run("pack", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			pages = PackTickPages(pages[:0], ticks)
		}
		b.ReportMetric(float64(pages[0].Size()), "B/page")
	})
	b.Run("read", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			ticks, _ = pages[0].Append(ticks[:0])
		}
	})
}
