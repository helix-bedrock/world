package nbtkey

// Keys of a chunk's entry in the chunk metadata dictionary, which says how and
// by which version a chunk was generated and last saved.
const (
	// BiomeBaseGameVersion is the game version whose biomes the chunk was
	// generated with (TAG_String).
	BiomeBaseGameVersion = "BiomeBaseGameVersion"
	// DimensionName is the name of the chunk's dimension: "Overworld",
	// "Nether" or "TheEnd" (TAG_String).
	DimensionName = "DimensionName"
	// GenerationSeed is the world seed the chunk was generated with
	// (TAG_Long).
	GenerationSeed = "GenerationSeed"
	// GeneratorType is the world generator that made the chunk, as level.dat's
	// Generator (TAG_Int).
	GeneratorType = "GeneratorType"
	// NeighborAwareBlockUpgradeVersion is how far the chunk's blocks that
	// depend on their neighbours have been upgraded (TAG_Int).
	NeighborAwareBlockUpgradeVersion = "NeighborAwareBlockUpgradeVersion"
	// OriginalBaseGameVersion is the game version that generated the chunk
	// (TAG_String).
	OriginalBaseGameVersion = "OriginalBaseGameVersion"
	// OriginalDimensionHeightRange is the dimension's height when the chunk
	// was generated (TAG_Compound of HeightMax and HeightMin).
	OriginalDimensionHeightRange = "OriginalDimensionHeightRange"
	// SkullFlatteningPerformed says whether the chunk's mob heads are blocks
	// of their own (TAG_Short, 0 or 1).
	SkullFlatteningPerformed = "SkullFlatteningPerformed"
	// Overworld118HeightExtended says whether an Overworld chunk has the world
	// height of 1.18 (TAG_Short, 0 or 1).
	Overworld118HeightExtended = "Overworld1_18HeightExtended"
	// UnderwaterLavaLakeFixed says whether lava lakes under water have been
	// repaired in an Overworld chunk (TAG_Short, 0 or 1).
	UnderwaterLavaLakeFixed = "UnderwaterLavaLakeFixed"
	// WorldGenBelowZeroFixed says whether the terrain below Y 0 has been
	// repaired in an Overworld chunk (TAG_Short, 0 or 1).
	WorldGenBelowZeroFixed = "WorldGenBelowZeroFixed"
	// LastSavedBaseGameVersion is the game version that last saved the chunk
	// (TAG_String).
	LastSavedBaseGameVersion = "LastSavedBaseGameVersion"
	// LastSavedDimensionHeightRange is the dimension's height when the chunk
	// was last saved (TAG_Compound of HeightMax and HeightMin).
	LastSavedDimensionHeightRange = "LastSavedDimensionHeightRange"
	// HeightMax is the first Y above a height range (TAG_Short).
	HeightMax = "max"
	// HeightMin is the lowest Y of a height range (TAG_Short).
	HeightMin = "min"
)
