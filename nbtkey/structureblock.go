package nbtkey

// The keys of a structure block's block entity. Each axis has its own offset and size: the axis
// (X, Y or Z) comes before StructureOffset and StructureSize.
const (
	// StructureMode is what the block does: data, save, load, corner, invalid or export, as a
	// number (TAG_Int).
	StructureMode = "data"
	// StructureRedstoneSaveMode says where a powered block saves: memory or disk (TAG_Int).
	StructureRedstoneSaveMode = "redstoneSaveMode"
	// StructureIsPowered says redstone powered the block when it was last checked (TAG_Byte).
	StructureIsPowered = "isPowered"
	// StructureOffset ends the key of the way to the structure's corner on an axis, in blocks (TAG_Int).
	StructureOffset = "StructureOffset"
	// StructureSize ends the key of the structure's size on an axis, in blocks (TAG_Int).
	StructureSize = "StructureSize"
	// StructureName is the structure's name as typed (TAG_String).
	StructureName = "structureName"
	// StructureFilteredName is the name after the profanity filter (TAG_String).
	StructureFilteredName = "filteredStructureName"
	// StructureDataField is the text of the data mode (TAG_String).
	StructureDataField = "dataField"
	// StructureIgnoreEntities leaves entities out of saves and loads (TAG_Byte).
	StructureIgnoreEntities = "ignoreEntities"
	// StructureIncludePlayers puts players into a save (TAG_Byte).
	StructureIncludePlayers = "includePlayers"
	// StructureRemoveBlocks leaves blocks out (TAG_Byte).
	StructureRemoveBlocks = "removeBlocks"
	// StructureKeepVoid saves structure voids as blocks (TAG_Byte).
	StructureKeepVoid = "keepStructureVoid"
	// StructureLastTouched is the unique ID of the player who last changed the block (TAG_Long).
	StructureLastTouched = "lastTouchedPlayerId"
	// StructureShowBoundingBox draws the structure's outline (TAG_Byte).
	StructureShowBoundingBox = "showBoundingBox"
	// StructureRotation is how far a load is turned, in quarters (TAG_Byte).
	StructureRotation = "rotation"
	// StructureMirror is the axis a load is mirrored along, 0 for none (TAG_Byte).
	StructureMirror = "mirror"
	// StructureAnimationMode is how a load appears: at once, by layer or by block (TAG_Byte).
	StructureAnimationMode = "animationMode"
	// StructureAnimationSeconds is how long a load takes to appear (TAG_Float).
	StructureAnimationSeconds = "animationSeconds"
	// StructureAnimationTicks is that time in ticks, as older versions saved it (TAG_Int).
	StructureAnimationTicks = "animationTicks"
	// StructureIntegrity is the share of blocks a load places, 0 to 100 (TAG_Float).
	StructureIntegrity = "integrity"
	// StructureSeed chooses which blocks a load below full integrity places (TAG_Long).
	StructureSeed = "seed"
)
