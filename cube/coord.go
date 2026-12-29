package cube

import "math"

// Coord is the block coordinate a position's coordinate lies in, as the game makes a block
// position from a position: rounded down, then held in its 32-bit block coordinates, where a
// value past them (and NaN) becomes the lowest one, a place no chunk is ever loaded at. So a
// far coordinate never wraps into a chunk near the middle of the world.
func Coord(v float64) int {
	f := math.Floor(v)
	if !(f >= math.MinInt32 && f <= math.MaxInt32) {
		return math.MinInt32
	}
	return int(f)
}

// PosAt is the block a position (x, y, z) is in, each coordinate by Coord.
func PosAt(x, y, z float64) Pos {
	return Pos{Coord(x), Coord(y), Coord(z)}
}
