package nbtkey

// Keys of a village's INFO record: its clocks and its boxes.
const (
	// VillageTick is the village's own clock, in ticks (TAG_Long).
	VillageTick = "Tick"
	// VillageMTick, VillagePDTick, VillageBDTime and VillageGDTime are further times of the
	// village (TAG_Long), 0 in a new one.
	VillageMTick  = "MTick"
	VillagePDTick = "PDTick"
	VillageBDTime = "BDTime"
	VillageGDTime = "GDTime"
	// VillageInitialized says the village is complete (TAG_Byte, 0 or 1).
	VillageInitialized = "Initialized"
	// VillageVersion is the version of the record (TAG_Byte).
	VillageVersion = "Version"
	// VillageMinX, VillageMinY and VillageMinZ are the lowest corner of the box around its
	// points of interest (TAG_Int).
	VillageMinX = "X0"
	VillageMinY = "Y0"
	VillageMinZ = "Z0"
	// VillageMaxX, VillageMaxY and VillageMaxZ are the highest corner of that box, one past
	// the last block (TAG_Int).
	VillageMaxX = "X1"
	VillageMaxY = "Y1"
	VillageMaxZ = "Z1"
	// VillageRaidMinX, VillageRaidMinY and VillageRaidMinZ are the lowest corner of the box a
	// raid is about (TAG_Int).
	VillageRaidMinX = "RX0"
	VillageRaidMinY = "RY0"
	VillageRaidMinZ = "RZ0"
	// VillageRaidMaxX, VillageRaidMaxY and VillageRaidMaxZ are the highest corner of that box
	// (TAG_Int).
	VillageRaidMaxX = "RX1"
	VillageRaidMaxY = "RY1"
	VillageRaidMaxZ = "RZ1"
)

// Keys of a village's DWELLERS and PLAYERS records: who lives there and what players did.
const (
	// VillageDwellers holds one compound per role, in the order inhabitant, defender, hostile,
	// passive (TAG_List of TAG_Compound), each with VillageActors.
	VillageDwellers = "Dwellers"
	// VillageActors are the entities of a role (TAG_List of TAG_Compound).
	VillageActors = "actors"
	// VillageActorID is an entity's unique ID (TAG_Long).
	VillageActorID = "ID"
	// VillageActorSeen is the VillageTick it was last near at (TAG_Long).
	VillageActorSeen = "TS"
	// VillageActorPos is the block it was last at (TAG_List of three TAG_Int).
	VillageActorPos = "last_saved_pos"
	// VillageActorWorked is the VillageTick a villager last worked at (TAG_Long), left out for one that
	// never did.
	VillageActorWorked = "last_worked"
	// VillagePlayers are the players the village knows (TAG_List of TAG_Compound).
	VillagePlayers = "Players"
)

// Keys of a village's POI record: the points of interest its dwellers claim.
const (
	// VillagePOI holds one compound per dweller with a claim (TAG_List of TAG_Compound).
	VillagePOI = "POI"
	// VillagePOIOwner is the dweller's unique ID (TAG_Long).
	VillagePOIOwner = "VillagerID"
	// VillagePOIInstances are its bed, bell and job site (TAG_List of three TAG_Compound), each
	// a block by VillagePOIX, VillagePOIY and VillagePOIZ and what it is by Name.
	VillagePOIInstances = "instances"
	// VillagePOISkip says the dweller has none of this kind (TAG_Byte, 0 or 1).
	VillagePOISkip = "Skip"
	// VillagePOIX, VillagePOIY and VillagePOIZ are the block (TAG_Int).
	VillagePOIX = "X"
	VillagePOIY = "Y"
	VillagePOIZ = "Z"
	// VillagePOIType is 0 for a bed, 1 for a bell, 2 for a job site (TAG_Int).
	VillagePOIType = "Type"
	// VillagePOIInitEvent is the entity event of who claims it (TAG_String).
	VillagePOIInitEvent = "InitEvent"
	// VillagePOISound is the sound of working there (TAG_String).
	VillagePOISound = "SoundEvent"
	// VillagePOIUseBox says dwellers aim at the block's box (TAG_Byte, 0 or 1).
	VillagePOIUseBox = "UseAABB"
	// VillagePOIRadius is how near counts as there, in blocks (TAG_Float).
	VillagePOIRadius = "Radius"
	// VillagePOIOwners is how many dwellers own it now (TAG_Long).
	VillagePOIOwners = "OwnerCount"
	// VillagePOICapacity is how many may own it (TAG_Long).
	VillagePOICapacity = "Capacity"
	// VillagePOIWeight is its weight in a random pick of a job site (TAG_Long).
	VillagePOIWeight = "Weight"
)
