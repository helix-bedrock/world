package chunk

import (
	"testing"

	"github.com/helix-bedrock/world/cube"
)

// BenchmarkEncodeSubChunk encodes one mixed sub chunk for the network, as each chunk a
// player is sent does for every section.
func BenchmarkEncodeSubChunk(b *testing.B) {
	c := New(newTestRegistry(), cube.Range{-64, 319})
	for x := range uint8(16) {
		for z := range uint8(16) {
			for y := range int16(16) {
				c.SetBlock(x, y, z, 0, uint32(x^z+uint8(y))%40+1) //nolint:gosec // small
			}
		}
	}
	ind := int(c.SubIndex(0))
	b.ReportAllocs()
	for b.Loop() {
		_ = EncodeSubChunk(c, NetworkHashEncoding, ind)
	}
}
