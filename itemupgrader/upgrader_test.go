package itemupgrader

import "testing"

func newUpgrader(t testing.TB) *Upgrader {
	t.Helper()
	u, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// TestUpgrade checks old names of each kind: renamed, split by aux value, renamed after a
// split, saved with capitals, and current names left alone.
func TestUpgrade(t *testing.T) {
	u := newUpgrader(t)
	for _, c := range []struct {
		name string
		meta int16
		want string
		aux  int16
	}{
		{"minecraft:planks", 0, "minecraft:oak_planks", 0},
		{"minecraft:planks", 3, "minecraft:jungle_planks", 0},
		{"minecraft:log", 1, "minecraft:spruce_log", 0},
		{"minecraft:log2", 1, "minecraft:dark_oak_log", 0},
		{"minecraft:dye", 4, "minecraft:lapis_lazuli", 0},
		{"minecraft:wool", 14, "minecraft:red_wool", 0},
		{"minecraft:spawn_egg", 10, "minecraft:chicken_spawn_egg", 0},
		{"minecraft:muttonRaw", 0, "minecraft:mutton", 0},
		{"minecraft:horsearmoriron", 25, "minecraft:iron_horse_armor", 25},
		{"minecraft:turtle_shell_piece", 0, "minecraft:turtle_scute", 0},
		{"minecraft:grass", 0, "minecraft:grass_block", 0},
		{"minecraft:potion", 5, "minecraft:potion", 5},
		{"minecraft:oak_planks", 0, "minecraft:oak_planks", 0},
		{"pack:Ruby", 2, "pack:Ruby", 2},
	} {
		if n, m := u.Upgrade(c.name, c.meta); n != c.want || m != c.aux {
			t.Errorf("%s %d is %s %d, want %s %d", c.name, c.meta, n, m, c.want, c.aux)
		}
	}
	if !u.Split("minecraft:planks", "minecraft:acacia_planks") || u.Split("minecraft:planks", "minecraft:stone") {
		t.Error("planks became the planks of each wood and nothing else")
	}
	if n, ok := u.NumericName(5); !ok || n != "minecraft:planks" {
		t.Errorf("item 5 is %q, want planks", n)
	}
}

// TestUpgradeSettles checks that no upgraded name is itself an old one, so an item read
// twice stays what it became.
func TestUpgradeSettles(t *testing.T) {
	u := newUpgrader(t)
	check := func(from, to string) {
		if again, _ := u.Upgrade(to, 0); again != to {
			t.Errorf("%s became %s, then %s", from, to, again)
		}
	}
	for name, it := range u.old {
		// A name whose aux values all became items of their own stays for the others.
		if it.byMeta == nil {
			check(name, it.name)
		}
		for _, to := range it.byMeta {
			check(name, to)
		}
	}
}

// BenchmarkUpgradeCurrent is the cost for an item with a current name.
func BenchmarkUpgradeCurrent(b *testing.B) {
	u := newUpgrader(b)
	b.ReportAllocs()
	for b.Loop() {
		u.Upgrade("minecraft:diamond_pickaxe", 0)
	}
}
