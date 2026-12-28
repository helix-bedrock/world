package chunk

import (
	"bytes"
	"io"
	"log/slog"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/helix-bedrock/world/cube"
)

// machineTicks returns n ticks of a machine's backlog in chunk (2, -3): few blocks, asked for
// again and again.
func machineTicks(n int) []ScheduledBlockUpdate {
	rnd := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // test data
	out := make([]ScheduledBlockUpdate, n)
	for i := range out {
		k := rnd.IntN(256)
		out[i] = ScheduledBlockUpdate{Pos: cube.Pos{32 + k&15, -5 + k%3, -48 + k>>4}, Block: uint32(1 + k%4), Tick: int64(5000 + i/750)} //nolint:gosec // small
	}
	return out
}

// TestStoredTicks checks that a long queue comes back whole and in order from its packed form,
// that unpacking gives the bytes BDS's form has, and that a short queue is not packed.
func TestStoredTicks(t *testing.T) {
	bpe := BlockPaletteEncoding{Blocks: newTestRegistry()}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	pos := [2]int32{2, -3}
	for _, n := range []int{0, 10, packFrom - 1, packFrom, 600_000} {
		u := machineTicks(n)
		plain, err := EncodeTicks(bpe, -77, u)
		if err != nil {
			t.Fatal(err)
		}
		stored, err := AppendStoredTicks([]byte("before"), bpe, -77, u)
		if err != nil {
			t.Fatal(err)
		}
		stored = bytes.TrimPrefix(stored, []byte("before"))
		if n < packFrom {
			if !bytes.Equal(stored, plain) {
				t.Errorf("%d ticks: not stored as BDS stores them", n)
			}
		} else if len(stored) > 5*n {
			t.Errorf("%d ticks take %d bytes", n, len(stored))
		}
		if back, err := UnpackTicks(stored); err != nil || !bytes.Equal(back, plain) {
			t.Errorf("%d ticks: unpacked to %d bytes, want the %d BDS stores (%v)", n, len(back), len(plain), err)
		}
		for _, data := range [][]byte{stored, plain} {
			got, clock, err := DecodeTicks(data, bpe, pos, testRange, log)
			if err != nil || clock != -77 || !slices.Equal(got, u) {
				t.Fatalf("%d ticks: read %d at clock %d (%v)", n, len(got), clock, err)
			}
		}
	}
}

// TestUnknownTickForm checks that a queue in a form of a later version is refused, by the reader
// and by the export, so its ticks are never lost without a word.
func TestUnknownTickForm(t *testing.T) {
	bpe := BlockPaletteEncoding{Blocks: newTestRegistry()}
	packed, err := AppendStoredTicks(nil, bpe, 5, machineTicks(packFrom))
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"other first byte": append([]byte{packedTicks + 1}, packed[1:]...),
		"more after it":    append(slices.Clone(packed), 0),
	} {
		log := slog.New(slog.NewTextHandler(io.Discard, nil))
		if got, _, err := DecodeTicks(data, bpe, [2]int32{2, -3}, testRange, log); err == nil {
			t.Errorf("%s: read %d ticks, want an error", name, len(got))
		}
		if _, err := UnpackTicks(data); err == nil {
			t.Errorf("%s: unpacked, want an error", name)
		}
	}
}

// FuzzDecodePackedTicks checks that damaged packed queues are refused, not trusted.
func FuzzDecodePackedTicks(f *testing.F) {
	bpe := BlockPaletteEncoding{Blocks: newTestRegistry()}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	good, err := AppendStoredTicks(nil, bpe, 3, machineTicks(packFrom))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(good)
	f.Add(good[:len(good)/2])
	f.Add([]byte{packedTicks, 0, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0x7f})
	backlog, _ := testBacklog(50, 1)
	if good, err = AppendStoredTicks(nil, bpe, 3, []ScheduledBlockUpdate{{Backlog: backlog}}); err != nil {
		f.Fatal(err)
	}
	f.Add(good[1:])
	f.Fuzz(func(_ *testing.T, data []byte) {
		for _, form := range []byte{packedTicks, backlogTicks} {
			data := append([]byte{form}, data...)
			_, _, _ = DecodeTicks(data, bpe, [2]int32{2, -3}, testRange, log)
			_, _ = UnpackTicks(data)
		}
	})
}

// BenchmarkStoredTicks stores and reads a backlog of a million ticks.
func BenchmarkStoredTicks(b *testing.B) {
	bpe := BlockPaletteEncoding{Blocks: newTestRegistry()}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	u := machineTicks(1_000_000)
	packed, _ := AppendStoredTicks(nil, bpe, 1, u)
	plain, _ := EncodeTicks(bpe, 1, u)
	b.Run("pack", func(b *testing.B) {
		b.ReportAllocs()
		b.ReportMetric(float64(len(packed)), "bytes")
		for b.Loop() {
			_, _ = AppendStoredTicks(nil, bpe, 1, u)
		}
	})
	b.Run("read packed", func(b *testing.B) {
		for b.Loop() {
			_, _, _ = DecodeTicks(packed, bpe, [2]int32{2, -3}, testRange, log)
		}
	})
	b.Run("plain", func(b *testing.B) {
		b.ReportAllocs()
		b.ReportMetric(float64(len(plain)), "bytes")
		for b.Loop() {
			_, _ = EncodeTicks(bpe, 1, u)
		}
	})
}
