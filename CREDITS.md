# Credits

Code in this repo that was ported from other projects, as required by the
[porting rules](https://github.com/helix-bedrock/.github/blob/main/PORTING.md).

| Helix path | Source project | Source path | Commit | License |
|---|---|---|---|---|
| `leveldb/` | [syndtr/goleveldb](https://github.com/syndtr/goleveldb) by Suryandaru Triandana | `leveldb/` | [`126854a`](https://github.com/syndtr/goleveldb/commit/126854af5e6d8295ef8e8bee3040dd8380ae72e8) | BSD-2-Clause (`leveldb/LICENSE`) |
| `chunk/` | [df-mc/dragonfly](https://github.com/df-mc/dragonfly) by Dragonfly Tech | `server/world/chunk/` (including `legacy_states.nbt`) | [`1793369`](https://github.com/df-mc/dragonfly/commit/1793369709ceed934675d69e86ff6c828e4216c8) | MIT |
| `mcdb/` | [df-mc/dragonfly](https://github.com/df-mc/dragonfly) by Dragonfly Tech | `server/world/mcdb/` | [`1793369`](https://github.com/df-mc/dragonfly/commit/1793369709ceed934675d69e86ff6c828e4216c8) | MIT |
| `cube/` (subset: `Pos`, `Range`, `Face`) | [df-mc/dragonfly](https://github.com/df-mc/dragonfly) by Dragonfly Tech | `server/block/cube/pos.go`, `range.go`, `face.go` | [`1793369`](https://github.com/df-mc/dragonfly/commit/1793369709ceed934675d69e86ff6c828e4216c8) | MIT |
| `blockupgrader/*.go` | [df-mc/worldupgrader](https://github.com/df-mc/worldupgrader) by Dragonfly | `blockupgrader/` | [`634e943`](https://github.com/df-mc/worldupgrader/commit/634e943988fa0e1b7985974863cba2463fdd431f) | MIT |
| `blockupgrader/schemas/` (except `0192`, written for Helix, and `0351`) | [pmmp/BedrockBlockUpgradeSchema](https://github.com/pmmp/BedrockBlockUpgradeSchema) | `nbt_upgrade_schema/` | [`4e874a1`](https://github.com/pmmp/BedrockBlockUpgradeSchema/commit/4e874a162c4d41a9db7df72980e97849d6942d5d) | CC0-1.0 |
| `blockupgrader/schemas/0351_1.26.40_to_1.26.50.json` | [df-mc/worldupgrader](https://github.com/df-mc/worldupgrader) | `blockupgrader/schemas/0351_1.26.40_to_1.26.50.27.json` | [`634e943`](https://github.com/df-mc/worldupgrader/commit/634e943988fa0e1b7985974863cba2463fdd431f) | MIT; version fields changed to 1.26.50.0 so it applies to states saved by 1.26.40 |
| `itemupgrader/schemas/`, `itemupgrader/block_items.json`, `itemupgrader/numeric_ids.json` | [pmmp/BedrockItemUpgradeSchema](https://github.com/pmmp/BedrockItemUpgradeSchema) | `id_meta_upgrade_schema/`, `1.12.0_item_id_to_block_id_map.json`, `item_legacy_id_map.json` | [`146507e`](https://github.com/pmmp/BedrockItemUpgradeSchema/commit/146507e04e03c75751ffb14eaa8b8ac832b9a754) | CC0-1.0 |
| `leveldb/opt/options.go`, `leveldb/table/` (flate compression) | [df-mc/goleveldb](https://github.com/df-mc/goleveldb) by Dragonfly Tech | `leveldb/table/reader.go`, `writer.go`, `table.go`, `leveldb/opt/options.go` | [`e85415c`](https://github.com/df-mc/goleveldb/commit/e85415c04dab8522f9f67f66e1d25511478c1769) | BSD-2-Clause; reworked to remove package-level state |

## Unmerged upstream pull requests

goleveldb has not been maintained since 2022. These open pull requests against
`syndtr/goleveldb` are applied on top of `126854a`. Each was contributed to
that BSD-2-Clause repo.

| PR | Author | Head commit | What it does |
|---|---|---|---|
| [#457](https://github.com/syndtr/goleveldb/pull/457) | SashaMIT | `974b21a105c8` | Reject batch sequence numbers that overflow an internal key instead of panicking |
| [#455](https://github.com/syndtr/goleveldb/pull/455) | k2s | `00b3281ca8ba` | Recover journal batches below the manifest's sequence, as C++ LevelDB (and so BDS) writes them; previously they were silently dropped |
| [#456](https://github.com/syndtr/goleveldb/pull/456) | k2s | `bdc96830fb75` | `cache.GetStats` no longer panics after `Close` |
| [#300](https://github.com/syndtr/goleveldb/pull/300) | WangXiangUSTC | `ea514d43ecec` | Fix a slice-bounds panic in `tFiles.newIndexIterator` |
| [#414](https://github.com/syndtr/goleveldb/pull/414) | qianbin | `bbf4482c72bd` | Throttle manifest rebuilding |
| [#376](https://github.com/syndtr/goleveldb/pull/376) | kingeasternsun | `589e7bac6811` | Simpler pointer update in `memdb.Delete` |
| [#384](https://github.com/syndtr/goleveldb/pull/384) | holiman | `c612a5c66d20` | Skip repeated comparisons in the memdb skiplist |
| [#416](https://github.com/syndtr/goleveldb/pull/416) | qianbin | `f4fac812c77e` | Store memdb nodes and data in one slice (faster) |
| [#421](https://github.com/syndtr/goleveldb/pull/421) | qianbin | `31a63ab4c23a` | Faster merged iterator |
| [#407](https://github.com/syndtr/goleveldb/pull/407) | qianbin | `9b667debf2a1` | `BufferPool` without unexpected allocations |
| [#420](https://github.com/syndtr/goleveldb/pull/420) | qianbin | `3284c3537567` | Skip target-level tables that no source key overlaps during compaction |

Not applied: #362 (treats "no space left on device" as recoverable by matching
error text), #379 (overwrites memdb values in place, which corrupts slices that
iterators still hold), #419 (`WaitGroup.Add` racing with `Wait` in `Close`),
and PRs that only change CI, docs or formatting.

## Helix changes

- Bedrock block types 2 (zlib) and 4 (raw deflate) are read; type 4 is
  written. The type numbers come from Mojang's LevelDB fork as published in
  [pmmp/leveldb](https://github.com/pmmp/leveldb/blob/aba9e148149bda96c5212905c67275a53e701b1c/include/leveldb/options.h)
  (BSD-3-Clause, branch `mojang-compatible`); no code was copied.
- `BufferPool` keeps no buffer over 1 MiB, and inflating a block over
  256 KiB is counted first and inflated into a buffer of exactly its size: a
  huge pooled buffer handed to a small block read pinned all of it in the block
  cache, which counts the block's length, so a world with chunks of hundreds of
  megabytes grew the cache to gigabytes.
- Big values are streamed, never held whole (`table/stream.go`,
  `db_stream.go`): a data block of 1 MiB or more is inflated from the file as
  its entries are walked (`streamIter`, never cached), `DB.GetStream` and
  `table.Reader.FindStream` read a value as a stream, `Transaction.PutStream` and
  `Writer.AppendStream` write one as a block of its own, compressed as it is
  read, compaction copies big entries as streams, and the DB iterator reads a
  value only when asked (`iterator.ValueStream`, `ValueSize`).
- Compaction reply channels are buffered and never closed, fixing a data race
  that upstream hid with `recover()` (`TestDB_TransientError` under `-race`).
- No `panic` in library code. Upstream's internal "BUG" checks now log,
  clamp or return an error, and compaction exits with `runtime.Goexit`
  instead of a recovered panic. `leveldb/testutil` (test helpers only) is
  excluded from the lint rule.
- `chunk`: the legacy table and block upgrader live in an `Upgrader` value
  passed to `DiskDecode` instead of package state; `LightArea` returns an
  error; decoding rejects invalid palette sizes, palette counts over 4096,
  palette indices past the palette, `nil` block storages and sub-chunk Y
  values out of range (the last found by fuzzing) instead of crashing.
- `blockupgrader`: schemas live in an `Upgrader` value; schemas that would
  have panicked during an upgrade are rejected when loaded; `Upgrade` no
  longer modifies the caller's property map.
- `mcdb`: plain `ChunkPos` and `Dimension` types instead of Dragonfly's
  engine types, `level.dat` values exposed directly, player IDs as strings
  (no `uuid` dependency), no default logger, and no panics. Unknown
  `level.dat` fields are kept and written back; `level.dat` is replaced
  atomically and its header length is checked. Entity ID lists of the wrong
  length, unknown dimensions and failed scheduled updates are handled
  instead of crashing, and the column iterator no longer recurses per key.
