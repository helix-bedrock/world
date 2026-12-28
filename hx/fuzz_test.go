package hx

import "testing"

// FuzzDecodeTerrain checks that a damaged terrain record, and a chunk built
// from one that decodes, give an error and never panic.
func FuzzDecodeTerrain(f *testing.F) {
	reg := newTestRegistry()
	table := NewBlockTable(reg, nil)
	rec, err := AppendChunk(nil, filledChunk(reg), table, []ChunkKey{{Tag: ',', Value: []byte{42}}}, nil)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(rec)
	f.Add([]byte{terrainVersion})
	f.Fuzz(func(_ *testing.T, b []byte) {
		var tr Terrain
		if DecodeTerrain(b, &tr) != nil {
			return
		}
		_, _ = DecodeChunk(&tr, table, nil, testRange)
	})
}

// FuzzDecodeObjects checks that a damaged objects record gives an error and
// never panics, and that the cuts of every shell it accepts can be walked.
func FuzzDecodeObjects(f *testing.F) {
	f.Add([]byte{objectsVersion, 2, secObjKey, 2, 'v', 1})
	f.Add([]byte{objectsVersion, 2, secBlockEntity, 5, 1, 0, 3, 1, 0})
	f.Fuzz(func(_ *testing.T, b []byte) {
		var o Objects
		if DecodeObjects(b, &o) != nil {
			return
		}
		for _, s := range o.BlockEntities {
			s.EachCut(func(int, int, uint32) {})
		}
		for _, e := range o.Entities {
			e.Shell.EachCut(func(int, int, uint32) {})
		}
	})
}
