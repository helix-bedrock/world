package mcdb

import (
	"bytes"
	"compress/zlib"
	"testing"

	"github.com/helix-bedrock/protocol/nbt"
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

// TestStructureBlockless round-trips a structure saved without blocks: BDS writes one empty
// index list and an empty palette, and reading it back gives a structure with no cells.
func TestStructureBlockless(t *testing.T) {
	in := &StructureTemplate{Size: [3]int32{2, 3, 4}, Origin: [3]int32{1, 2, 3}, PositionData: map[int32]map[string]any{},
		Entities: []map[string]any{{"identifier": "minecraft:cow"}}}
	raw, err := in.Encode()
	if err != nil {
		t.Fatal(err)
	}
	m, err := in.Compound()
	if err != nil {
		t.Fatal(err)
	}
	body, _ := m["structure"].(map[string]any)
	if pal, _ := body["palette"].(map[string]any); len(pal) != 0 {
		t.Errorf("palette %v, want empty", pal)
	}
	out, err := DecodeStructureTemplate(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Blockless() || out.Size != in.Size || len(out.Entities) != 1 {
		t.Errorf("got %+v", out)
	}
}

// TestStructureCompressed checks an .mcstructure saved with compression 1, as BDS
// 1.26.70 exports them: the structure compound zlib-compressed in a byte array, its
// block indices one int array. The nbt package decodes both arrays inside an any as
// fixed-size Go arrays, which the decoder once rejected.
func TestStructureCompressed(t *testing.T) {
	body := map[string]any{
		"block_indices": []any{[8]int32{0, -1, -1, -1, -1, -1, -1, 0}},
		"entities":      []any{},
		"palette": map[string]any{"default": map[string]any{
			"block_palette":       []any{map[string]any{"name": "minecraft:stone", "states": map[string]any{}, "version": int32(1)}},
			"block_position_data": map[string]any{},
		}},
	}
	plain, err := nbt.MarshalEncoding(body, nbt.LittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	if _, err := zw.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	root := map[string]any{
		"compression":            int32(1),
		"format_version":         int32(2),
		"size":                   []int32{2, 2, 2},
		"structure":              z.Bytes(),
		"structure_world_origin": []int32{1, 2, 3},
	}
	raw, err := nbt.MarshalEncoding(root, nbt.LittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecodeStructureTemplate(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Origin != [3]int32{1, 2, 3} || len(got.Palette) != 1 || got.Layers[0][7] != 0 || got.Layers[0][1] != -1 {
		t.Fatalf("got %+v", got)
	}
}
