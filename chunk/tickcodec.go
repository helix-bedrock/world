package chunk

import (
	"encoding/binary"
	"errors"
	"slices"

	"github.com/helix-bedrock/protocol/nbt"
	"github.com/helix-bedrock/world/cube"
	"github.com/helix-bedrock/world/nbtkey"
)

// Little-endian NBT tag types used by the tick queue codec.
const (
	tagEnd       = 0
	tagByte      = 1
	tagShort     = 2
	tagInt       = 3
	tagLong      = 4
	tagFloat     = 5
	tagDouble    = 6
	tagByteArray = 7
	tagString    = 8
	tagList      = 9
	tagCompound  = 10
	tagIntArray  = 11
	tagLongArray = 12
)

// maxTickDepth is the deepest nesting the tick queue reader walks before it
// gives the queue to the general NBT decoder, which has its own limit.
const maxTickDepth = 64

// errTickLayout is returned by the tick queue fast path for anything it does
// not read itself; the caller then decodes the queue the general way.
var errTickLayout = errors.New("tick queue: not the usual layout")

// EncodeTicks writes a tick queue as BDS stores it: a root compound with
// currentTick and tickList, each entry holding blockState, time, x, y and z in
// that (sorted) order. The bytes are the same as nbt.MarshalEncoding of a map
// per entry gives, but each distinct block state is encoded once and nothing
// goes through reflection: generated terrain holds thousands of fluid ticks
// per chunk, all of a few states.
func EncodeTicks(bpe BlockPaletteEncoding, tick int32, updates []ScheduledBlockUpdate) ([]byte, error) {
	return AppendTicks(nil, bpe, tick, updates)
}

// AppendTicks is EncodeTicks appending to dst, so a caller that copies the bytes
// away can reuse one buffer.
func AppendTicks(dst []byte, bpe BlockPaletteEncoding, tick int32, updates []ScheduledBlockUpdate) ([]byte, error) {
	updates, err := PlainTicks(updates)
	if err != nil {
		return nil, err
	}
	states := map[uint32][]byte{}
	size := tickQueueFixed
	for _, u := range updates {
		s, ok := states[u.Block]
		if !ok {
			var err error
			if s, err = tickStatePayload(bpe, u.Block); err != nil {
				return nil, err
			}
			states[u.Block] = s
		}
		size += tickEntryFixed + len(s)
	}
	b := appendTickQueueHead(slices.Grow(dst, size), tick, len(updates))
	for _, u := range updates {
		b = appendTickEntry(b, states[u.Block], u.Pos, u.Tick)
	}
	return append(b, tagEnd), nil
}

// appendTickQueueHead appends a queue up to its first entry: its clock and its list of n.
func appendTickQueueHead(b []byte, tick int32, n int) []byte {
	b = append(b, tagCompound, 0, 0)
	b = appendHead(b, tagInt, nbtkey.CurrentTick)
	b = binary.LittleEndian.AppendUint32(b, uint32(tick)) //nolint:gosec // two's complement, as NBT stores it
	b = appendHead(b, tagList, nbtkey.TickList)
	b = append(b, tagCompound)
	return binary.LittleEndian.AppendUint32(b, uint32(n)) //nolint:gosec // a chunk's queue is far below 2^31
}

// appendTickEntry appends a tick at pos due at time, for the block state with that payload.
func appendTickEntry(b, state []byte, pos cube.Pos, time int64) []byte {
	b = appendHead(b, tagCompound, nbtkey.BlockState)
	b = append(b, state...)
	b = appendHead(b, tagLong, nbtkey.Time)
	b = binary.LittleEndian.AppendUint64(b, uint64(time)) //nolint:gosec // two's complement
	b = appendHead(b, tagInt, nbtkey.X)
	b = binary.LittleEndian.AppendUint32(b, uint32(int32(pos[0]))) //nolint:gosec // block coordinates fit in int32
	b = appendHead(b, tagInt, nbtkey.Y)
	b = binary.LittleEndian.AppendUint32(b, uint32(int32(pos[1]))) //nolint:gosec // block coordinates fit in int32
	b = appendHead(b, tagInt, nbtkey.Z)
	b = binary.LittleEndian.AppendUint32(b, uint32(int32(pos[2]))) //nolint:gosec // block coordinates fit in int32
	return append(b, tagEnd)
}

// tickQueueFixed is the length of a queue without its entries.
var tickQueueFixed = 3 + 3 + len(nbtkey.CurrentTick) + 4 + 3 + len(nbtkey.TickList) + 5 + 1

// tickEntryFixed is the length of a tick entry without its block state payload.
var tickEntryFixed = 3 + len(nbtkey.BlockState) + 3 + len(nbtkey.Time) + 8 +
	3*(3+1+4) + 1

// appendHead appends a field's type byte and name.
func appendHead(b []byte, t byte, name string) []byte {
	b = append(b, t)
	b = binary.LittleEndian.AppendUint16(b, uint16(len(name))) //nolint:gosec // field names are short constants
	return append(b, name...)
}

// tickReader reads the tick queue layout EncodeTicks writes (and BDS, whose
// compounds are sorted maps) straight from the bytes. Any surprise is
// errTickLayout, so the caller falls back to the general decoder and the result
// never differs from it.
type tickReader struct {
	b   []byte
	off int
}

// byte reads one byte.
func (r *tickReader) byte() (byte, error) {
	if r.off >= len(r.b) {
		return 0, errTickLayout
	}
	v := r.b[r.off]
	r.off++
	return v, nil
}

// take returns the next n bytes.
func (r *tickReader) take(n int) ([]byte, error) {
	if n < 0 || n > len(r.b)-r.off {
		return nil, errTickLayout
	}
	v := r.b[r.off : r.off+n]
	r.off += n
	return v, nil
}

// int32 reads a little-endian int32.
func (r *tickReader) int32() (int32, error) {
	v, err := r.take(4)
	if err != nil {
		return 0, err
	}
	return int32(binary.LittleEndian.Uint32(v)), nil //nolint:gosec // two's complement
}

// head reads a field's type byte and, unless it is the end tag, its name.
// The name aliases the data.
func (r *tickReader) head() (byte, []byte, error) {
	t, err := r.byte()
	if err != nil || t == tagEnd {
		return t, nil, err
	}
	n, err := r.take(2)
	if err != nil {
		return 0, nil, err
	}
	name, err := r.take(int(binary.LittleEndian.Uint16(n)))
	return t, name, err
}

// skip reads past the payload of a value of type t.
func (r *tickReader) skip(t byte, depth int) error {
	if depth > maxTickDepth {
		return errTickLayout
	}
	var err error
	switch t {
	case tagByte:
		_, err = r.take(1)
	case tagShort:
		_, err = r.take(2)
	case tagInt, tagFloat:
		_, err = r.take(4)
	case tagLong, tagDouble:
		_, err = r.take(8)
	case tagByteArray, tagIntArray, tagLongArray:
		var n int32
		if n, err = r.int32(); err == nil {
			_, err = r.take(int(n) * [...]int{tagByteArray: 1, tagIntArray: 4, tagLongArray: 8}[t])
		}
	case tagString:
		var n []byte
		if n, err = r.take(2); err == nil {
			_, err = r.take(int(binary.LittleEndian.Uint16(n)))
		}
	case tagList:
		var elem byte
		var n int32
		if elem, err = r.byte(); err != nil {
			return err
		}
		if n, err = r.int32(); err != nil || n < 0 {
			return errTickLayout
		}
		for range n {
			if err = r.skip(elem, depth+1); err != nil {
				return err
			}
		}
	case tagCompound:
		for {
			ft, _, herr := r.head()
			if herr != nil {
				return herr
			}
			if ft == tagEnd {
				return nil
			}
			if err = r.skip(ft, depth+1); err != nil {
				return err
			}
		}
	default:
		return errTickLayout
	}
	return err
}

// decodeTicksFast is DecodeTicks for the usual layout: currentTick and a list
// of compounds with an Int x, y and z, a Long time and a Compound blockState.
// Each distinct block state is decoded once. Fields of other names are skipped,
// as the general decoder ignores them; anything else returns errTickLayout.
func decodeTicksFast(data []byte, bpe BlockPaletteEncoding, pos [2]int32, r cube.Range, report func(error)) (updates []ScheduledBlockUpdate, current int32, outside int, err error) {
	rd := &tickReader{b: data}
	if t, _, err := rd.head(); err != nil || t != tagCompound {
		return nil, 0, 0, errTickLayout
	}
	states := map[string]tickState{}
	var state []byte
	listSeen := false
	for {
		t, name, err := rd.head()
		if err != nil {
			return nil, 0, 0, err
		}
		switch {
		case t == tagEnd:
			return updates, current, outside, nil
		case string(name) == nbtkey.CurrentTick:
			if t != tagInt {
				return nil, 0, 0, errTickLayout
			}
			if current, err = rd.int32(); err != nil {
				return nil, 0, 0, err
			}
			continue
		case string(name) != nbtkey.TickList || t != tagList:
			if string(name) == nbtkey.TickList {
				return nil, 0, 0, errTickLayout
			}
			if err := rd.skip(t, 1); err != nil {
				return nil, 0, 0, err
			}
			continue
		}
		if listSeen {
			return nil, 0, 0, errTickLayout
		}
		listSeen = true
		elem, err := rd.byte()
		if err != nil {
			return nil, 0, 0, err
		}
		n, err := rd.int32()
		if err != nil || n < 0 || (n > 0 && elem != tagCompound) {
			return nil, 0, 0, errTickLayout
		}
		if n > 0 {
			updates = make([]ScheduledBlockUpdate, 0, min(int(n), len(data)/tickEntryFixed))
		}
		for range int(n) {
			var x, y, z int32
			var tick int64
			state = state[:0]
			for {
				ft, fname, err := rd.head()
				if err != nil {
					return nil, 0, 0, err
				}
				if ft == tagEnd {
					break
				}
				var v *int32
				switch string(fname) {
				case nbtkey.X:
					v = &x
				case nbtkey.Y:
					v = &y
				case nbtkey.Z:
					v = &z
				case nbtkey.Time:
					if ft != tagLong {
						return nil, 0, 0, errTickLayout
					}
					b, err := rd.take(8)
					if err != nil {
						return nil, 0, 0, err
					}
					tick = int64(binary.LittleEndian.Uint64(b)) //nolint:gosec // two's complement
					continue
				case nbtkey.BlockState:
					if ft != tagCompound {
						return nil, 0, 0, errTickLayout
					}
					start := rd.off
					if err := rd.skip(tagCompound, 1); err != nil {
						return nil, 0, 0, err
					}
					state = data[start:rd.off]
					continue
				default:
					if err := rd.skip(ft, 1); err != nil {
						return nil, 0, 0, err
					}
					continue
				}
				if ft != tagInt {
					return nil, 0, 0, errTickLayout
				}
				if *v, err = rd.int32(); err != nil {
					return nil, 0, 0, err
				}
			}
			p := cube.Pos{int(x), int(y), int(z)}
			if !tickInside(p, pos, r) {
				outside++
				continue
			}
			d, ok := states[string(state)]
			if !ok {
				d = decodeTickState(bpe, state)
				states[string(state)] = d
			}
			if d.err != nil {
				report(d.err)
				continue
			}
			updates = append(updates, ScheduledBlockUpdate{Pos: p, Block: d.block, Tick: tick})
		}
	}
}

// tickState is a decoded blockState of a tick entry: its runtime ID, or why it
// did not decode.
type tickState struct {
	// block is the runtime ID of the state.
	block uint32
	// err is the decode error, logged for every entry holding the state.
	err error
}

// decodeTickState decodes a blockState payload (without its field head; nil
// when the entry had none) as the general decoder would.
func decodeTickState(bpe BlockPaletteEncoding, payload []byte) (d tickState) {
	m := map[string]any{}
	if payload != nil {
		root := make([]byte, 0, 3+len(payload))
		root = append(append(root, tagCompound, 0, 0), payload...)
		if err := nbt.UnmarshalEncoding(root, &m, nbt.LittleEndian); err != nil {
			d.err = err
			return d
		}
	}
	d.block, d.err = bpe.DecodeBlockState(m)
	return d
}
