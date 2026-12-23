// Ported from Dragonfly (MIT):
// https://github.com/df-mc/dragonfly/blob/1793369709ceed934675d69e86ff6c828e4216c8/server/world/chunk/encoding.go

package chunk

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/helix-bedrock/protocol"
	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/world/blockupgrader"
	"github.com/helix-bedrock/world/nbtkey"
)

type (
	// Encoding is an encoding type used for Chunk encoding. Implementations of this interface are DiskEncoding and
	// NetworkEncoding, which can be used to encode a Chunk to an intermediate disk or network representation respectively.
	Encoding interface {
		encodePalette(buf *bytes.Buffer, p *Palette, e paletteEncoding)
		decodePalette(buf *bytes.Buffer, blockSize paletteSize, e paletteEncoding) (*Palette, error)
		network() byte
	}
	// paletteEncoding is an encoding type used for Chunk encoding. It is used to encode different types of palettes
	// (for example, blocks or biomes) differently.
	paletteEncoding interface {
		encode(buf *bytes.Buffer, v uint32)
		decode(buf *bytes.Buffer) (uint32, error)
	}
)

var (
	// DiskEncoding is the Encoding for writing a Chunk to disk. It writes block palettes using NBT and does not use
	// varints.
	DiskEncoding diskEncoding
	// NetworkEncoding is the Encoding used for sending a Chunk over network. It does not use NBT and writes varints.
	NetworkEncoding networkEncoding
	// BiomePaletteEncoding is the paletteEncoding used for encoding a palette of biomes.
	BiomePaletteEncoding biomePaletteEncoding
)

// biomePaletteEncoding implements the encoding of biome palettes to disk.
type biomePaletteEncoding struct{}

func (biomePaletteEncoding) encode(buf *bytes.Buffer, v uint32) {
	_ = binary.Write(buf, binary.LittleEndian, v)
}
func (biomePaletteEncoding) decode(buf *bytes.Buffer) (uint32, error) {
	var v uint32
	return v, binary.Read(buf, binary.LittleEndian, &v)
}

// BlockPaletteEncoding implements the encoding of block palettes to disk. It requires a BlockRegistry for converting
// between runtime IDs and block states.
type BlockPaletteEncoding struct {
	Blocks BlockRegistry
	// Upgrader upgrades block states saved by older versions. If nil, states
	// must already be current, and pre-1.13 entries cannot be decoded.
	Upgrader *Upgrader
	// legacy, if non-nil, is set when an entry older than CurrentBlockVersion is decoded.
	legacy *bool
}

func (bpe BlockPaletteEncoding) encode(buf *bytes.Buffer, v uint32) {
	_ = nbt.NewEncoderWithEncoding(buf, nbt.LittleEndian).Encode(bpe.EncodeBlockState(v))
}
func (bpe BlockPaletteEncoding) decode(buf *bytes.Buffer) (uint32, error) {
	var m map[string]any
	if err := nbt.NewDecoderWithEncoding(buf, nbt.LittleEndian).Decode(&m); err != nil {
		return 0, fmt.Errorf("error decoding block palette entry: %w", err)
	}
	return bpe.DecodeBlockState(m)
}

// EncodeBlockState returns the saved form of runtime ID v, stamped with
// CurrentBlockVersion.
func (bpe BlockPaletteEncoding) EncodeBlockState(v uint32) blockEntry {
	// Get the block state registered with the runtime IDs we have in the palette of the block storage
	// as we need the name and data value to store.
	name, props, _ := bpe.Blocks.RuntimeIDToState(v)
	return blockEntry{Name: name, State: props, Version: CurrentBlockVersion}
}

// DecodeBlockState returns the runtime ID of a saved block state, upgrading
// it first if it was saved by an older version.
func (bpe BlockPaletteEncoding) DecodeBlockState(m map[string]any) (uint32, error) {
	// Decode the name and version of the block entry.
	name, _ := m[nbtkey.BlockName].(string)
	version, _ := m[nbtkey.Version].(int32)

	// Now check for a state field.
	stateI, ok := m[nbtkey.States]
	if version < firstStateVersion {
		// This entry is a pre-1.13 block state, so decode the meta value instead.
		meta, _ := m[nbtkey.LegacyMeta].(int16)

		// Upgrade the pre-1.13 state into a post-1.13 state.
		if bpe.Upgrader == nil {
			return 0, fmt.Errorf("pre-1.13 block entry %v, %v needs an Upgrader", name, meta)
		}
		state, ok := bpe.Upgrader.upgradeLegacyEntry(name, meta)
		if !ok {
			return 0, fmt.Errorf("cannot find mapping for legacy block entry: %v, %v", name, meta)
		}

		// Update the name, state, and version.
		name = state.Name
		stateI = state.State
		version = state.Version
	} else if !ok {
		// The state is a post-1.13 block state, but the states field is missing, likely due to a broken world
		// conversion.
		stateI = make(map[string]any)
	}
	state, ok := stateI.(map[string]any)
	if !ok {
		return 0, fmt.Errorf("invalid state in block entry")
	}

	// Upgrade the block state if necessary.
	upgraded := blockupgrader.BlockState{Name: name, Properties: state, Version: version}
	if bpe.Upgrader != nil {
		upgraded = bpe.Upgrader.blocks.Upgrade(upgraded)
	}

	if bpe.legacy != nil && version < CurrentBlockVersion {
		// Any state added since this entry was written was defaulted by the upgrade above, which is wrong
		// for states derived from surrounding blocks.
		*bpe.legacy = true
	}

	v, ok := bpe.Blocks.StateToRuntimeID(upgraded.Name, upgraded.Properties)
	if !ok {
		return 0, fmt.Errorf("cannot get runtime ID of block state %v{%+v} %v", upgraded.Name, upgraded.Properties, upgraded.Version)
	}
	return v, nil
}

// diskEncoding implements the Chunk encoding for writing to disk.
type diskEncoding struct{}

func (diskEncoding) network() byte { return 0 }
func (diskEncoding) encodePalette(buf *bytes.Buffer, p *Palette, e paletteEncoding) {
	if p.size != 0 {
		_ = binary.Write(buf, binary.LittleEndian, uint32(p.Len()))
	}
	for _, v := range p.values {
		e.encode(buf, v)
	}
}
func (diskEncoding) decodePalette(buf *bytes.Buffer, blockSize paletteSize, e paletteEncoding) (*Palette, error) {
	paletteCount := uint32(1)
	if blockSize != 0 {
		if err := binary.Read(buf, binary.LittleEndian, &paletteCount); err != nil {
			return nil, fmt.Errorf("error reading palette entry count: %w", err)
		}
		if paletteCount > maxPaletteEntries {
			return nil, fmt.Errorf("invalid palette entry count %v", paletteCount)
		}
	}

	var err error
	palette := newPalette(blockSize, make([]uint32, paletteCount))
	for i := uint32(0); i < paletteCount; i++ {
		palette.values[i], err = e.decode(buf)
		if err != nil {
			return nil, err
		}
	}
	if paletteCount == 0 {
		return palette, fmt.Errorf("invalid palette entry count: found 0, but palette with %v bits per block must have at least 1 value", blockSize)
	}
	return palette, nil
}

// maxPaletteEntries is the most entries a palette can need: one per block in
// a 16x16x16 storage. Larger counts in input are corrupt and would otherwise
// allocate up to gigabytes.
const maxPaletteEntries = 4096

// networkEncoding implements the Chunk encoding for sending over network.
type networkEncoding struct{}

func (networkEncoding) network() byte { return 1 }
func (networkEncoding) encodePalette(buf *bytes.Buffer, p *Palette, _ paletteEncoding) {
	if p.size != 0 {
		_ = protocol.WriteVarint32(buf, int32(p.Len()))
	}
	for _, val := range p.values {
		_ = protocol.WriteVarint32(buf, int32(val))
	}
}
func (networkEncoding) decodePalette(buf *bytes.Buffer, blockSize paletteSize, _ paletteEncoding) (*Palette, error) {
	var paletteCount int32 = 1
	if blockSize != 0 {
		if err := protocol.Varint32(buf, &paletteCount); err != nil {
			return nil, fmt.Errorf("error reading palette entry count: %w", err)
		}
		if paletteCount <= 0 || paletteCount > maxPaletteEntries {
			return nil, fmt.Errorf("invalid palette entry count %v", paletteCount)
		}
	}

	blocks, temp := make([]uint32, paletteCount), int32(0)
	for i := int32(0); i < paletteCount; i++ {
		if err := protocol.Varint32(buf, &temp); err != nil {
			return nil, fmt.Errorf("error decoding palette entry: %w", err)
		}
		blocks[i] = uint32(temp)
	}
	return &Palette{values: blocks, size: blockSize}, nil
}

// NetworkHashEncoding is NetworkEncoding for clients told to use block
// network hashes (StartGame's UseBlockNetworkIDHashes), as BDS 1.26.60
// does: block palettes hold each state's hash instead of its runtime ID.
// Biome palettes are written as by NetworkEncoding.
var NetworkHashEncoding networkHashEncoding

// networkHashEncoding implements NetworkHashEncoding.
type networkHashEncoding struct{}

func (networkHashEncoding) network() byte { return 1 }
func (networkHashEncoding) encodePalette(buf *bytes.Buffer, p *Palette, e paletteEncoding) {
	bpe, ok := e.(BlockPaletteEncoding)
	if !ok {
		NetworkEncoding.encodePalette(buf, p, e)
		return
	}
	if p.size != 0 {
		_ = protocol.WriteVarint32(buf, int32(p.Len()))
	}
	for _, val := range p.values {
		h, _ := bpe.Blocks.RuntimeIDToHash(val)
		_ = protocol.WriteVarint32(buf, int32(h)) //nolint:gosec // hashes are sent as their raw bits
	}
}
func (networkHashEncoding) decodePalette(buf *bytes.Buffer, blockSize paletteSize, e paletteEncoding) (*Palette, error) {
	p, err := NetworkEncoding.decodePalette(buf, blockSize, e)
	if err != nil {
		return nil, err
	}
	bpe, ok := e.(BlockPaletteEncoding)
	if !ok {
		return p, nil
	}
	for i, h := range p.values {
		rid, ok := bpe.Blocks.HashToRuntimeID(h)
		if !ok {
			return nil, fmt.Errorf("unknown block network hash %#x", h)
		}
		p.values[i] = rid
	}
	return p, nil
}
