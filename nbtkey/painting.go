package nbtkey

// Keys of a painting's actor compound.
const (
	// PaintingMotive is the name of the picture it shows (TAG_String).
	PaintingMotive = "Motive"
	// PaintingOldMotive is PaintingMotive in old worlds (TAG_String).
	PaintingOldMotive = "Motif"
	// PaintingDirection is the way it faces: south, west, north or east, from 0 (TAG_Byte).
	PaintingDirection = "Direction"
	// PaintingOldDirection is the way it faces in old worlds: north, west, south or east, from 0
	// (TAG_Byte).
	PaintingOldDirection = "Dir"
)
