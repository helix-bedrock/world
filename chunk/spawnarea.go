package chunk

import (
	"encoding/binary"
	"fmt"
)

// SpawnAreaType is which structure a spawn area belongs to, as BDS numbers it in the
// chunk's hardcoded spawn area key (dbkey.TagHardcodedSpawners).
type SpawnAreaType uint8

// The spawn area types BDS uses. 0 and 4 exist in BDS's list but nothing makes them.
const (
	// SpawnAreaFortress is a nether fortress piece.
	SpawnAreaFortress SpawnAreaType = 1
	// SpawnAreaSwampHut is a swamp hut.
	SpawnAreaSwampHut SpawnAreaType = 2
	// SpawnAreaMonument is an ocean monument piece.
	SpawnAreaMonument SpawnAreaType = 3
	// SpawnAreaOutpost is a pillager outpost piece.
	SpawnAreaOutpost SpawnAreaType = 5
)

// SpawnArea is one structure spawn area of a chunk: a box, in block coordinates with both
// corners inside, already clipped to the chunk, where the server keeps spawning the
// structure's mobs.
type SpawnArea struct {
	// MinX, MinY, MinZ is the box's lowest corner, inclusive.
	MinX, MinY, MinZ int32
	// MaxX, MaxY, MaxZ is the box's highest corner, inclusive.
	MaxX, MaxY, MaxZ int32
	// Type is the structure the area belongs to.
	Type SpawnAreaType
}

// spawnAreaSize is one area's encoded size: six int32 and the type byte.
const spawnAreaSize = 6*4 + 1

// DecodeSpawnAreas reads the value of a chunk's hardcoded spawn area key: a little-endian
// int32 count, then per area minX, minY, minZ, maxX, maxY, maxZ as little-endian int32 and
// the type byte. It appends to dst and fails on a short or negative count, never trusting
// the count for an allocation.
func DecodeSpawnAreas(dst []SpawnArea, b []byte) ([]SpawnArea, error) {
	if len(b) < 4 {
		return dst, fmt.Errorf("chunk: spawn areas: %d bytes, want at least 4", len(b))
	}
	n := int32(binary.LittleEndian.Uint32(b)) //nolint:gosec // the count is signed in BDS
	b = b[4:]
	if n < 0 || int64(n)*spawnAreaSize > int64(len(b)) {
		return dst, fmt.Errorf("chunk: spawn areas: count %d does not fit %d bytes", n, len(b))
	}
	for range n {
		v := func(i int) int32 { return int32(binary.LittleEndian.Uint32(b[i*4:])) } //nolint:gosec // signed
		dst = append(dst, SpawnArea{
			MinX: v(0), MinY: v(1), MinZ: v(2), MaxX: v(3), MaxY: v(4), MaxZ: v(5),
			Type: SpawnAreaType(b[24]),
		})
		b = b[spawnAreaSize:]
	}
	return dst, nil
}

// EncodeSpawnAreas appends the key's value for areas to dst, in DecodeSpawnAreas's format.
// BDS writes no key for a chunk without areas, so callers should skip an empty list.
func EncodeSpawnAreas(dst []byte, areas []SpawnArea) []byte {
	dst = binary.LittleEndian.AppendUint32(dst, uint32(len(areas))) //nolint:gosec // a chunk holds few areas
	for _, a := range areas {
		for _, v := range [6]int32{a.MinX, a.MinY, a.MinZ, a.MaxX, a.MaxY, a.MaxZ} {
			dst = binary.LittleEndian.AppendUint32(dst, uint32(v)) //nolint:gosec // signed coordinates
		}
		dst = append(dst, byte(a.Type))
	}
	return dst
}
