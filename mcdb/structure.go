package mcdb

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/world/dbkey"
	"github.com/helix-bedrock/world/nbtkey"
)

// Saved structures as BDS 1.26.70 keeps them: the .mcstructure compound, little-endian NBT,
// stored under dbkey.StructureTemplatePrefix + the structure's full name. Structure blocks and
// /structure share them.

// StructureNamespace is the namespace BDS gives a structure name typed without one.
const StructureNamespace = "mystructure"

// structureFormatVersion is the format_version BDS 1.26.70 writes.
const structureFormatVersion = 2

// StructureVoid is the palette index of a cell the structure leaves alone: no block saved
// there (structure void, or nothing on a layer).
const StructureVoid = -1

// ErrBadStructure is returned for a stored structure that is not a structure compound.
var ErrBadStructure = errors.New("mcdb: bad structure template")

// StructureTemplate is a saved structure. A cell's index is z + Size[2]*(y + Size[1]*x).
type StructureTemplate struct {
	// Size is the structure's size on each axis.
	Size [3]int32
	// Origin is where the structure's corner was in the world it was saved from.
	Origin [3]int32
	// Layers holds two palette indices per cell: layer 0 the block, layer 1 the extra block
	// (water in a waterlogged block), StructureVoid for none.
	Layers [2][]int32
	// Palette is the block states the indices name, as {name, states, version} compounds.
	Palette []map[string]any
	// PositionData is per cell index: block_entity_data (the block entity's saved compound,
	// its x, y, z those it had where it was saved) and tick_queue_data.
	PositionData map[int32]map[string]any
	// Entities are the saved entities, each as its chunk save, positions where they were.
	Entities []map[string]any
}

// Blockless reports whether the structure was saved without blocks: it has no cells (Layers
// empty) though its size is not zero, and places only its entities.
func (t *StructureTemplate) Blockless() bool {
	return len(t.Layers[0]) == 0 && t.Cells() > 0
}

// structureEntities reads the saved entities of a structure compound.
func structureEntities(body map[string]any) []map[string]any {
	var out []map[string]any
	ents, _ := body[nbtkey.Entities].([]any)
	for _, v := range ents {
		if m, ok := v.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// Cells is the number of cells in the structure.
func (t *StructureTemplate) Cells() int {
	return int(t.Size[0]) * int(t.Size[1]) * int(t.Size[2])
}

// Index is a cell's index.
func (t *StructureTemplate) Index(x, y, z int32) int32 {
	return z + t.Size[2]*(y+t.Size[1]*x)
}

// NewStructureTemplate is an empty structure of a size saved at origin: every cell void.
func NewStructureTemplate(size, origin [3]int32) *StructureTemplate {
	t := &StructureTemplate{Size: size, Origin: origin, PositionData: map[int32]map[string]any{}}
	for l := range t.Layers {
		t.Layers[l] = make([]int32, t.Cells())
		for i := range t.Layers[l] {
			t.Layers[l][i] = StructureVoid
		}
	}
	return t
}

// StructureTemplateKey is the level key a structure is stored under. name must be full
// (see StructureName).
func StructureTemplateKey(name string) string { return dbkey.StructureTemplatePrefix + name }

// StructureName is the full name of a structure as BDS names one: given without a namespace,
// it is put in StructureNamespace.
func StructureName(name string) string {
	if strings.Contains(name, ":") {
		return name
	}
	return StructureNamespace + ":" + name
}

// structureRoot is the stored compound, in BDS's order.
type structureRoot struct {
	// Compression is 0: BDS writes the structure compound plain.
	Compression int32 `nbt:"compression"`
	// FormatVersion is BDS 1.26.70's, 2.
	FormatVersion int32         `nbt:"format_version"`
	Size          []int32       `nbt:"size"`
	Structure     structureBody `nbt:"structure"`
	Origin        []int32       `nbt:"structure_world_origin"`
}

// structureBody is the structure compound.
type structureBody struct {
	BlockIndices [][]int32 `nbt:"block_indices"`
	Entities     []any     `nbt:"entities"`
	// Palette is a structurePalset, or an empty compound for a structure saved without
	// blocks, as BDS writes one.
	Palette any `nbt:"palette"`
}

// structurePalset holds the default palette, the only one BDS writes.
type structurePalset struct {
	Default structurePalette `nbt:"default"`
}

// structurePalette is the block palette and per-cell data.
type structurePalette struct {
	BlockPalette      []any          `nbt:"block_palette"`
	BlockPositionData map[string]any `nbt:"block_position_data"`
}

// Encode is the structure as BDS stores it.
func (t *StructureTemplate) Encode() ([]byte, error) {
	pos := make(map[string]any, len(t.PositionData))
	for i, d := range t.PositionData {
		pos[strconv.Itoa(int(i))] = d
	}
	pal := make([]any, len(t.Palette))
	for i, p := range t.Palette {
		pal[i] = p
	}
	ents := make([]any, len(t.Entities))
	for i, e := range t.Entities {
		ents[i] = e
	}
	// BDS writes the second layer only when a cell holds something there.
	layers := [][]int32{t.Layers[0]}
	if slices.ContainsFunc(t.Layers[1], func(i int32) bool { return i != StructureVoid }) {
		layers = append(layers, t.Layers[1])
	}
	var palette any = structurePalset{Default: structurePalette{BlockPalette: pal, BlockPositionData: pos}}
	if t.Blockless() {
		// Saved without blocks: BDS writes one empty index list and an empty palette.
		layers, palette = [][]int32{{}}, map[string]any{}
	}
	root := structureRoot{
		FormatVersion: structureFormatVersion,
		Size:          t.Size[:],
		Structure: structureBody{
			BlockIndices: layers,
			Entities:     ents,
			Palette:      palette,
		},
		Origin: t.Origin[:],
	}
	return nbt.MarshalEncoding(root, nbt.LittleEndian)
}

// Compound is the structure as one NBT compound, as the client is sent it.
func (t *StructureTemplate) Compound() (map[string]any, error) {
	raw, err := t.Encode()
	if err != nil {
		return nil, err
	}
	var m map[string]any
	err = nbt.UnmarshalEncoding(raw, &m, nbt.LittleEndian)
	return m, err
}

// DecodeStructureTemplate reads a stored structure, or an .mcstructure file's bytes: the
// structure compound plain or, with compression 1, zlib-compressed.
func DecodeStructureTemplate(raw []byte) (*StructureTemplate, error) {
	var root map[string]any
	if err := nbt.UnmarshalEncoding(raw, &root, nbt.LittleEndian); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadStructure, err)
	}
	return StructureFromCompound(root)
}

// byteArray returns the bytes of an NBT byte array: the nbt package decodes one into
// a fixed-size [N]uint8 array when the target is an any, and into []byte otherwise.
func byteArray(v any) ([]byte, bool) {
	if b, ok := v.([]byte); ok {
		return b, true
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Array || rv.Type().Elem().Kind() != reflect.Uint8 {
		return nil, false
	}
	b := make([]byte, rv.Len())
	reflect.Copy(reflect.ValueOf(b), rv)
	return b, true
}

// StructureFromCompound reads a structure from its decoded compound.
func StructureFromCompound(root map[string]any) (*StructureTemplate, error) {
	size, ok := int3(root[nbtkey.Size])
	if !ok || size[0] < 0 || size[1] < 0 || size[2] < 0 {
		return nil, fmt.Errorf("%w: size", ErrBadStructure)
	}
	body, err := structureBodyOf(root)
	if err != nil {
		return nil, err
	}
	// No size limit here: the engine decides how big a structure may be. Memory is
	// sized from the indices actually stored, never from the size alone, so a bad size
	// cannot ask for more than the value holds.
	cells := int64(size[0]) * int64(size[1]) * int64(size[2])
	layers, _ := body[nbtkey.BlockIndices].([]any)
	var first []int32
	if len(layers) > 0 {
		first = int32s(layers[0])
	}
	if len(first) == 0 && cells > 0 {
		// Saved without blocks, as BDS writes it: no cells, so nothing is placed.
		t := &StructureTemplate{Size: size, PositionData: map[int32]map[string]any{}}
		t.Origin, _ = int3(root[nbtkey.StructureWorldOrigin])
		t.Entities = structureEntities(body)
		return t, nil
	}
	if int64(len(first)) != cells {
		return nil, fmt.Errorf("%w: %d block indices for %d cells", ErrBadStructure, len(first), cells)
	}
	t := &StructureTemplate{Size: size, PositionData: map[int32]map[string]any{}}
	t.Origin, _ = int3(root[nbtkey.StructureWorldOrigin])
	n := len(first)
	t.Layers[0] = first
	if len(layers) > 1 {
		if idx := int32s(layers[1]); len(idx) == n {
			t.Layers[1] = idx
		}
	}
	if t.Layers[1] == nil {
		t.Layers[1] = make([]int32, n)
		for i := range t.Layers[1] {
			t.Layers[1][i] = StructureVoid
		}
	}
	pal, _ := body[nbtkey.Palette].(map[string]any)
	def, _ := pal[nbtkey.DefaultPalette].(map[string]any)
	list, _ := def[nbtkey.BlockPalette].([]any)
	for _, v := range list {
		m, _ := v.(map[string]any)
		t.Palette = append(t.Palette, m)
	}
	pos, _ := def[nbtkey.BlockPositionData].(map[string]any)
	for k, v := range pos {
		i, err := strconv.ParseInt(k, 10, 32)
		d, ok := v.(map[string]any)
		if err == nil && ok && i >= 0 && i < int64(n) {
			t.PositionData[int32(i)] = d
		}
	}
	t.Entities = structureEntities(body)
	return t, nil
}

// structureBodyOf returns the structure compound: plain, or zlib-compressed little-endian
// NBT in a byte array with compression 1 (BDS since 1.26.60).
func structureBodyOf(root map[string]any) (map[string]any, error) {
	comp, _ := root[nbtkey.Compression].(int32)
	if comp == 0 {
		st, ok := root[nbtkey.Structure].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: no structure compound", ErrBadStructure)
		}
		return st, nil
	}
	b, ok := byteArray(root[nbtkey.Structure])
	if comp != 1 || !ok {
		return nil, fmt.Errorf("%w: compression %d", ErrBadStructure, comp)
	}
	zr, err := zlib.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadStructure, err)
	}
	data, err := io.ReadAll(zr)
	if cerr := zr.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, fmt.Errorf("%w: compressed structure", ErrBadStructure)
	}
	var st map[string]any
	if err := nbt.UnmarshalEncoding(data, &st, nbt.LittleEndian); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadStructure, err)
	}
	return st, nil
}

// int3 reads a list of three ints.
func int3(v any) ([3]int32, bool) {
	l := int32s(v)
	if len(l) != 3 {
		return [3]int32{}, false
	}
	return [3]int32{l[0], l[1], l[2]}, true
}

// int32s reads a list of ints, as an int list or a list of int tags.
func int32s(v any) []int32 {
	switch l := v.(type) {
	case []int32:
		return l
	case []any:
		out := make([]int32, len(l))
		for i, e := range l {
			n, ok := e.(int32)
			if !ok {
				return nil
			}
			out[i] = n
		}
		return out
	}
	// The nbt package decodes an int array inside an any as a fixed-size [N]int32.
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Array || rv.Type().Elem().Kind() != reflect.Int32 {
		return nil
	}
	out := make([]int32, rv.Len())
	reflect.Copy(reflect.ValueOf(out), rv)
	return out
}

// LoadStructure reads the structure stored under a full name; ErrNotFound if there is none.
func LoadStructure(s WorldStore, name string) (*StructureTemplate, error) {
	raw, err := s.LoadLevel(StructureTemplateKey(name))
	if err != nil {
		return nil, err
	}
	return DecodeStructureTemplate(raw)
}

// StoreStructure stores a structure under a full name.
func StoreStructure(s WorldStore, name string, t *StructureTemplate) error {
	raw, err := t.Encode()
	if err != nil {
		return err
	}
	return s.StoreLevel(StructureTemplateKey(name), raw)
}

// StructureNames lists the full names of the stored structures, in key order.
func StructureNames(s WorldStore) ([]string, error) {
	var names []string
	err := s.ForEachLevel(dbkey.StructureTemplatePrefix, func(key string, _ []byte) bool {
		names = append(names, strings.TrimPrefix(key, dbkey.StructureTemplatePrefix))
		return true
	})
	return names, err
}
