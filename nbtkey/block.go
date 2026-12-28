package nbtkey

// Keys of a block state compound, as chunk palettes, item stacks (Block),
// pending ticks (BlockState) and saved structures store a block.
const (
	// BlockName is the block's name, such as "minecraft:stone" (TAG_String).
	BlockName = "name"
	// States holds the block's state values by state name (TAG_Compound of
	// TAG_Byte, TAG_Int or TAG_String values).
	States = "states"
	// Version is the block version the state was saved with (TAG_Int), which
	// tells the upgrader which changes to apply.
	Version = "version"
	// LegacyMeta is the block's metadata value (TAG_Short), which a block saved
	// before 1.13 has instead of States.
	LegacyMeta = "val"
)

// Keys of a chunk's pending block ticks record.
const (
	// CurrentTick is the world tick the record was saved at (TAG_Int).
	CurrentTick = "currentTick"
	// TickList lists the pending ticks (TAG_List of TAG_Compound with
	// BlockState, Time and the block's X, Y and Z).
	TickList = "tickList"
	// BlockState is the block a pending tick is for (TAG_Compound block
	// state).
	BlockState = "blockState"
	// Time is the world tick a pending tick runs at (TAG_Long).
	Time = "time"
)

// Keys of a saved structure (.mcstructure files and structure templates).
const (
	// FormatVersion is the structure format version (TAG_Int).
	FormatVersion = "format_version"
	// Size is the structure's size in blocks, X, Y and Z (TAG_List of
	// TAG_Int).
	Size = "size"
	// Structure holds the structure's blocks and entities (TAG_Compound).
	Structure = "structure"
	// Compression says how Structure is stored (TAG_Int): 0 or missing for a
	// plain compound, 1 for a zlib-compressed one in a byte array.
	Compression = "compression"
	// StructureWorldOrigin is where in the world the structure was saved
	// from, X, Y and Z (TAG_List of TAG_Int).
	StructureWorldOrigin = "structure_world_origin"
	// BlockIndices holds two layers of palette indices, one per block, -1 for
	// none (TAG_List of TAG_List of TAG_Int).
	BlockIndices = "block_indices"
	// Entities lists the structure's actors (TAG_List of actor compounds).
	Entities = "entities"
	// Palette holds the structure's palettes by name (TAG_Compound).
	Palette = "palette"
	// DefaultPalette is the name of the palette structures are placed with
	// (key in Palette, TAG_Compound).
	DefaultPalette = "default"
	// BlockPalette lists the palette's block states (TAG_List of block state
	// compounds).
	BlockPalette = "block_palette"
	// BlockPositionData holds extra data per block index, keyed by the index
	// in decimal (TAG_Compound of TAG_Compound).
	BlockPositionData = "block_position_data"
	// BlockEntityData is a block's saved block entity in BlockPositionData
	// (TAG_Compound).
	BlockEntityData = "block_entity_data"
)

// What a structure keeps beside the data of a block that waits for a tick.
const (
	// TickQueueData is the list of the ticks the block waits for.
	TickQueueData = "tick_queue_data"
	// TickDelay is how many ticks one is away (TAG_Int).
	TickDelay = "tick_delay"
)
