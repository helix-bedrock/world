package store

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/klauspost/compress/zstd"
)

// TestEncoderWindow checks that the codec's small window gives the bytes the default window
// of zstd gives, for every size compressed in one call.
func TestEncoderWindow(t *testing.T) {
	c, err := newCodec(LevelDefault)
	if err != nil {
		t.Fatal(err)
	}
	enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(LevelDefault.zstd()), zstd.WithEncoderCRC(false), zstd.WithEncoderConcurrency(1))
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // test randomness
	// Repeats from far back, so matches reach over the whole body.
	body := make([]byte, streamCompressAt-1)
	for i := range body {
		body[i] = byte(rng.IntN(6))
	}
	copy(body[len(body)-200<<10:], body[:200<<10])
	for _, n := range []int{minCompress, 1000, 1024, 1025, 30 << 10, 128 << 10, 128<<10 + 1, 500 << 10, streamCompressAt - 1} {
		for range 3 {
			from := rng.IntN(len(body) - n + 1)
			in := body[from : from+n]
			if got, want := c.enc.EncodeAll(in, nil), enc.EncodeAll(in, nil); !bytes.Equal(got, want) {
				t.Fatalf("%d bytes: %d compressed bytes differ from the default window's %d", n, len(got), len(want))
			}
		}
	}
}
