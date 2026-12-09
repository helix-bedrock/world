package mcdb

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Points of interest (POIs): beds, job site blocks, bells, beehives and the
// like, stored by block position in regions of 512x512 blocks (32x32 chunks)
// per dimension. Worlds saved by BDS 1.26.70 have three kinds of keys for
// them, all raw binary (not NBT), all matching BDS:
//
//   - LevelKeyPOITypes ("poi_types"): the POI type names and the IDs the
//     region records use for them in this world. Written to every world.
//   - LevelKeyPOIRegions(dim) ("poi.<dim>.regions"): the index of a
//     dimension's regions: each region's key and its X and Z.
//   - LevelKeyPOIRegion(dim, x, z) ("poi.<dim>.regions.<x>.<z>"): one
//     region's POIs.
//
// The dimension is its ID in decimal; region X and Z are the block
// coordinate divided by 512, rounded down, in decimal. Counts and string
// lengths are unsigned varints, numbers little endian. The world provider
// keeps these keys as it keeps every level key; the decoders below are for
// tools and for a later POI system.
const (
	// LevelKeyPOITypes holds the world's POI type table (DecodePOITypes).
	LevelKeyPOITypes = "poi_types"
	// LevelPrefixPOI starts every POI region index and region key.
	LevelPrefixPOI = "poi."
)

// POIRegionShift turns a block X or Z into a POI region X or Z (>> 9).
const POIRegionShift = 9

// LevelKeyPOIRegions returns the key of a dimension's POI region index
// (DecodePOIRegionIndex).
func LevelKeyPOIRegions(dim Dimension) string {
	return LevelPrefixPOI + strconv.Itoa(int(dim)) + ".regions"
}

// LevelKeyPOIRegion returns the key of a POI region (DecodePOIRegion).
func LevelKeyPOIRegion(dim Dimension, x, z int32) string {
	return LevelKeyPOIRegions(dim) + "." + strconv.Itoa(int(x)) + "." + strconv.Itoa(int(z))
}

// ParsePOIRegionKey reads a key made by LevelKeyPOIRegion. It returns false
// for any other key, a region index key included.
func ParsePOIRegionKey(key string) (dim Dimension, x, z int32, ok bool) {
	rest, found := strings.CutPrefix(key, LevelPrefixPOI)
	if !found {
		return 0, 0, 0, false
	}
	d, rest, found := strings.Cut(rest, ".regions.")
	if !found {
		return 0, 0, 0, false
	}
	xs, zs, found := strings.Cut(rest, ".")
	if !found {
		return 0, 0, 0, false
	}
	dv, err1 := strconv.ParseInt(d, 10, 32)
	xv, err2 := strconv.ParseInt(xs, 10, 32)
	zv, err3 := strconv.ParseInt(zs, 10, 32)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, false
	}
	// Only the form LevelKeyPOIRegion writes: "+1" or "01" would not give
	// the same key back.
	if LevelKeyPOIRegion(Dimension(dv), int32(xv), int32(zv)) != key {
		return 0, 0, 0, false
	}
	return Dimension(dv), int32(xv), int32(zv), true
}

var errPOI = errors.New("bad POI data")

// POIType is one entry of the POI type table: the ID region records use and
// the type's name ("minecraft:home", "minecraft:librarian", ...).
type POIType struct {
	ID   uint16
	Name string
}

// DecodePOITypes reads a LevelKeyPOITypes value: a count, then per type its
// ID (uint16) and name (length-prefixed).
func DecodePOITypes(b []byte) ([]POIType, error) {
	n, b, err := poiCount(b, 3)
	if err != nil {
		return nil, fmt.Errorf("poi types: %w", err)
	}
	out := make([]POIType, 0, n)
	for range n {
		if len(b) < 2 {
			return nil, fmt.Errorf("poi types: %w: short entry", errPOI)
		}
		id := binary.LittleEndian.Uint16(b)
		var name string
		if name, b, err = poiString(b[2:]); err != nil {
			return nil, fmt.Errorf("poi types: %w", err)
		}
		out = append(out, POIType{ID: id, Name: name})
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("poi types: %w: %d trailing bytes", errPOI, len(b))
	}
	return out, nil
}

// AppendPOITypes appends the encoding DecodePOITypes reads.
func AppendPOITypes(dst []byte, types []POIType) []byte {
	dst = binary.AppendUvarint(dst, uint64(len(types)))
	for _, t := range types {
		dst = binary.LittleEndian.AppendUint16(dst, t.ID)
		dst = binary.AppendUvarint(dst, uint64(len(t.Name)))
		dst = append(dst, t.Name...)
	}
	return dst
}

// POIRegionRef is one entry of a dimension's region index: the region's key
// and its X and Z.
type POIRegionRef struct {
	Key  string
	X, Z int32
}

// DecodePOIRegionIndex reads a LevelKeyPOIRegions value: a count, then per
// region its key (length-prefixed), X and Z (int32).
func DecodePOIRegionIndex(b []byte) ([]POIRegionRef, error) {
	n, b, err := poiCount(b, 9)
	if err != nil {
		return nil, fmt.Errorf("poi region index: %w", err)
	}
	out := make([]POIRegionRef, 0, n)
	for range n {
		var key string
		if key, b, err = poiString(b); err != nil {
			return nil, fmt.Errorf("poi region index: %w", err)
		}
		if len(b) < 8 {
			return nil, fmt.Errorf("poi region index: %w: short entry", errPOI)
		}
		out = append(out, POIRegionRef{
			Key: key,
			X:   int32(binary.LittleEndian.Uint32(b)),     //nolint:gosec // raw int32 bits
			Z:   int32(binary.LittleEndian.Uint32(b[4:])), //nolint:gosec // raw int32 bits
		})
		b = b[8:]
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("poi region index: %w: %d trailing bytes", errPOI, len(b))
	}
	return out, nil
}

// AppendPOIRegionIndex appends the encoding DecodePOIRegionIndex reads.
func AppendPOIRegionIndex(dst []byte, refs []POIRegionRef) []byte {
	dst = binary.AppendUvarint(dst, uint64(len(refs)))
	for _, r := range refs {
		dst = binary.AppendUvarint(dst, uint64(len(r.Key)))
		dst = append(dst, r.Key...)
		dst = binary.LittleEndian.AppendUint32(dst, uint32(r.X)) //nolint:gosec // raw int32 bits
		dst = binary.LittleEndian.AppendUint32(dst, uint32(r.Z)) //nolint:gosec // raw int32 bits
	}
	return dst
}

// POI is one point of interest in a region.
type POI struct {
	// Packed is the position in the region: bits 0-8 X, 9-17 Y above the
	// dimension's lowest Y, 18-26 Z. The top bits are kept as stored.
	Packed uint32
	// Type is an ID from the world's POI type table.
	Type uint16
	// Count is set from the POI type when the POI is added; 1 in every POI
	// seen. Kept as stored.
	Count uint8
}

// Local returns the POI's position in its region: X and Z in 0-511, Y above
// the dimension's lowest Y.
func (p POI) Local() (x, y, z int) {
	return int(p.Packed & 0x1ff), int(p.Packed >> 9 & 0x1ff), int(p.Packed >> 18 & 0x1ff)
}

// BlockPos returns the POI's block position, given its region's X and Z and
// the dimension's lowest Y.
func (p POI) BlockPos(regionX, regionZ int32, minY int) (x, y, z int) {
	lx, ly, lz := p.Local()
	return int(regionX)<<POIRegionShift + lx, minY + ly, int(regionZ)<<POIRegionShift + lz
}

// NewPOI packs a POI at a block position, given the dimension's lowest Y.
func NewPOI(x, y, z, minY int, typ uint16, count uint8) POI {
	packed := uint32(x&0x1ff) | uint32((y-minY)&0x1ff)<<9 | uint32(z&0x1ff)<<18 //nolint:gosec // masked to 9 bits
	return POI{Packed: packed, Type: typ, Count: count}
}

// poiSize is the encoded size of a POI.
const poiSize = 7

// DecodePOIRegion reads a LevelKeyPOIRegion value: a count, then per POI
// its packed position (uint32), type (uint16) and count (byte).
func DecodePOIRegion(b []byte) ([]POI, error) {
	n, b, err := poiCount(b, poiSize)
	if err != nil {
		return nil, fmt.Errorf("poi region: %w", err)
	}
	if len(b) != n*poiSize {
		return nil, fmt.Errorf("poi region: %w: %d bytes for %d POIs", errPOI, len(b), n)
	}
	out := make([]POI, n)
	for i := range out {
		e := b[i*poiSize:]
		out[i] = POI{Packed: binary.LittleEndian.Uint32(e), Type: binary.LittleEndian.Uint16(e[4:]), Count: e[6]}
	}
	return out, nil
}

// AppendPOIRegion appends the encoding DecodePOIRegion reads.
func AppendPOIRegion(dst []byte, pois []POI) []byte {
	dst = binary.AppendUvarint(dst, uint64(len(pois)))
	for _, p := range pois {
		dst = binary.LittleEndian.AppendUint32(dst, p.Packed)
		dst = binary.LittleEndian.AppendUint16(dst, p.Type)
		dst = append(dst, p.Count)
	}
	return dst
}

// poiCount reads a count and checks that the rest can hold that many
// entries of at least minSize bytes.
func poiCount(b []byte, minSize int) (int, []byte, error) {
	n, l := binary.Uvarint(b)
	if l <= 0 {
		return 0, nil, fmt.Errorf("%w: bad count", errPOI)
	}
	b = b[l:]
	if n > uint64(len(b)/minSize) {
		return 0, nil, fmt.Errorf("%w: count %d for %d bytes", errPOI, n, len(b))
	}
	return int(n), b, nil //nolint:gosec // bounded by len(b) above
}

// poiString reads a length-prefixed string.
func poiString(b []byte) (string, []byte, error) {
	n, l := binary.Uvarint(b)
	if l <= 0 {
		return "", nil, fmt.Errorf("%w: bad string length", errPOI)
	}
	b = b[l:]
	if n > uint64(len(b)) {
		return "", nil, fmt.Errorf("%w: string of %d bytes, %d left", errPOI, n, len(b))
	}
	return string(b[:n]), b[n:], nil
}
