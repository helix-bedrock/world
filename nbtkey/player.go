package nbtkey

// Keys of a player's saved data: where it is and what it may do.
const (
	// PlayerDimension is the dimension the player is in (TAG_Int).
	PlayerDimension = "DimensionId"
	// PlayerGameMode is its game mode (TAG_Int).
	PlayerGameMode = "PlayerGameMode"
	// Abilities holds the player's base abilities by name: a flag each (TAG_Byte, 0 or 1), its
	// speeds as blocks per tick (TAG_Compound of TAG_Byte and TAG_Float).
	Abilities = "abilities"
	// PlayerPermissionsLevel is the permission level: visitor, member, operator or custom, from 0
	// (TAG_Int).
	PlayerPermissionsLevel = "playerPermissionsLevel"
	// PermissionsLevel is the command level: which commands the player may run (TAG_Int).
	PermissionsLevel = "permissionsLevel"
)

// What a player's items are saved under, beside those Mainhand, Offhand and Armor name for every mob.
const (
	// PlayerInventory is the list of the player's 36 stacks, each with its Slot.
	PlayerInventory = "Inventory"
	// PlayerUIItems is the list of the stacks in the crafting grid, on the cursor and in the like slots.
	PlayerUIItems = "PlayerUIItems"
	// PlayerEnderChest is the list of the stacks in the player's ender chest.
	PlayerEnderChest = "EnderChestInventory"
	// PlayerSelectedSlot is the hotbar slot the player holds, an int from 0 to 8.
	PlayerSelectedSlot = "SelectedInventorySlot"
)
