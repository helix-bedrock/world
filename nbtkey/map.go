package nbtkey

// Keys of a saved map, the value of a map_<id> level key.
const (
	// MapParentID is the map one scale further out, -1 for none (TAG_Long).
	MapParentID = "parentMapId"
	// MapDimension is the dimension it shows (TAG_Byte).
	MapDimension = "dimension"
	// MapCentreX and MapCentreZ are the block at its middle (TAG_Int).
	MapCentreX = "xCenter"
	MapCentreZ = "zCenter"
	// MapScale is how far out it is, from 0: a pixel is 1<<scale blocks wide (TAG_Byte).
	MapScale = "scale"
	// MapUnlimitedTracking says players far off its edge show too (TAG_Byte, 0 or 1).
	MapUnlimitedTracking = "unlimitedTracking"
	// MapFullyExplored says every pixel is drawn (TAG_Byte, 0 or 1).
	MapFullyExplored = "fullyExplored"
	// MapLocked says it is never drawn again (TAG_Byte, 0 or 1).
	MapLocked = "mapLocked"
	// MapColors are its pixels, red, green, blue and alpha each (TAG_Byte_Array).
	MapColors = "colors"
	// MapDecorations are its markers on blocks (TAG_List of TAG_Compound), each a MapDecorationKey
	// and a MapDecorationData.
	MapDecorations = "decorations"
)

// Keys of a marker of a saved map.
const (
	// MapDecorationKey says what is marked (TAG_Compound): MapMarkType and the block.
	MapDecorationKey = "key"
	// MapDecorationData is how the marker looks (TAG_Compound): MapMarkType, MapMarkRotation,
	// MapMarkX and MapMarkY.
	MapDecorationData = "data"
	// MapMarkType is, in a MapDecorationKey, whether a block or an actor is marked and, in a
	// MapDecorationData, the marker's icon (TAG_Int).
	MapMarkType = "type"
	// MapMarkRotation is the way it points, in sixteenths of a turn (TAG_Int).
	MapMarkRotation = "rot"
	// MapMarkX and MapMarkY are its place on the map, a signed byte each (TAG_Int).
	MapMarkX = "x"
	MapMarkY = "y"
	// MapMarkBlockX, MapMarkBlockY and MapMarkBlockZ are the marked block (TAG_Int).
	MapMarkBlockX = "blockX"
	MapMarkBlockY = "blockY"
	MapMarkBlockZ = "blockZ"
)
