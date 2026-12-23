package nbtkey

// Keys of what a player's saved data says it may do.
const (
	// Abilities holds the player's base abilities by name: a flag each (TAG_Byte, 0 or 1), its
	// speeds as blocks per tick (TAG_Compound of TAG_Byte and TAG_Float).
	Abilities = "abilities"
	// PlayerPermissionsLevel is the permission level: visitor, member, operator or custom, from 0
	// (TAG_Int).
	PlayerPermissionsLevel = "playerPermissionsLevel"
	// PermissionsLevel is the command level: which commands the player may run (TAG_Int).
	PermissionsLevel = "permissionsLevel"
)
