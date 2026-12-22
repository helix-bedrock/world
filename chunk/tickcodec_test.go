package chunk

import (
	"bytes"
	"io"
	"log/slog"
	"slices"
	"testing"

	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/world/cube"
	"github.com/helix-bedrock/world/nbtkey"
)

// reflectTicks is a tick queue as the general NBT encoder writes it, the
// reference EncodeTicks must match byte for byte.
type reflectTicks struct {
	CurrentTick int32            `nbt:"currentTick"`
	TickList    []map[string]any `nbt:"tickList"`
}

// encodeTicksReflect encodes updates through reflection, entry by entry.
func encodeTicksReflect(t testing.TB, bpe BlockPaletteEncoding, tick int32, updates []ScheduledBlockUpdate) []byte {
	list := make([]map[string]any, len(updates))
	for i, u := range updates {
		list[i] = map[string]any{
			nbtkey.X: int32(u.Pos[0]), nbtkey.Y: int32(u.Pos[1]), nbtkey.Z: int32(u.Pos[2]),
			nbtkey.Time: u.Tick, nbtkey.BlockState: bpe.EncodeBlockState(u.Block),
		}
	}
	b, err := nbt.MarshalEncoding(reflectTicks{CurrentTick: tick, TickList: list}, nbt.LittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// fluidTicks returns n ticks in chunk (2, -3) over a few block states, as
// generated terrain holds them.
func fluidTicks(n int) []ScheduledBlockUpdate {
	out := make([]ScheduledBlockUpdate, n)
	for i := range out {
		out[i] = ScheduledBlockUpdate{
			Pos:   cube.Pos{32 + i%16, -64 + i/256%384, -48 + i/16%16},
			Block: uint32(3 + i%3), Tick: int64(1000 + i%7),
		}
	}
	return out
}

func TestEncodeTicksMatchesReflect(t *testing.T) {
	bpe := BlockPaletteEncoding{Blocks: newTestRegistry()}
	for _, n := range []int{0, 1, 5, 3000} {
		u := fluidTicks(n)
		got, err := EncodeTicks(bpe, -77, u)
		if err != nil {
			t.Fatal(err)
		}
		if want := encodeTicksReflect(t, bpe, -77, u); !bytes.Equal(got, want) {
			t.Fatalf("n=%d: bytes differ from the reflect encoder", n)
		}
	}
}

// TestAppendTicks checks that AppendTicks keeps dst and adds EncodeTicks' bytes, also
// when reusing a buffer that held a longer queue.
func TestAppendTicks(t *testing.T) {
	bpe := BlockPaletteEncoding{Blocks: newTestRegistry()}
	buf := []byte("head")
	for _, n := range []int{3000, 5, 0} {
		u := fluidTicks(n)
		want, err := EncodeTicks(bpe, 9, u)
		if err != nil {
			t.Fatal(err)
		}
		got, err := AppendTicks(buf[:4], bpe, 9, u)
		if err != nil {
			t.Fatal(err)
		}
		if string(got[:4]) != "head" || !bytes.Equal(got[4:], want) {
			t.Fatalf("n=%d: appended bytes differ", n)
		}
		buf = got
	}
}

func TestDecodeTicksFastMatchesSlow(t *testing.T) {
	bpe := BlockPaletteEncoding{Blocks: newTestRegistry()}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	pos := [2]int32{2, -3}
	u := fluidTicks(500)
	// An entry outside the chunk and one of an unknown block.
	u = append(u, ScheduledBlockUpdate{Pos: cube.Pos{0, 0, 0}, Block: 3}, ScheduledBlockUpdate{Pos: cube.Pos{33, 0, -47}, Block: 999})
	enc, err := EncodeTicks(bpe, 12, u)
	if err != nil {
		t.Fatal(err)
	}
	// An extra field in an entry and at the root, as other writers may add.
	extra, err := nbt.MarshalEncoding(map[string]any{
		nbtkey.CurrentTick: int32(5), "other": []int32{1, 2},
		nbtkey.TickList: []map[string]any{{nbtkey.X: int32(40), nbtkey.Y: int32(1), nbtkey.Z: int32(-40), nbtkey.Time: int64(9), "note": "x",
			nbtkey.BlockState: bpe.EncodeBlockState(4)}},
	}, nbt.LittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	for i, data := range [][]byte{enc, extra} {
		fast, cur, _, err := decodeTicksFast(data, bpe, pos, testRange, func(error) {})
		if err != nil {
			t.Fatalf("case %d: fast path refused: %v", i, err)
		}
		slow, scur, err := decodeTicksSlow(data, bpe, pos, testRange, log)
		if err != nil {
			t.Fatal(err)
		}
		if int64(cur) != scur || !slices.Equal(fast, slow) {
			t.Fatalf("case %d: fast %d %v, slow %d %v", i, cur, len(fast), scur, len(slow))
		}
	}
	// A coordinate of the wrong type goes to the general decoder.
	odd, _ := nbt.MarshalEncoding(map[string]any{nbtkey.TickList: []map[string]any{{nbtkey.X: int16(1)}}}, nbt.LittleEndian)
	if _, _, _, err := decodeTicksFast(odd, bpe, pos, testRange, func(error) {}); err == nil {
		t.Fatal("fast path read a short x")
	}
}

func BenchmarkTickCodec(b *testing.B) {
	bpe := BlockPaletteEncoding{Blocks: newTestRegistry()}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	u := fluidTicks(2800)
	data, _ := EncodeTicks(bpe, 1, u)
	b.Run("encode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = EncodeTicks(bpe, 1, u)
		}
	})
	b.Run("append", func(b *testing.B) {
		var buf []byte
		b.ReportAllocs()
		for b.Loop() {
			buf, _ = AppendTicks(buf[:0], bpe, 1, u)
		}
	})
	b.Run("encode-reflect", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			encodeTicksReflect(b, bpe, 1, u)
		}
	})
	b.Run("decode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _, _ = DecodeTicks(data, bpe, [2]int32{2, -3}, testRange, log)
		}
	})
	b.Run("decode-slow", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _, _ = decodeTicksSlow(data, bpe, [2]int32{2, -3}, testRange, log)
		}
	})
}
