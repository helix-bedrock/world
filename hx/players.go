package hx

import (
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/world/dbkey"
	"github.com/helix-bedrock/world/hx/store"
)

// Players are kept under BDS 1.26.60's keys, so conversion is a copy:
// player_<id> lookup records, one per login ID, all pointing at the
// player_server_<uuid> record that holds the player's data (LE NBT). The
// server UUID is random, not a login ID. Same layout as mcdb's.

// PlayerIDs are the IDs a player logs in with.
type PlayerIDs struct {
	// MsaID is the Xbox (Microsoft account) UUID; empty for offline players.
	MsaID string
	// SelfSignedID is the UUID the client signs its own login with.
	SelfSignedID string
}

// lasting are the IDs a player is told apart by: the MSA ID alone where there is one, as the
// other changes with the device.
func (ids PlayerIDs) lasting() PlayerIDs {
	if ids.MsaID != "" {
		return PlayerIDs{MsaID: ids.MsaID}
	}
	return ids
}

// playerLookup is a player_<id> record, fields in the order BDS writes them.
type playerLookup struct {
	MsaID        string `nbt:"MsaId"`
	SelfSignedID string `nbt:"SelfSignedId"`
	ServerID     string `nbt:"ServerId"`
}

// LoadPlayer returns a player's saved data, found through the lookup record
// of either ID (the MSA ID first, as it does not change between devices), and
// false if the player was never saved.
func (v view) LoadPlayer(ids PlayerIDs) (map[string]any, bool, error) {
	look, ok, err := v.playerLookup(ids)
	if !ok || err != nil {
		return nil, ok, err
	}
	b, err := v.get(v.w.players, []byte(look.ServerID), nil)
	if errors.Is(err, store.ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("hx: load player %v: %w", look.ServerID, err)
	}
	return decodePlayer(look, b)
}

// decodePlayer decodes the data record of the player look leads to.
func decodePlayer(look playerLookup, b []byte) (map[string]any, bool, error) {
	var data map[string]any
	if err := nbt.UnmarshalEncoding(b, &data, nbt.LittleEndian); err != nil {
		return nil, false, fmt.Errorf("hx: load player %v: %w", look.ServerID, err)
	}
	return data, true, nil
}

// LoadPlayer returns the player's data as this round will save it, and false when the round
// does not hold the player: for reading a player whose round cannot be committed yet.
func (r *Round) LoadPlayer(ids PlayerIDs) (map[string]any, bool, error) {
	look, ok := r.newPlayers[ids.lasting()]
	if !ok {
		var err error
		if look, ok, err = r.w.playerLookup(ids); !ok || err != nil {
			return nil, false, err
		}
	}
	b, ok := r.b.Value(r.w.players, []byte(look.ServerID))
	if !ok {
		return nil, false, nil
	}
	return decodePlayer(look, b)
}

// PutPlayer saves a player's data in the round, with its lookup records on
// the first save or when its IDs changed.
func (r *Round) PutPlayer(ids PlayerIDs, data map[string]any) error {
	if ids.MsaID == "" && ids.SelfSignedID == "" {
		return errors.New("hx: store player: no ID")
	}
	look, ok := r.newPlayers[ids.lasting()]
	if !ok {
		var err error
		if look, ok, err = r.w.playerLookup(ids); err != nil {
			return err
		}
	}
	if !ok || look.MsaID != ids.MsaID || look.SelfSignedID != ids.SelfSignedID {
		if err := r.putLookup(ids, &look, ok); err != nil {
			return err
		}
	}
	b, err := nbt.MarshalEncoding(data, nbt.LittleEndian)
	if err != nil {
		return fmt.Errorf("hx: store player %v: %w", look.ServerID, err)
	}
	r.b.Put(r.w.players, KindPlayer, []byte(look.ServerID), b)
	return nil
}

// putLookup writes the lookup records of ids, giving a new player a server
// ID. The round remembers it, so two saves of a new player in one round use
// one record.
func (r *Round) putLookup(ids PlayerIDs, look *playerLookup, known bool) error {
	if !known {
		id, err := randomUUID()
		if err != nil {
			return fmt.Errorf("hx: store player: %w", err)
		}
		look.ServerID = dbkey.PlayerServerPrefix + id
	}
	look.MsaID, look.SelfSignedID = ids.MsaID, ids.SelfSignedID
	b, err := nbt.MarshalEncoding(*look, nbt.LittleEndian)
	if err != nil {
		return fmt.Errorf("hx: store player: %w", err)
	}
	for _, id := range [...]string{ids.MsaID, ids.SelfSignedID} {
		if id == "" {
			continue
		}
		// A SelfSignedID is chosen by the client, so a lookup key that
		// already holds another account's record stays with that account.
		prev, ok, err := r.storedLookup(id)
		if err != nil {
			return err
		}
		if ok && prev.MsaID != ids.MsaID {
			continue
		}
		r.b.Put(r.w.players, KindPlayer, []byte(dbkey.PlayerPrefix+id), b)
	}
	if r.newPlayers == nil {
		r.newPlayers = map[PlayerIDs]playerLookup{}
	}
	r.newPlayers[ids.lasting()] = *look
	return nil
}

// playerLookup reads the lookup record of ids: the MSA ID's first, as it does
// not change between devices, then the SelfSignedID's. The SelfSignedID is
// chosen by the client, so a record under it is only used when it is of the
// same account: a login with an MSA ID never takes another account's record
// that carries its SelfSignedID.
func (v view) playerLookup(ids PlayerIDs) (playerLookup, bool, error) {
	if ids.MsaID != "" {
		look, ok, err := v.lookupRecord(ids.MsaID)
		if err != nil {
			return playerLookup{}, false, err
		}
		if ok && (look.MsaID == "" || look.MsaID == ids.MsaID) {
			return look, true, nil
		}
	}
	if ids.SelfSignedID != "" {
		look, ok, err := v.lookupRecord(ids.SelfSignedID)
		if err != nil {
			return playerLookup{}, false, err
		}
		if ok && ids.MsaID != "" && look.MsaID != ids.MsaID {
			return playerLookup{}, false, nil
		}
		return look, ok, nil
	}
	return playerLookup{}, false, nil
}

// lookupRecord reads the player_<id> lookup record, and false if there is none.
func (v view) lookupRecord(id string) (playerLookup, bool, error) {
	b, err := v.get(v.w.players, []byte(dbkey.PlayerPrefix+id), nil)
	if errors.Is(err, store.ErrNotFound) {
		return playerLookup{}, false, nil
	}
	if err != nil {
		return playerLookup{}, false, fmt.Errorf("hx: player lookup %v: %w", id, err)
	}
	return decodeLookup(id, b)
}

// decodeLookup decodes the player_<id> lookup record of id.
func decodeLookup(id string, b []byte) (playerLookup, bool, error) {
	var look playerLookup
	if err := nbt.UnmarshalEncoding(b, &look, nbt.LittleEndian); err != nil {
		return playerLookup{}, false, fmt.Errorf("hx: player lookup %v: %w", id, err)
	}
	if len(look.ServerID) <= len(dbkey.PlayerServerPrefix) {
		return playerLookup{}, false, fmt.Errorf("hx: player lookup %v: bad server ID %q", id, look.ServerID)
	}
	return look, true, nil
}

// storedLookup reads the lookup record of id as this round will save it: the
// round's own write if it has one, else the world's.
func (r *Round) storedLookup(id string) (playerLookup, bool, error) {
	if b, ok := r.b.Value(r.w.players, []byte(dbkey.PlayerPrefix+id)); ok {
		return decodeLookup(id, b)
	}
	return r.w.lookupRecord(id)
}

// PlayerRecord reads a players.hx record by its BDS key into dst[:0], or
// returns ErrNotFound. For the converter and tools.
func (v view) PlayerRecord(key string, dst []byte) ([]byte, error) {
	return v.get(v.w.players, []byte(key), dst)
}

// EachPlayerRecord calls fn for every players.hx key, in key order, until fn
// returns false. The key is valid only during the call.
func (v view) EachPlayerRecord(fn func(key []byte) bool) error {
	return v.rangeKeys(v.w.players, func(key []byte, _ store.Info) bool { return fn(key) })
}

// PutPlayerRecord sets a players.hx record by its BDS key, as BDS stores it.
func (r *Round) PutPlayerRecord(key string, value []byte) {
	r.b.Put(r.w.players, KindPlayer, []byte(key), value)
}

// randomUUID returns a random (version 4) UUID in text form.
func randomUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
