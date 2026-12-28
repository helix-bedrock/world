package nbtkey

// Keys every block entity compound has, and keys shared by many kinds.
const (
	// ID is a block entity's kind, one of the BlockEntity ids such as
	// BlockEntityChest (TAG_String). In an Ench entry it is the enchantment
	// id (TAG_Short).
	ID = "id"
	// X is a block entity's or pending tick's block X coordinate (TAG_Int).
	X = "x"
	// Y is a block entity's or pending tick's block Y coordinate (TAG_Int).
	Y = "y"
	// Z is a block entity's or pending tick's block Z coordinate (TAG_Int).
	Z = "z"
	// IsMovable says whether pistons may move the block entity (TAG_Byte, 0
	// or 1).
	IsMovable = "isMovable"
	// CustomName is the name given to a container, a nameable block entity
	// or an actor, such as with an anvil or a name tag (TAG_String).
	CustomName = "CustomName"
	// Items lists the items of a container block entity, a shulker box item
	// or an actor's inventory (TAG_List of item stack compounds with Slot).
	Items = "Items"
	// Item is the one item an item frame, flower pot, jukebox, lectern or
	// similar block entity holds (TAG_Compound item stack).
	Item = "Item"
	// LootTable is the loot table path a container fills itself from when
	// first opened, such as "loot_tables/chests/simple_dungeon.json"
	// (TAG_String).
	LootTable = "LootTable"
	// LootTableSeed is the seed of the random draw from LootTable (TAG_Int).
	LootTableSeed = "LootTableSeed"
	// Findable marks a container that structure generation filled, so
	// locator maps and explorers may find it (TAG_Byte, 0 or 1).
	Findable = "Findable"
)

// Keys of chest block entities that pair into a large chest.
const (
	// PairX is the X coordinate of the chest this one pairs with (TAG_Int).
	PairX = "pairx"
	// PairZ is the Z coordinate of the chest this one pairs with (TAG_Int).
	PairZ = "pairz"
	// PairLead is set on the chest of a pair that holds the shared state
	// (TAG_Byte, 0 or 1).
	PairLead = "pairlead"
	// ForceUnpair keeps the chest from pairing with its neighbour (TAG_Byte,
	// 0 or 1).
	ForceUnpair = "forceunpair"
)

// Keys of sign and hanging sign block entities.
const (
	// FrontText and BackText hold the text of each side of a sign
	// (TAG_Compound with Text, SignTextColor, IgnoreLighting, TextOwner and
	// PersistFormatting).
	FrontText = "FrontText"
	// BackText holds the text of the back of a sign; see FrontText.
	BackText = "BackText"
	// Text is one side's text, lines split by '\n' (TAG_String).
	Text = "Text"
	// SignTextColor is the side's text colour as ARGB (TAG_Int).
	SignTextColor = "SignTextColor"
	// IgnoreLighting makes the side's text glow (TAG_Byte, 0 or 1).
	IgnoreLighting = "IgnoreLighting"
	// TextOwner is the XUID of the player who wrote the side's text
	// (TAG_String).
	TextOwner = "TextOwner"
	// PersistFormatting keeps the side's formatting codes (TAG_Byte, 0 or 1).
	PersistFormatting = "PersistFormatting"
	// HideGlowOutline hides the outline of glowing text (TAG_Byte, 0 or 1).
	HideGlowOutline = "HideGlowOutline"
	// IsWaxed locks the sign against editing (TAG_Byte, 0 or 1).
	IsWaxed = "IsWaxed"
	// LockedForEditingBy is the unique id of the player editing the sign, or
	// -1 (TAG_Long).
	LockedForEditingBy = "LockedForEditingBy"
)

// Block entity ids: the values of a block entity's ID key.
const (
	// BlockEntityBanner is a standing or wall banner.
	BlockEntityBanner = "Banner"
	// BlockEntityBarrel is a barrel.
	BlockEntityBarrel = "Barrel"
	// BlockEntityBeacon is a beacon.
	BlockEntityBeacon = "Beacon"
	// BlockEntityBed is a bed (its colour).
	BlockEntityBed = "Bed"
	// BlockEntityBeehive is a bee nest or beehive.
	BlockEntityBeehive = "Beehive"
	// BlockEntityBell is a bell.
	BlockEntityBell = "Bell"
	// BlockEntityBlastFurnace is a blast furnace.
	BlockEntityBlastFurnace = "BlastFurnace"
	// BlockEntityBrewingStand is a brewing stand.
	BlockEntityBrewingStand = "BrewingStand"
	// BlockEntityBrushableBlock is suspicious sand or suspicious gravel.
	BlockEntityBrushableBlock = "BrushableBlock"
	// BlockEntityCalibratedSculkSensor is a calibrated sculk sensor.
	BlockEntityCalibratedSculkSensor = "CalibratedSculkSensor"
	// BlockEntityCampfire is a campfire or soul campfire.
	BlockEntityCampfire = "Campfire"
	// BlockEntityCauldron is a cauldron (its potion and colour).
	BlockEntityCauldron = "Cauldron"
	// BlockEntityChest is a chest, trapped chest or copper chest.
	BlockEntityChest = "Chest"
	// BlockEntityChiseledBookshelf is a chiseled bookshelf.
	BlockEntityChiseledBookshelf = "ChiseledBookshelf"
	// BlockEntityComparator is a redstone comparator.
	BlockEntityComparator = "Comparator"
	// BlockEntityConduit is a conduit.
	BlockEntityConduit = "Conduit"
	// BlockEntityCopperGolemStatue is a copper golem statue.
	BlockEntityCopperGolemStatue = "CopperGolemStatue"
	// BlockEntityCrafter is a crafter.
	BlockEntityCrafter = "Crafter"
	// BlockEntityCreakingHeart is a creaking heart.
	BlockEntityCreakingHeart = "CreakingHeart"
	// BlockEntityDaylightDetector is a daylight detector.
	BlockEntityDaylightDetector = "DaylightDetector"
	// BlockEntityDecoratedPot is a decorated pot.
	BlockEntityDecoratedPot = "DecoratedPot"
	// BlockEntityDispenser is a dispenser.
	BlockEntityDispenser = "Dispenser"
	// BlockEntityDropper is a dropper.
	BlockEntityDropper = "Dropper"
	// BlockEntityEnchantTable is an enchanting table.
	BlockEntityEnchantTable = "EnchantTable"
	// BlockEntityEndGateway is an end gateway.
	BlockEntityEndGateway = "EndGateway"
	// BlockEntityEnderChest is an ender chest.
	BlockEntityEnderChest = "EnderChest"
	// BlockEntityFlowerPot is a flower pot.
	BlockEntityFlowerPot = "FlowerPot"
	// BlockEntityFurnace is a furnace.
	BlockEntityFurnace = "Furnace"
	// BlockEntityGlowItemFrame is a glow item frame.
	BlockEntityGlowItemFrame = "GlowItemFrame"
	// BlockEntityHangingSign is a hanging sign.
	BlockEntityHangingSign = "HangingSign"
	// BlockEntityHopper is a hopper.
	BlockEntityHopper = "Hopper"
	// BlockEntityItemFrame is an item frame.
	BlockEntityItemFrame = "ItemFrame"
	// BlockEntityJigsaw is a jigsaw block.
	BlockEntityJigsaw = "JigsawBlock"
	// BlockEntityJukebox is a jukebox.
	BlockEntityJukebox = "Jukebox"
	// BlockEntityLectern is a lectern.
	BlockEntityLectern = "Lectern"
	// BlockEntityMobSpawner is a monster spawner.
	BlockEntityMobSpawner = "MobSpawner"
	// BlockEntityMovingBlock is a block being moved by a piston.
	BlockEntityMovingBlock = "MovingBlock"
	// BlockEntityMusic is a note block.
	BlockEntityMusic = "Music"
	// BlockEntityPistonArm is a piston or sticky piston.
	BlockEntityPistonArm = "PistonArm"
	// BlockEntitySculkSensor is a sculk sensor.
	BlockEntitySculkSensor = "SculkSensor"
	// BlockEntitySculkShrieker is a sculk shrieker.
	BlockEntitySculkShrieker = "SculkShrieker"
	// BlockEntityShelf is a shelf.
	BlockEntityShelf = "Shelf"
	// BlockEntityShulkerBox is a shulker box of any colour.
	BlockEntityShulkerBox = "ShulkerBox"
	// BlockEntitySign is a standing or wall sign.
	BlockEntitySign = "Sign"
	// BlockEntitySkull is a mob head.
	BlockEntitySkull = "Skull"
	// BlockEntitySmoker is a smoker.
	BlockEntitySmoker = "Smoker"
	// BlockEntityStructureBlock is a structure block.
	BlockEntityStructureBlock = "StructureBlock"
	// BlockEntityTrialSpawner is a trial spawner.
	BlockEntityTrialSpawner = "TrialSpawner"
	// BlockEntityVault is a vault.
	BlockEntityVault = "Vault"
)
