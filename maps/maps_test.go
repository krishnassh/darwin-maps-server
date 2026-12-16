package maps

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestStyle(t *testing.T) {
	for _, tint := range []string{"light", "dark"} {
		data, err := Style("https://maps.test/tiles", tint)
		if err != nil {
			t.Fatal(err)
		}
		var style struct {
			Sources map[string]struct{ Tiles []string }
			Layers  []struct{ ID, Source string }
		}
		if err := json.Unmarshal(data, &style); err != nil {
			t.Fatal(err)
		}
		if strings.ContainsRune(string(data), '\n') {
			t.Error("style is not on one line")
		}
		seen := map[string]bool{}
		for _, l := range style.Layers {
			if seen[l.ID] {
				t.Errorf("layer %s appears twice", l.ID)
			}
			seen[l.ID] = true
			if _, ok := style.Sources[l.Source]; l.Source != "" && !ok {
				t.Errorf("layer %s has no source %q", l.ID, l.Source)
			}
		}
		if got := style.Sources["road"].Tiles[0]; got != "https://maps.test/tiles/road/{z}/{x}/{y}.pbf" {
			t.Errorf("road tiles at %s", got)
		}
	}
	if _, err := Style("x", "sepia"); err == nil {
		t.Error("no error for an unknown tint")
	}
}

func TestBadAddress(t *testing.T) {
	m := New()
	for _, c := range []struct {
		tint, kind string
		z, x, y    int
	}{{"sepia", "road", 1, 0, 0}, {"dark", "x", 1, 0, 0}, {"dark", "road", 1, 2, 0}, {"dark", "road", 23, 0, 0}} {
		if _, err := m.Tile(context.Background(), c.tint, c.kind, c.z, c.x, c.y); !errors.Is(err, ErrAddress) {
			t.Errorf("%v: %v", c, err)
		}
	}
}

func TestSatelliteStyle(t *testing.T) {
	data, err := SatelliteStyle("https://maps.test/raster")
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://maps.test/raster/imagery/{z}/{x}/{y}"; !strings.Contains(string(data), want) {
		t.Errorf("no %s in %s", want, data)
	}
	if _, err := New().Raster(context.Background(), "x", 1, 0, 0); !errors.Is(err, ErrAddress) {
		t.Errorf("unknown kind: %v", err)
	}
}
