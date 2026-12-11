package mcdb

import (
	"testing"
)

// TestStructureRoundTrip checks a structure comes back as it was stored.
func TestStructureRoundTrip(t *testing.T) {
	st := NewStructureTemplate([3]int32{2, 3, 4}, [3]int32{10, 64, -5})
	st.Palette = []map[string]any{{"name": "minecraft:stone", "states": map[string]any{}, "version": int32(1)}}
	st.Layers[0][st.Index(1, 2, 3)] = 0
	st.PositionData[st.Index(1, 2, 3)] = map[string]any{"block_entity_data": map[string]any{"id": "Chest"}}
	st.Layers[1][st.Index(1, 2, 3)] = 0
	st.Entities = []map[string]any{{"identifier": "minecraft:pig"}}
	raw, err := st.Encode()
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeStructureTemplate(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Size != st.Size || got.Origin != st.Origin || len(got.Palette) != 1 || len(got.Entities) != 1 {
		t.Fatalf("got %+v", got)
	}
	for l := range st.Layers {
		for i, v := range st.Layers[l] {
			if got.Layers[l][i] != v {
				t.Fatalf("layer %d cell %d: %d, want %d", l, i, got.Layers[l][i], v)
			}
		}
	}
	if _, ok := got.PositionData[st.Index(1, 2, 3)]["block_entity_data"]; !ok {
		t.Fatal("position data lost")
	}
}

// TestStructureName checks the default namespace.
func TestStructureName(t *testing.T) {
	if StructureName("house") != "mystructure:house" || StructureName("a:b") != "a:b" {
		t.Fatal("bad names")
	}
}

// FuzzDecodeStructure checks decoding never panics.
func FuzzDecodeStructure(f *testing.F) {
	st := NewStructureTemplate([3]int32{1, 1, 1}, [3]int32{})
	raw, _ := st.Encode()
	f.Add(raw)
	f.Fuzz(func(_ *testing.T, b []byte) { _, _ = DecodeStructureTemplate(b) })
}
