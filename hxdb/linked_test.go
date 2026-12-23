package hxdb

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/helix-bedrock/world/chunk"
	"github.com/helix-bedrock/world/cube"
	"github.com/helix-bedrock/world/mcdb"
)

// linkedWorld is a world two chests and a player move diamonds between.
type linkedWorld struct {
	t   *testing.T
	reg *testRegistry
	dir string
	db  *DB
}

var (
	linkedPlayer = mcdb.PlayerIDs{MsaID: "msa", SelfSignedID: "self"}
	// The chests' chunks, in two dimensions.
	chestA, chestB = chunkID{mcdb.Overworld, mcdb.ChunkPos{1, 2}}, chunkID{mcdb.End, mcdb.ChunkPos{40, -3}}
)

// column is a chunk with a chest of n diamonds.
func (w *linkedWorld) column(id chunkID, n int) mcdb.LinkedColumn {
	r, _ := id.dim.Range()
	at := cube.Pos{int(id.pos[0])*16 + 1, 5, int(id.pos[1])*16 + 1}
	items := []any{}
	if n > 0 {
		items = append(items, map[string]any{"Slot": uint8(0), "Name": "minecraft:diamond", "Count": uint8(n)}) //nolint:gosec // few
	}
	return mcdb.LinkedColumn{Pos: id.pos, Dim: id.dim, Column: &chunk.Column{Chunk: chunk.New(w.reg, r), BlockEntities: []chunk.BlockEntity{{Pos: at, Data: map[string]any{
		"id": "Chest", "x": int32(at[0]), "y": int32(at[1]), "z": int32(at[2]), "Items": items, //nolint:gosec // small
	}}}}}
}

// store stores both chests and the player together.
func (w *linkedWorld) store(a, b, player int) error {
	return w.db.StoreLinked([]mcdb.LinkedColumn{w.column(chestA, a), w.column(chestB, b)},
		[]mcdb.LinkedPlayer{{IDs: linkedPlayer, Data: map[string]any{"diamonds": int32(player)}}}) //nolint:gosec // few
}

// onDisk opens a copy of the world's files as they are now, as after a crash, and returns the
// diamonds in both chests and on the player.
func (w *linkedWorld) onDisk() [3]int {
	w.t.Helper()
	dir := w.t.TempDir()
	if err := filepath.WalkDir(w.dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.Name() == ".lock" {
			return err
		}
		to := filepath.Join(dir, strings.TrimPrefix(path, w.dir))
		if e.IsDir() {
			return os.MkdirAll(to, 0o750)
		}
		b, err := os.ReadFile(path) //nolint:gosec // the test's own files
		if err != nil {
			return err
		}
		return os.WriteFile(to, b, 0o600)
	}); err != nil {
		w.t.Fatal(err)
	}
	db := openTest(w.t, dir, w.reg)
	defer func() { _ = db.Close() }()
	var got [3]int
	for i, id := range []chunkID{chestA, chestB} {
		col, err := db.LoadColumn(id.pos, id.dim)
		if errors.Is(err, mcdb.ErrNotFound) {
			continue
		}
		if err != nil {
			w.t.Fatal(err)
		}
		items, _ := col.BlockEntities[0].Data["Items"].([]any)
		for _, it := range items {
			got[i] += int(it.(map[string]any)["Count"].(uint8))
		}
	}
	data, _, err := db.LoadPlayer(linkedPlayer)
	if err != nil {
		w.t.Fatal(err)
	}
	n, _ := data["diamonds"].(int32)
	got[2] = int(n)
	return got
}

// want fails the test unless the files hold these diamonds.
func (w *linkedWorld) want(when string, want [3]int) {
	w.t.Helper()
	if got := w.onDisk(); got != want {
		w.t.Errorf("%s: chests and player hold %v, want %v", when, got, want)
	}
}

// player returns the diamonds the open world has for the player.
func (w *linkedWorld) player() int32 {
	w.t.Helper()
	data, ok, err := w.db.LoadPlayer(linkedPlayer)
	if err != nil || !ok {
		w.t.Fatalf("load player: %v, %v", ok, err)
	}
	n, _ := data["diamonds"].(int32)
	return n
}

// blockFolder puts something at path that keeps a folder from being made there, while a file
// asked for under it is only missing: a world like that fails when it writes, not when it looks
// for what is stored. On Windows a file does; elsewhere looking under a file is an error of its
// own, and a link to nowhere does.
func blockFolder(path string) error {
	if runtime.GOOS == "windows" {
		return os.WriteFile(path, nil, 0o600)
	}
	return os.Symlink("nowhere", path)
}

// TestStoreLinkedAllOrNothing moves diamonds between two chests in different chunks and
// dimensions and a player, with the disk refusing before, in and after the commit: the files
// hold all of a move or none of it.
func TestStoreLinkedAllOrNothing(t *testing.T) {
	w := &linkedWorld{t: t, reg: newTestRegistry(), dir: t.TempDir()}
	w.db = openTest(t, w.dir, w.reg)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// Only the first chest and the player so far: the End's folder must not exist yet.
	check(w.db.StoreLinked([]mcdb.LinkedColumn{w.column(chestA, 64)}, []mcdb.LinkedPlayer{{IDs: linkedPlayer, Data: map[string]any{"diamonds": int32(0)}}}))
	w.want("the first save", [3]int{64, 0, 0})

	// Nothing can be written where the End's folder belongs.
	block := filepath.Join(w.dir, "end")
	if _, err := os.Stat(block); err == nil {
		t.Fatal("the End's folder exists; the test cannot block it")
	}
	check(blockFolder(block))
	if err := w.store(30, 14, 20); err == nil {
		t.Fatal("the store worked; the test does not block the disk")
	}
	check(os.Remove(block))
	w.want("refused in the commit", [3]int{64, 0, 0})
	check(blockFolder(block))
	if n := w.player(); n != 20 {
		t.Errorf("the waiting player has %d diamonds, want 20", n)
	}
	// Refused before its own round: the older one still waits.
	if err := w.store(0, 0, 64); err == nil {
		t.Fatal("a linked store was taken before the round that waits")
	}
	if n := w.player(); n != 20 {
		t.Errorf("the player has %d diamonds after a refused store, want 20", n)
	}
	check(os.Remove(block))
	check(w.db.Flush())
	w.want("the disk works again", [3]int{30, 14, 20})

	// One of them cannot be stored at all: none may slip into the next round.
	err := w.db.StoreLinked([]mcdb.LinkedColumn{w.column(chestA, 0)}, []mcdb.LinkedPlayer{{IDs: linkedPlayer, Data: map[string]any{"diamonds": int32(50)}}, {}})
	if err == nil {
		t.Fatal("a player without an ID was stored")
	}
	check(w.db.StoreLevel("helix_test", []byte("x")))
	check(w.db.Flush())
	w.want("one player refused", [3]int{30, 14, 20})

	check(w.store(0, 64, 0))
	w.want("the last move", [3]int{0, 64, 0})
	check(w.db.Close())
}

// TestWaitingPlayerOtherDevice joins again from another device while the disk refuses the
// player's round: the signed-in ID alone must find the waiting data.
func TestWaitingPlayerOtherDevice(t *testing.T) {
	w := &linkedWorld{t: t, reg: newTestRegistry(), dir: t.TempDir()}
	w.db = openTest(t, w.dir, w.reg)
	block := filepath.Join(w.dir, "end")
	if err := blockFolder(block); err != nil {
		t.Fatal(err)
	}
	if err := w.store(1, 2, 3); err == nil {
		t.Fatal("the store worked; the test does not block the disk")
	}
	other := mcdb.PlayerIDs{MsaID: linkedPlayer.MsaID, SelfSignedID: "other device"}
	data, ok, err := w.db.LoadPlayer(other)
	if err != nil || !ok || data["diamonds"] != int32(3) {
		t.Errorf("load from another device: %v, %v, %v", data, ok, err)
	}
	if err := os.Remove(block); err != nil {
		t.Fatal(err)
	}
	if err := w.db.StorePlayer(other, data); err != nil {
		t.Fatal(err)
	}
	if err := w.db.Close(); err != nil {
		t.Fatal(err)
	}
	w.want("after closing", [3]int{1, 2, 3})
}
