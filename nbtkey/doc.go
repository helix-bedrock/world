// Package nbtkey names the NBT keys of Minecraft: Bedrock Edition's save
// format: the fields of item stacks, block entities, block states, actors,
// pending block ticks and saved structures, and the ids that tell block
// entities apart.
//
// Every key is the exact string the game reads and writes; the doc comment of
// each says what it holds and its NBT type. The package imports nothing, so
// any Helix library, the engine, its plugin API and the script API can use
// the same names without an import cycle.
package nbtkey
