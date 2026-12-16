package mvt

import (
	"bytes"
	"testing"

	"github.com/krishnassh/darwin-maps-server/tile"
)

// The example line from the specification: (2,2) (2,10) (10,10).
func TestGeometry(t *testing.T) {
	got := geometry([][]tile.Point{{{X: 2, Y: 2}, {X: 2, Y: 10}, {X: 10, Y: 10}}})
	want := []byte{9, 4, 4, 18, 0, 16, 16, 0}
	if !bytes.Equal(got, want) {
		t.Fatalf("geometry = %v, want %v", got, want)
	}
}
