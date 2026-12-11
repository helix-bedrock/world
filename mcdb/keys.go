// Ported from Dragonfly (MIT):
// https://github.com/df-mc/dragonfly/blob/1793369709ceed934675d69e86ff6c828e4216c8/server/world/mcdb/keys.go
//
// Changed for Helix: the full set of chunk tags BDS 1.26.60 reads or writes,
// and actor keys in the byte order BDS uses.

package mcdb

import (
	"encoding/binary"

	"github.com/helix-bedrock/world/dbkey"
)

// extraChunkTags are read into chunk.Column.Extra.
var extraChunkTags = [...]byte{dbkey.TagBiomeStates, dbkey.TagBorderBlocks, dbkey.TagHardcodedSpawners, dbkey.Tag3C, dbkey.Tag3D, dbkey.TagStructureStarts, dbkey.TagListeners, dbkey.TagNamedTicks}

// deletedWhenAbsent are the Extra tags BDS deletes on save when the chunk
// has none; it never deletes the others.
var deletedWhenAbsent = [...]byte{dbkey.TagBiomeStates, dbkey.TagBorderBlocks, dbkey.TagStructureStarts, dbkey.TagListeners, dbkey.TagNamedTicks}

// legacyChunkTags are deleted every time BDS saves a chunk.
var legacyChunkTags = [...]byte{dbkey.TagData2D, dbkey.TagData2DLegacy, dbkey.TagLegacyTerrain, dbkey.TagEntitiesOld, dbkey.TagBlockExtraData, dbkey.TagConversionData, dbkey.TagChecksums}

// actorKeySize is the length of an actor's id as stored in digp records
// and actorprefix keys.
const actorKeySize = 8

// appendActorKey appends id the way BDS stores it in keys: the high half
// negated, then the low half, both big-endian. A unique id 0xfffffffa00000005
// becomes 00000006 00000005.
func appendActorKey(b []byte, id int64) []byte {
	b = binary.BigEndian.AppendUint32(b, uint32(-int32(id>>32))) //nolint:gosec // raw int32 bits
	return binary.BigEndian.AppendUint32(b, uint32(id))          //nolint:gosec // low half
}

// actorIDFromKey reverses appendActorKey. b must hold actorKeySize bytes.
func actorIDFromKey(b []byte) int64 {
	hi := -int32(binary.BigEndian.Uint32(b)) //nolint:gosec // raw int32 bits
	return int64(hi)<<32 | int64(binary.BigEndian.Uint32(b[4:]))
}

// entityIndex returns the actorprefix key of an actor.
func entityIndex(id int64) []byte {
	return appendActorKey([]byte(dbkey.ActorPrefix), id)
}
