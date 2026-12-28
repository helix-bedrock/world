// Package itemupgrader gives items saved by older versions of Minecraft: Bedrock Edition
// their current names, using pmmp's BedrockItemUpgradeSchema files (CC0-1.0), which are
// embedded.
//
// Saved items carry no version, so every rename there ever was applies to every item. The
// renames are worked out once, when the Upgrader is made: an item with a current name costs
// one map lookup.
package itemupgrader

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed schemas/*.json
var schemasFS embed.FS

// blockItemsData maps the block items of 1.12 to their blocks.
//
//go:embed block_items.json
var blockItemsData []byte

// numericIDsData maps the item names of 1.16 to the numbers that stood for them before 1.6.
//
//go:embed numeric_ids.json
var numericIDsData []byte

// schema is what one version changed, in BedrockItemUpgradeSchema's JSON format.
type schema struct {
	// RenamedIDs maps old names to new ones; the aux value stays.
	RenamedIDs map[string]string `json:"renamedIds"`
	// RemappedMetas maps an old name and aux value to a name of its own, with aux value 0.
	RemappedMetas map[string]map[string]string `json:"remappedMetas"`
}

// oldItem is what became of one old name.
type oldItem struct {
	// name is the current name for the aux values not in byMeta.
	name string
	// byMeta is the current name for each aux value that has one of its own.
	byMeta map[int16]string
}

// Upgrader knows the current names of old items. It is never changed once made, so it is
// safe for concurrent use.
type Upgrader struct {
	old    map[string]oldItem
	blocks map[string]string
	ids    map[int16]string
}

// New returns an Upgrader with every embedded schema applied.
func New() (*Upgrader, error) {
	files, err := fs.Glob(schemasFS, "schemas/*.json")
	if err != nil {
		return nil, fmt.Errorf("itemupgrader: list schemas: %w", err)
	}
	// Glob sorts by name, and the names start with the schema order.
	schemas := make([]schema, len(files))
	for i, f := range files {
		b, err := schemasFS.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("itemupgrader: read %s: %w", f, err)
		}
		if err := json.Unmarshal(b, &schemas[i]); err != nil {
			return nil, fmt.Errorf("itemupgrader: decode %s: %w", f, err)
		}
	}
	u := &Upgrader{old: map[string]oldItem{}, ids: map[int16]string{}}
	if err := u.compile(schemas); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(blockItemsData, &u.blocks); err != nil {
		return nil, fmt.Errorf("itemupgrader: decode block items: %w", err)
	}
	var ids map[string]int16
	if err := json.Unmarshal(numericIDsData, &ids); err != nil {
		return nil, fmt.Errorf("itemupgrader: decode numeric IDs: %w", err)
	}
	for name, id := range ids {
		u.ids[id] = name
	}
	return u, nil
}

// compile works out where every old name ends up after all schemas.
func (u *Upgrader) compile(schemas []schema) error {
	metas := map[string]map[int16]bool{} // the aux values that ever had a name of their own
	for _, s := range schemas {
		for name := range s.RenamedIDs {
			if metas[name] == nil {
				metas[name] = map[int16]bool{}
			}
		}
		for name, by := range s.RemappedMetas {
			if metas[name] == nil {
				metas[name] = map[int16]bool{}
			}
			for m := range by {
				meta, err := strconv.ParseInt(m, 10, 16)
				if err != nil {
					return fmt.Errorf("itemupgrader: aux value of %s: %w", name, err)
				}
				metas[name][int16(meta)] = true
			}
		}
	}
	for name := range metas {
		end, met := follow(schemas, name, "", metas)
		it := oldItem{name: end}
		for meta := range met {
			if it.byMeta == nil {
				it.byMeta = map[int16]string{}
			}
			it.byMeta[meta], _ = follow(schemas, name, strconv.Itoa(int(meta)), metas)
		}
		u.old[name] = it
	}
	return nil
}

// follow takes a name and aux value through every schema. Meta "" is an aux value no schema
// names; met is then every aux value named on the way.
func follow(schemas []schema, name, meta string, metas map[string]map[int16]bool) (end string, met map[int16]bool) {
	met = map[int16]bool{}
	for _, s := range schemas {
		for m := range metas[name] {
			met[m] = true
		}
		if to, ok := s.RemappedMetas[name][meta]; ok {
			name, meta = to, "0"
		} else if to, ok := s.RenamedIDs[name]; ok {
			name = to
		}
	}
	return name, met
}

// Upgrade returns the current name and aux value of a saved item. A name that is current, or
// that no version ever had, comes back as it is.
func (u *Upgrader) Upgrade(name string, meta int16) (string, int16) {
	it, ok := u.old[name]
	if !ok {
		// Old versions wrote some names with capitals.
		lower := strings.ToLower(name)
		if lower == name {
			return name, meta
		}
		if it, ok = u.old[lower]; !ok {
			return name, meta
		}
	}
	if to, ok := it.byMeta[meta]; ok {
		return to, 0
	}
	return it.name, meta
}

// Split reports whether the old item called name became several items, one of them called to.
func (u *Upgrader) Split(name, to string) bool {
	for _, n := range u.old[strings.ToLower(name)].byMeta {
		if n == to {
			return true
		}
	}
	return false
}

// Block returns the block a block item of 1.12 or older placed, by the names of then. Such
// items were saved without their block: its aux value is the item's.
func (u *Upgrader) Block(name string) (string, bool) {
	b, ok := u.blocks[strings.ToLower(name)]
	return b, ok
}

// NumericName returns the name of an item saved by a number, as before 1.6.
func (u *Upgrader) NumericName(id int16) (string, bool) {
	name, ok := u.ids[id]
	return name, ok
}

// BlockItems returns the names of the block items Block knows, in no order.
func (u *Upgrader) BlockItems() []string { return slices.Collect(maps.Keys(u.blocks)) }
