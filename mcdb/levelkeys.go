package mcdb

import (
	"github.com/helix-bedrock/world/dbkey"
)

// Level keys and their prefixes are in package dbkey; these build the
// prefixes that hold a dimension's name.

// LevelPrefixChunkLoadedRequest returns the prefix of a dimension's chunk
// load requests (from /tickingarea preload and scripts).
func LevelPrefixChunkLoadedRequest(dim Dimension) string {
	return dbkey.ChunkLoadedRequestPrefix + dimensionName(dim) + "_"
}

// LevelPrefixDelayedAction returns the prefix of a dimension's delayed
// action requests.
func LevelPrefixDelayedAction(dim Dimension) string {
	return dbkey.DelayedActionPrefix + dimensionName(dim) + "_"
}

// LevelPrefixStructurePlacement returns the prefix of a dimension's
// structure placement records.
func LevelPrefixStructurePlacement(dim Dimension) string {
	return dbkey.StructurePlacementPrefix + dimensionName(dim) + "_"
}

// LevelPrefixVillageIn returns the prefix of a dimension's village keys.
func LevelPrefixVillageIn(dim Dimension) string {
	return dbkey.VillagePrefix + dimensionName(dim) + "_"
}
