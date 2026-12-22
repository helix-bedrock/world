package chunk

import (
	"reflect"
	"testing"

	"github.com/helix-bedrock/world/itemupgrader"
	"github.com/helix-bedrock/world/nbtkey"
)

// TestUpgradeState checks saved states outside chunks: from before 1.13, from before the
// planks were split, and a current one, which must come back as the same map.
func TestUpgradeState(t *testing.T) {
	u, err := NewUpgrader()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   map[string]any
		want string
	}{
		{map[string]any{nbtkey.BlockName: "minecraft:planks", "val": int16(3)}, "minecraft:jungle_planks"},
		{map[string]any{nbtkey.BlockName: "minecraft:planks", nbtkey.States: map[string]any{"wood_type": "acacia"}, nbtkey.Version: int32(17959425)}, "minecraft:acacia_planks"},
	} {
		got, err := u.UpgradeState(c.in)
		if err != nil || got[nbtkey.BlockName] != c.want || got[nbtkey.Version] != CurrentBlockVersion {
			t.Errorf("%v became %v (%v), want %s", c.in, got, err, c.want)
		}
	}
	now := map[string]any{nbtkey.BlockName: "minecraft:stone", nbtkey.States: map[string]any{}, nbtkey.Version: int32(18491392)}
	got, err := u.UpgradeState(now)
	if err != nil || reflect.ValueOf(got).Pointer() != reflect.ValueOf(now).Pointer() {
		t.Errorf("a current state became %v (%v)", got, err)
	}
}

// TestLegacyBlockItems checks that every block item of 1.12 has a block of then with aux
// value 0.
func TestLegacyBlockItems(t *testing.T) {
	u, err := NewUpgrader()
	if err != nil {
		t.Fatal(err)
	}
	items, err := itemupgrader.New()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range items.BlockItems() {
		block, _ := items.Block(name)
		if _, err := u.LegacyState(block, 0); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
