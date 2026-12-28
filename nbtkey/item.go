package nbtkey

// Keys of an item stack compound: an item in a container's Items list, in an
// actor's inventory or armour, or held in an item frame.
const (
	// Name is the item's name, such as "minecraft:stick" (TAG_String). The
	// same key in the Display compound holds the item's custom name, and in an
	// attribute compound the attribute's name.
	Name = "Name"
	// Count is how many items the stack holds (TAG_Byte).
	Count = "Count"
	// Damage is the item's metadata value (TAG_Short) in an item stack, and
	// the durability lost so far (TAG_Int) in the stack's Tag compound.
	Damage = "Damage"
	// WasPickedUp is set when the item was picked up from the ground
	// (TAG_Byte, 0 or 1).
	WasPickedUp = "WasPickedUp"
	// Block is the block state a block item places (TAG_Compound with
	// BlockName, States and Version).
	Block = "Block"
	// Tag is the item's user data (TAG_Compound): custom name, lore,
	// enchantments, durability and any block entity data.
	Tag = "tag"
	// CanPlaceOn lists the blocks the item can be placed on in Adventure mode
	// (TAG_List of TAG_String block names).
	CanPlaceOn = "CanPlaceOn"
	// CanDestroy lists the blocks the item can break in Adventure mode
	// (TAG_List of TAG_String block names).
	CanDestroy = "CanDestroy"
	// Slot is the item's slot index in a container's or inventory's Items
	// list (TAG_Byte).
	Slot = "Slot"
)

// Keys of an item's Tag compound.
const (
	// Display holds the item's custom Name and Lore (TAG_Compound).
	Display = "display"
	// Lore is the item's lore, one line per entry (TAG_List of TAG_String),
	// in the Display compound.
	Lore = "Lore"
	// Ench lists the item's enchantments (TAG_List of TAG_Compound, each with
	// ID as a TAG_Short enchantment id and EnchLevel).
	Ench = "ench"
	// EnchLevel is an enchantment's level (TAG_Short) in an Ench entry.
	EnchLevel = "lvl"
	// RepairCost is the extra experience cost of repairing or renaming the
	// item in an anvil (TAG_Int).
	RepairCost = "RepairCost"
	// Unbreakable keeps the item from losing durability (TAG_Byte, 0 or 1).
	Unbreakable = "Unbreakable"
	// BlockEntityTag is the saved block entity of a block item picked with
	// its data (TAG_Compound, without the block entity's position).
	BlockEntityTag = "BlockEntityTag"
	// ItemLock locks the item in the player's inventory (TAG_Byte: 1 locks
	// it in its slot, 2 in the inventory).
	ItemLock = "minecraft:item_lock"
	// KeepOnDeath keeps the item in the player's inventory when they die
	// (TAG_Byte, 0 or 1).
	KeepOnDeath = "minecraft:keep_on_death"
	// Pages lists the pages of a book and quill or written book (TAG_List of
	// TAG_Compound, each with the page's text).
	Pages = "pages"
	// StorageContent holds what a storage item such as a bundle holds, as
	// saved in the item's Tag.
	StorageContent = "storage_item_component_content"
	// BundleWeight is the weight of what a storage item holds, saved in the
	// item's Tag (TAG_Int).
	BundleWeight = "bundle_weight"
	// BundleID is the dynamic container id plus one that the client names a
	// storage item by (TAG_Int). It is sent to clients in place of
	// StorageContent, never saved.
	BundleID = "bundle_id"
)
