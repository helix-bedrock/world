package cube

import (
	"math"
	"testing"
)

// TestCoord checks rounding down and the 32-bit limit.
func TestCoord(t *testing.T) {
	for _, c := range []struct {
		in   float64
		want int
	}{
		{0.5, 0}, {-0.5, -1}, {math.MaxInt32, math.MaxInt32}, {math.MinInt32, math.MinInt32},
		{math.MaxInt32 + 1, math.MinInt32}, {math.MinInt32 - 1, math.MinInt32}, {3e38, math.MinInt32}, {math.NaN(), math.MinInt32},
		{math.Inf(1), math.MinInt32}, {68719476741, math.MinInt32}, {-68719476741, math.MinInt32},
		// A float32 position: the largest below 2^31 stays, 2147483647 is held as 2^31.
		{float64(float32(2147483520)), 2147483520}, {float64(float32(2147483647)), math.MinInt32},
	} {
		if got := Coord(c.in); got != c.want {
			t.Errorf("Coord(%v) = %v, want %v", c.in, got, c.want)
		}
	}
	if got := PosAt(1.5, -60, -0.25); got != (Pos{1, -60, -1}) {
		t.Errorf("PosAt = %v", got)
	}
}
