package chunk

import (
	"fmt"
	"log/slog"

	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/world/cube"
	"github.com/helix-bedrock/world/nbtkey"
)

// tickInside reports whether p is in the chunk at pos of a dimension of range r.
func tickInside(p cube.Pos, pos [2]int32, r cube.Range) bool {
	return p[0]>>4 == int(pos[0]) && p[2]>>4 == int(pos[1]) && p[1] >= r[0] && p[1] <= r[1]
}

// DecodeTicks reads a tick queue as BDS stores it (currentTick and tickList), or packed by
// AppendStoredTicks, for the chunk at pos in a dimension of range r. Entries outside the chunk
// are left out. A queue stored with a TickBacklog has it as its last entry. However many ticks a queue holds, all are kept: machines run on such backlogs.
// Problems with single entries are logged on log, not returned.
func DecodeTicks(data []byte, bpe BlockPaletteEncoding, pos [2]int32, r cube.Range, log *slog.Logger) ([]ScheduledBlockUpdate, int64, error) {
	decode, packed := decodeTicksFast, true
	switch {
	case len(data) > 0 && data[0] == packedTicks:
		decode = decodePacked
	case len(data) > 0 && data[0] == backlogTicks:
		decode = decodeBacklog
	default:
		packed = false
	}
	updates, current, outside, err := decode(data, bpe, pos, r, func(err error) {
		log.Error("tick queue: decode block state: " + err.Error())
	})
	switch {
	case err == nil:
		if outside > 0 {
			log.Warn("tick queue: entries left out", "chunk", pos, "outside", outside)
		}
		return updates, int64(current), nil
	case packed:
		return nil, 0, err
	}
	return decodeTicksSlow(data, bpe, pos, r, log)
}

// decodeTicksSlow is DecodeTicks through the general NBT decoder, for queues
// not in the layout decodeTicksFast reads.
func decodeTicksSlow(data []byte, bpe BlockPaletteEncoding, pos [2]int32, r cube.Range, log *slog.Logger) ([]ScheduledBlockUpdate, int64, error) {
	head, err := nbt.DecodeWithout(data, nbt.LittleEndian, func(name string) bool { return name == nbtkey.TickList })
	if err != nil {
		return nil, 0, fmt.Errorf("read nbt: %w", err)
	}
	current, _ := head[nbtkey.CurrentTick].(int32)
	var updates []ScheduledBlockUpdate
	outside := 0
	err = nbt.EachListCompound(data, nbt.LittleEndian, nbtkey.TickList, func(m map[string]any) bool {
		p := tickPos(m)
		if !tickInside(p, pos, r) {
			outside++
			return true
		}
		bl, _ := m[nbtkey.BlockState].(map[string]any)
		block, err := bpe.DecodeBlockState(bl)
		if err != nil {
			log.Error("tick queue: decode block state: " + err.Error())
			return true
		}
		t, _ := m[nbtkey.Time].(int64)
		updates = append(updates, ScheduledBlockUpdate{Pos: p, Block: block, Tick: t})
		return true
	})
	if err != nil {
		return nil, 0, fmt.Errorf("read tick list: %w", err)
	}
	if outside > 0 {
		log.Warn("tick queue: entries left out", "chunk", pos, "outside", outside)
	}
	return updates, int64(current), nil
}

// tickPos reads a tick's x, y and z.
func tickPos(m map[string]any) cube.Pos {
	x, _ := m[nbtkey.X].(int32)
	y, _ := m[nbtkey.Y].(int32)
	z, _ := m[nbtkey.Z].(int32)
	return cube.Pos{int(x), int(y), int(z)}
}
