// Package dbkey names the keys of a Bedrock world's LevelDB database as BDS
// 1.26.70 reads and writes them: the chunk key tags, the per-object key
// prefixes and the world-wide level keys, plus the files that mark a folder
// as a BDS world.
//
// Values are little-endian NBT unless a key's doc says otherwise; their
// contents belong to the systems that own them. The package imports nothing,
// so any Helix library, the engine and its plugin API can use the same names.
package dbkey

// Files of a BDS world folder.
const (
	// DBFolder is the folder of a BDS world that holds its LevelDB database.
	DBFolder = "db"
	// CurrentFile is the LevelDB file, inside DBFolder, that names the
	// current manifest. A folder whose DBFolder has it is a BDS world.
	CurrentFile = "CURRENT"
	// LevelDatFile holds the world's settings: its name, seed, spawn, time,
	// game rules and so on (little-endian NBT after an 8-byte header).
	LevelDatFile = "level.dat"
	// LevelNameFile holds the world's name as plain text, for tools that list
	// worlds without reading LevelDatFile.
	LevelNameFile = "levelname.txt"
)

// Chunk key tags. A chunk key is the chunk's X and Z (LE int32), its
// dimension (LE int32, left out for the Overworld), then one of these tags.
const (
	// TagSubChunk is a sub chunk's blocks; the key ends with the sub chunk's
	// Y index (one signed byte) after the tag.
	TagSubChunk = '/' // 2f
	// TagVersion holds a single byte with the chunk's format version.
	TagVersion = ',' // 2c
	// TagVersionOld was replaced by TagVersion. BDS reads it only when
	// TagVersion is missing and never writes it.
	TagVersionOld = 'v' // 76
	// TagData3D holds a 16x16 int16 height map followed by 3D biomes.
	TagData3D = '+' // 2b
	// TagData2D is a height map with 2D biomes, from before the world height
	// change. BDS deletes it whenever it writes TagData3D.
	TagData2D = '-' // 2d
	// TagData2DLegacy is an older 2D format. BDS deletes it on every save.
	TagData2DLegacy = '.' // 2e
	// TagLegacyTerrain is the pre-sub-chunk terrain. BDS deletes it on every
	// save.
	TagLegacyTerrain = '0' // 30
	// TagBlockEntities holds block entity compounds appended to each other
	// (not a list). Each compound holds its own position.
	TagBlockEntities = '1' // 31
	// TagEntitiesOld holds entity compounds appended to each other. BDS only
	// migrates them for chunk versions below 40 and deletes the key on every
	// save.
	TagEntitiesOld = '2' // 32
	// TagPendingTicks holds the chunk's pending block ticks as one compound
	// with currentTick and tickList.
	TagPendingTicks = '3' // 33
	// TagBlockExtraData is legacy. BDS deletes it on every save.
	TagBlockExtraData = '4' // 34
	// TagBiomeStates holds per-biome state values (snow accumulation).
	TagBiomeStates = '5' // 35
	// TagFinalisation holds an LE int32 generation state. A chunk without it
	// loads as finished.
	TagFinalisation = '6' // 36
	// TagConversionData is legacy. BDS deletes it on every save.
	TagConversionData = '7' // 37
	// TagBorderBlocks holds a count and the column indices of border blocks.
	TagBorderBlocks = '8' // 38
	// TagHardcodedSpawners holds bounding boxes of structure spawn areas.
	// BDS reads it but no longer writes it.
	TagHardcodedSpawners = '9' // 39
	// TagRandomTicks holds pending random ticks as one compound with
	// currentTick and tickList.
	TagRandomTicks = ':' // 3a
	// TagChecksums is legacy. BDS deletes it on every save.
	TagChecksums = ';' // 3b
	// Tag3C is an int32 BDS reads but never writes; meaning unknown.
	Tag3C = '<' // 3c
	// Tag3D is a bool BDS reads but never writes; meaning unknown.
	Tag3D = '=' // 3d
	// TagMetaDataHash holds an LE uint64: the hash of the chunk's entry in
	// the ChunkMetaData level key.
	TagMetaDataHash = '?' // 3f
	// TagBlendingData is written with TagMetaDataHash: two bytes (0, 11) for
	// a chunk with no blending, more for chunks that blend with old terrain.
	TagBlendingData = '@' // 40
	// TagActorDigestVersion is one byte, 0, written with every
	// ActorDigestPrefix record.
	TagActorDigestVersion = 'A' // 41
	// TagStructureStarts holds the structure starts in the chunk.
	TagStructureStarts = 'w' // 77
	// TagListeners holds game event listeners as NBT.
	TagListeners = 'y' // 79
	// TagNamedTicks holds named tick events as NBT.
	TagNamedTicks = 'z' // 7a
	// TagLegacyStates marks a chunk saved while its block states derived
	// from surrounding blocks were still the defaults of an upgrade, so that
	// they are recalculated when it is next loaded. Helix-only: BDS ignores
	// tags it does not know.
	TagLegacyStates = '|' // 7c
)

// Per-object key prefixes: one key per actor or player under each.
const (
	// ActorDigestPrefix + chunk position and dimension (as in a chunk key,
	// without a tag): the 8-byte keys of the actors stored in that chunk.
	ActorDigestPrefix = "digp"
	// ActorPrefix + 8-byte actor key: one actor's compound.
	ActorPrefix = "actorprefix"
	// PlayerPrefix + client UUID: the player's lookup record, which names
	// their PlayerServerPrefix key.
	PlayerPrefix = "player_"
	// PlayerServerPrefix + UUID: the player's saved data.
	PlayerServerPrefix = "player_server_"
	// EditorPlayerPrefix is PlayerPrefix for Editor mode.
	EditorPlayerPrefix = "player_editor_"
	// EditorPlayerServerPrefix is PlayerServerPrefix for Editor mode.
	EditorPlayerServerPrefix = "player_server_editor_"
)

// Level keys: every world-wide key BDS reads, writes or scans when a world
// opens or is played, found by watching every storage call of a running BDS.
const (
	// Overworld holds the Overworld's data ({data: {LimboEntities}}).
	Overworld = "Overworld"
	// Nether holds the Nether's data ({data: {LimboEntities}}).
	Nether = "Nether"
	// TheEnd holds the End's data ({data: {LimboEntities, DragonFight}}).
	TheEnd = "TheEnd"
	// AutonomousEntities holds {AutonomousEntityList}.
	AutonomousEntities = "AutonomousEntities"
	// WorldClocks holds {clocks: [{IsPaused, Name, Time}]}.
	WorldClocks = "WorldClocks"
	// BiomeData holds {list: [{id, snowAccumulation}]}.
	BiomeData = "BiomeData"
	// BiomeIDsTable maps custom biome names to IDs.
	BiomeIDsTable = "BiomeIdsTable"
	// DimensionNameIDTable maps custom dimension names to IDs.
	DimensionNameIDTable = "DimensionNameIdTable"
	// MobEvents holds which mob events are enabled.
	MobEvents = "mobevents"
	// Scoreboard holds objectives, entries and display slots.
	Scoreboard = "scoreboard"
	// WanderingTraderScheduler holds the wandering trader schedule.
	WanderingTraderScheduler = "schedulerWT"
	// Portals holds the portal records.
	Portals = "portals"
	// DynamicProperties holds Script API dynamic properties.
	DynamicProperties = "DynamicProperties"
	// ChunkMetaData is the chunk metadata dictionary (raw, not NBT: uint32
	// count, then hash and NBT per entry).
	ChunkMetaData = "LevelChunkMetaDataDictionary"
	// ForcedCorruption marks a world BDS was told to treat as corrupt.
	ForcedCorruption = "DedicatedServerForcedCorruption"
	// PositionTrackLastID holds the last lodestone tracking ID.
	PositionTrackLastID = "PositionTrackDB-LastId"
	// SpawnWasFixed marks a world whose spawn was moved by a fix.
	SpawnWasFixed = "LevelSpawnWasFixed"
	// LocalPlayer is the local player of a single-player world.
	LocalPlayer = "~local_player"
	// POITypes holds the world's point of interest type table (raw, not
	// NBT): the POI type names and the IDs region records use for them.
	POITypes = "poi_types"
)

// Level key prefix families: BDS scans these with a prefix search when a
// world opens, or writes one key per object under them.
const (
	// TickingAreaPrefix + UUID: one ticking area each.
	TickingAreaPrefix = "tickingarea_"
	// VillagePrefix + dimension name + "_" + UUID + "_" + INFO, DWELLERS,
	// PLAYERS, POI or RAID.
	VillagePrefix = "VILLAGE_"
	// OwnedEntitiesLimboPrefix + 8-byte ID: entities waiting for their
	// owner's chunk.
	OwnedEntitiesLimboPrefix = "OwnedEntitiesLimbo"
	// GameTestInstancePrefix: game test instances.
	GameTestInstancePrefix = "gametestinstance_"
	// MapPrefix + map ID: one map item's data each.
	MapPrefix = "map_"
	// StructureTemplatePrefix + namespace:name: saved structures.
	StructureTemplatePrefix = "structuretemplate_"
	// PositionTrackPrefix + ID as "0x" and eight lowercase hex digits: one
	// lodestone tracking record each (BDS 1.26.70: "PosTrackDB-0x00000001").
	// Only the last-ID key is spelled "PositionTrackDB-".
	PositionTrackPrefix = "PosTrackDB-"
	// ChunkLoadedRequestPrefix + dimension name + "_": a dimension's chunk
	// load requests (from /tickingarea preload and scripts).
	ChunkLoadedRequestPrefix = "chunk_loaded_request_"
	// DelayedActionPrefix + dimension name + "_": a dimension's delayed
	// action requests.
	DelayedActionPrefix = "delay_action_request_"
	// StructurePlacementPrefix + dimension name + "_": a dimension's
	// structure placement records.
	StructurePlacementPrefix = "structureplacement_"
	// POIPrefix starts every point of interest key: "poi.<dim>.regions" (a
	// dimension's region index) and "poi.<dim>.regions.<x>.<z>" (one region
	// of 512x512 blocks), raw binary.
	POIPrefix = "poi."
)
