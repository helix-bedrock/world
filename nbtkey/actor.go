package nbtkey

// Keys of an actor compound, as chunks, players and saved structures store
// an actor.
const (
	// Identifier is the actor's type, such as "minecraft:zombie"
	// (TAG_String).
	Identifier = "identifier"
	// UniqueID is the actor's id, unique in the world (TAG_Long).
	UniqueID = "UniqueID"
	// Pos is the actor's position, X, Y and Z in blocks (TAG_List of
	// TAG_Float).
	Pos = "Pos"
	// HomePos is the block a mob keeps as its home, such as a piglin
	// brute's post (TAG_List of three TAG_Float).
	HomePos = "HomePos"
	// Rotation is the actor's yaw and pitch in degrees (TAG_List of
	// TAG_Float).
	Rotation = "Rotation"
	// Motion is the actor's velocity, X, Y and Z in blocks per tick
	// (TAG_List of TAG_Float).
	Motion = "Motion"
	// OnGround says whether the actor stands on a block (TAG_Byte, 0 or 1).
	OnGround = "OnGround"
	// FallDistance is how far the actor has fallen so far, in blocks
	// (TAG_Float).
	FallDistance = "FallDistance"
	// Age is an age in ticks: a mob's (TAG_Int, counting up to adulthood
	// from a negative value for a baby), an item or experience orb actor's
	// (TAG_Short) or an end gateway's (TAG_Int).
	Age = "Age"
	// Health is the health of an item or experience orb actor (TAG_Short).
	// Mobs keep theirs in Attributes.
	Health = "Health"
	// Armor lists the actor's armour, head to feet then body (TAG_List of
	// item stack compounds).
	Armor = "Armor"
	// Mainhand holds the item in the actor's main hand (TAG_List of one item
	// stack compound).
	Mainhand = "Mainhand"
	// Offhand holds the item in the actor's off hand (TAG_List of one item
	// stack compound).
	Offhand = "Offhand"
	// Variant is the actor's variant number (TAG_Int).
	Variant = "Variant"
	// MarkVariant is the actor's second variant number (TAG_Int).
	MarkVariant = "MarkVariant"
	// Color is the actor's colour index (TAG_Byte).
	Color = "Color"
	// Persistent keeps the actor from despawning (TAG_Byte, 0 or 1).
	Persistent = "Persistent"
)

// Keys of an attribute compound in an actor's Attributes list.
const (
	// Attributes lists the actor's attributes (TAG_List of TAG_Compound with
	// Name, Base, Current, Min, Max, DefaultMin and DefaultMax).
	Attributes = "Attributes"
	// Base is the attribute's value before modifiers (TAG_Float).
	Base = "Base"
	// Current is the attribute's value now (TAG_Float).
	Current = "Current"
	// Min is the attribute's lowest value (TAG_Float).
	Min = "Min"
	// Max is the attribute's highest value (TAG_Float).
	Max = "Max"
	// DefaultMin is the attribute's lowest value by default (TAG_Float).
	DefaultMin = "DefaultMin"
	// DefaultMax is the attribute's highest value by default (TAG_Float).
	DefaultMax = "DefaultMax"
)
