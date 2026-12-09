package mcdb

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Values from a world saved by BDS 1.26.70.
const (
	poiIndexHex  = "0212706f692e302e726567696f6e732e2d342e30fcffffff0000000012706f692e302e726567696f6e732e2d332e30fdffffff00000000"
	poiRegionHex = "04f6f39801080001f5f98001100001f5eb6401080001f5e73c01080001"
	poiTypesHex  = "020000136d696e6563726166743a746f6f6c736d697468010015" +
		"6d696e6563726166743a776561706f6e736d697468"
)

func mustHex(t testing.TB, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestPOIKeys(t *testing.T) {
	if k := LevelKeyPOIRegions(Overworld); k != "poi.0.regions" {
		t.Fatal(k)
	}
	k := LevelKeyPOIRegion(Nether, -1, 3)
	if k != "poi.1.regions.-1.3" {
		t.Fatal(k)
	}
	if d, x, z, ok := ParsePOIRegionKey(k); !ok || d != Nether || x != -1 || z != 3 {
		t.Fatal(d, x, z, ok)
	}
	for _, bad := range []string{"poi.0.regions", "poi_types", "poi.0.regions.1", "poi.0.regions.+1.0", "poi.0.regions.01.0", "poi.x.regions.0.0", "poi.0.regions.0.0.0"} {
		if _, _, _, ok := ParsePOIRegionKey(bad); ok {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestPOIRoundTrip(t *testing.T) {
	idx := mustHex(t, poiIndexHex)
	refs, err := DecodePOIRegionIndex(idx)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 2 || refs[0].Key != "poi.0.regions.-4.0" || refs[0].X != -4 || refs[1].X != -3 || refs[1].Z != 0 {
		t.Fatalf("%+v", refs)
	}
	if got := AppendPOIRegionIndex(nil, refs); !bytes.Equal(got, idx) {
		t.Fatalf("index re-encoded to %x", got)
	}

	reg := mustHex(t, poiRegionHex)
	pois, err := DecodePOIRegion(reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(pois) != 4 || pois[0].Type != 8 || pois[1].Type != 16 || pois[0].Count != 1 {
		t.Fatalf("%+v", pois)
	}
	if x, y, z := pois[0].BlockPos(-4, 0, -64); x != -4*512+502 || y != -64+121 || z != 102 {
		t.Fatal(x, y, z)
	}
	x, y, z := pois[0].BlockPos(-4, 0, -64)
	if p := NewPOI(x, y, z, -64, 8, 1); p != pois[0] {
		t.Fatalf("NewPOI gave %+v, want %+v", p, pois[0])
	}
	if got := AppendPOIRegion(nil, pois); !bytes.Equal(got, reg) {
		t.Fatalf("region re-encoded to %x", got)
	}

	typ := mustHex(t, poiTypesHex)
	types, err := DecodePOITypes(typ)
	if err != nil {
		t.Fatal(err)
	}
	if len(types) != 2 || types[1] != (POIType{1, "minecraft:weaponsmith"}) {
		t.Fatalf("%+v", types)
	}
	if got := AppendPOITypes(nil, types); !bytes.Equal(got, typ) {
		t.Fatalf("types re-encoded to %x", got)
	}

	for _, bad := range [][]byte{nil, {0x80}, {5, 1, 2}, append(reg[:len(reg):len(reg)], 0)} {
		if _, err := DecodePOIRegion(bad); err == nil {
			t.Errorf("region %x decoded", bad)
		}
	}
	if _, err := DecodePOIRegionIndex(idx[:len(idx)-1]); err == nil {
		t.Error("short index decoded")
	}
	if _, err := DecodePOITypes(typ[:len(typ)-1]); err == nil {
		t.Error("short types decoded")
	}
}

func FuzzPOI(f *testing.F) {
	f.Add(mustHex(f, poiIndexHex))
	f.Add(mustHex(f, poiRegionHex))
	f.Add(mustHex(f, poiTypesHex))
	f.Fuzz(func(t *testing.T, b []byte) {
		// A count or length may be a non-minimal varint, so only check that
		// a re-encoding decodes again.
		if refs, err := DecodePOIRegionIndex(b); err == nil {
			if again, err := DecodePOIRegionIndex(AppendPOIRegionIndex(nil, refs)); err != nil || len(again) != len(refs) {
				t.Fatal(err)
			}
		}
		if pois, err := DecodePOIRegion(b); err == nil {
			if again, err := DecodePOIRegion(AppendPOIRegion(nil, pois)); err != nil || len(again) != len(pois) {
				t.Fatal(err)
			}
		}
		if types, err := DecodePOITypes(b); err == nil {
			if again, err := DecodePOITypes(AppendPOITypes(nil, types)); err != nil || len(again) != len(types) {
				t.Fatal(err)
			}
		}
	})
}
