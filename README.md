<div align="center">

<img src=".github/helix-mark.svg" alt="Helix" width="120">

<p>
  <b>Minecraft: Bedrock Edition worlds in Go</b><br>
  Helix's own world format, and BDS worlds read and written byte for byte
</p>

[![Minecraft](https://img.shields.io/badge/minecraft-v1.26.70_(Bedrock)-black)](https://feedback.minecraft.net/hc/en-us/sections/360001186971-Release-Changelogs)
[![Go](https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/license-noncommercial-orange)](LICENSE)
[![Status](https://img.shields.io/badge/status-in_development-orange)](STATUS.md)
[![Discord](https://img.shields.io/discord/1568071670097518763?label=discord&logo=discord&logoColor=white&color=5865F2)](https://discord.gg/Fbmc69Gqr7)

</div>

## Why world?

world has two formats. Helix runs on its own (`hx`), which loads only what is needed and backs up
while the server runs. BDS's is there so worlds move both ways: `convert` turns a BDS world into a
Helix one and back, losing nothing.

For BDS worlds, world reads and writes the LevelDB database, chunks and
`level.dat` byte for byte the way the Bedrock Dedicated Server (BDS) does, so nothing
is lost or changed on the way to Helix and back.

Existing Go world readers aim to load and save worlds the game accepts, not to match BDS byte for
byte, so we wrote our own. Owning the code also lets us optimize reading and writing for Helix
(copy-on-write snapshots, batched writes, pluggable stores) without ever changing what ends up on
disk.

world is part of [Helix](https://github.com/helix-bedrock), a source-available Bedrock server engine in
Go, but it does not depend on the engine and is a plain library that any Go project can use.

## How it is checked

The storage format comes from BDS 1.26.60: every LevelDB key it uses, the chunk tags and the
encoding of each value. Worlds BDS saved are loaded and saved back, and the bytes are compared with
BDS's own.

## Quick Start

```bash
go get github.com/helix-bedrock/world
```

`mcdb` needs a `chunk.BlockRegistry` that maps block states to runtime IDs to read chunks; the
engine provides one, tests use a small fake. Level keys, players and `level.dat` open without one.

```go
db, err := mcdb.Open("worlds/My World", blocks)
if err != nil {
	return err
}
defer db.Close()

it := db.NewColumnIterator(nil) // nil: every dimension
defer it.Release()
for it.Next() {
	pos, col := it.Position(), it.Column()
	_ = pos
	_ = col.Chunk // blocks, biomes; col.Entities, col.BlockEntities
}
return it.Error()
```

## Packages

| Package | What it has |
|---|---|
| [`leveldb`](leveldb) | LevelDB with Bedrock's zlib and raw deflate compression (goleveldb with fixes, no panics) |
| [`chunk`](chunk) | Chunks and sub chunks in memory, palettes, block storage, disk and network encoding |
| [`blockupgrader`](blockupgrader) | Upgrades block states saved by older Bedrock versions (pmmp's upgrade schemas) |
| [`itemupgrader`](itemupgrader) | Gives items saved by older Bedrock versions their current names (pmmp's upgrade schemas) |
| [`mcdb`](mcdb) | The world provider, one-to-one with BDS 1.26.60: chunks, entities, block entities, chunk metadata, level keys, players, plugin namespaces, 5-second batched writes; pluggable through `KV`, `WorldStore` and `PlayerStore` |
| [`mcdb/leveldat`](mcdb/leveldat) | Reading and writing `level.dat`, keeping fields it does not know |
| [`hx`](hx), [`hx/store`](hx/store) | Helix's own world format and its record store, with backups |
| [`hxdb`](hxdb) | The world provider engines run on over a Helix world |
| [`convert`](convert) | BDS world to Helix world and back |
| [`lsm`](lsm) | Helix's own engine for BDS's LevelDB files |
| [`cube`](cube) | Block positions, height ranges and faces |

## Supported versions

Worlds are read and written as BDS 1.26.70 does. Chunks use chunk version 42 and sub chunk
version 9, checked against a world BDS 1.26.70.3 wrote. Block states from older worlds are upgraded
up to 1.26.50.

## Roadmap

What works today and what is left is in [STATUS.md](STATUS.md).

| Part | State |
|---|---|
| Helix's own world format, and converting BDS worlds both ways | 🟡 in use by the engine; memory limits and backup commands to come |
| LevelDB with Bedrock's compression | ✅ done |
| Chunks, entities, block entities, chunk metadata | ✅ byte for byte with BDS 1.26.60 |
| Level keys, players, plugin namespaces, `level.dat` | ✅ byte for byte with BDS 1.26.60 |
| Pluggable stores | ✅ done |
| Block state upgrading from older worlds | ✅ up to 1.26.50 |

**The goal is to match the latest Minecraft version exactly.** After that, every time Minecraft
updates, world will be updated to the new version. The project is maintained.

## Contributing

- **Found a bug or a difference from BDS?** Open an [issue](https://github.com/helix-bedrock/world/issues)
- **Want to contribute code?** Read the [contributing guide](https://github.com/helix-bedrock/.github/blob/main/CONTRIBUTING.md)
  and the [AI policy](https://github.com/helix-bedrock/.github/blob/main/AI_POLICY.md)

## License

Noncommercial use only: [PolyForm Noncommercial 1.0.0](LICENSE) with Helix's
[extra permissions](ADDITIONAL-PERMISSIONS.md). Anyone may use it, run servers with it
(even ones that make money) and sell their own plugins, but nobody may sell Helix or its
code. Helix's game behaviour is re-engineered from Minecraft's Bedrock Dedicated Server;
see [NOTICE.md](NOTICE.md). Not an official Minecraft product. Not approved by or
associated with Mojang or Microsoft.

Code first imported from goleveldb, Dragonfly and worldupgrader, and pmmp's schemas, keep
their original licenses; see [CREDITS.md](CREDITS.md) and [`licenses/`](licenses).
API docs: <https://pkg.go.dev/github.com/helix-bedrock/world>
