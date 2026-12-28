package chunk

import (
	"bytes"
	"testing"
)

// TestSpawnAreasRoundTrip encodes areas and reads them back unchanged.
func TestSpawnAreasRoundTrip(t *testing.T) {
	in := []SpawnArea{
		{MinX: -32, MinY: 60, MinZ: 16, MaxX: -17, MaxY: 80, MaxZ: 31, Type: SpawnAreaOutpost},
		{MinX: 0, MinY: -10, MinZ: 0, MaxX: 15, MaxY: 70, MaxZ: 15, Type: SpawnAreaMonument},
	}
	b := EncodeSpawnAreas(nil, in)
	if len(b) != 4+2*spawnAreaSize {
		t.Fatalf("encoded %d bytes, want %d", len(b), 4+2*spawnAreaSize)
	}
	out, err := DecodeSpawnAreas(nil, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != len(in) || out[0] != in[0] || out[1] != in[1] {
		t.Fatalf("got %+v, want %+v", out, in)
	}
}

// FuzzDecodeSpawnAreas checks the decoder never panics and that what it reads encodes back
// to the bytes it read.
func FuzzDecodeSpawnAreas(f *testing.F) {
	f.Add(EncodeSpawnAreas(nil, []SpawnArea{{MaxX: 15, MaxY: 70, MaxZ: 15, Type: SpawnAreaSwampHut}}))
	f.Add([]byte{0xff, 0xff, 0xff, 0x7f})
	f.Add([]byte{1, 0, 0, 0, 1})
	f.Fuzz(func(t *testing.T, b []byte) {
		areas, err := DecodeSpawnAreas(nil, b)
		if err != nil {
			return
		}
		if got := EncodeSpawnAreas(nil, areas); !bytes.Equal(got, b[:len(got)]) {
			t.Fatalf("re-encoded %x, read from %x", got, b)
		}
	})
}
