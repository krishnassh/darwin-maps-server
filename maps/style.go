package maps

import (
	"encoding/json"
	"fmt"
)

// Glyphs are the fonts the style names. Apple's own are not available to MapLibre.
const Glyphs = "https://tiles.openfreemap.org/fonts/{fontstack}/{range}.pbf"

const (
	// Borders and roads have their own tiles at every zoom. Once zoomed to detailZoom those
	// tiles replace the base map's lines, and places of interest appear.
	roadZoom   = 3
	detailZoom = 13
	dotZoom    = 9 // towns lose the dot beside their name
)

// Apple only has base tiles at some zooms (none at 9 or 11), so each band of zooms has its
// own source, stretched until the next one begins.
var bands = []struct {
	id              string
	min, max, until int
}{
	{"far", 1, 8, 10},
	{"mid", 10, 10, 12},
	{"near", 12, 12, 24},
}

// Places too have tiles only at some zooms (none at 5, 8 or 11).
var placeBands = []struct {
	id              string
	min, max, until int
}{
	{"poi4", 4, 4, 6},
	{"poi6", 6, 7, 9},
	{"poi9", 9, 10, 12},
	{"poi", 12, 15, 24},
}

type object = map[string]any

func get(property string) []any { return []any{"get", property} }

// anchors is where a name may go: centred, or clear of its icon if it has one.
func anchors() []any {
	offsets := func(list ...any) []any { return []any{"literal", list} }
	return []any{"case", []any{"has", "icon"},
		offsets("top", []float64{0, 0.8}, "left", []float64{0.9, 0}, "right", []float64{-0.9, 0}, "bottom", []float64{0, -0.9}),
		offsets("center", []float64{0, 0})}
}

// MinZoom is as far out as the style has anything to draw.
const MinZoom = 1

// Style returns a MapLibre style in a tint ("light" or "dark"). Tiles are asked for at
// tiles + "/{kind}/{z}/{x}/{y}.pbf".
func Style(tiles, tint string) ([]byte, error) {
	if !validTint(tint) {
		return nil, fmt.Errorf("unknown tint %q", tint)
	}
	background := "#316756"
	if tint == "light" {
		background = "#f5eddb"
	}

	sources := object{}
	source := func(id, kind string, min, max int) {
		sources[id] = object{
			"type": "vector", "tiles": []string{tiles + "/" + kind + "/{z}/{x}/{y}.pbf"},
			"minzoom": min, "maxzoom": max, "attribution": "Map data © Apple",
		}
	}
	source("road", "road", roadZoom, 15)
	for _, b := range placeBands {
		source(b.id, "poi", b.min, b.max)
	}

	layers := []object{{"id": "background", "type": "background", "paint": object{"background-color": background}}}
	add := func(id, kind, from, sourceLayer string, min, max int, layout, paint object) {
		l := object{"id": id, "type": kind, "source": from, "source-layer": sourceLayer, "paint": paint}
		if layout != nil {
			l["layout"] = layout
		}
		if min > 0 {
			l["minzoom"] = min
		}
		if max < 24 {
			l["maxzoom"] = max
		}
		layers = append(layers, l)
	}
	line := func(from, part string, min, max int) {
		add(from+"-"+part, "line", from, "roads", min, max,
			object{"line-cap": "round", "line-join": "round"},
			// Fainter and finer when zoomed out, so that roads do not cover the land.
			object{
				"line-color": get(part),
				"line-width": []any{"interpolate", []any{"linear"}, []any{"zoom"},
					4, []any{"*", 0.5, get(part + "Width")}, 11, get(part + "Width")},
				"line-opacity": []any{"interpolate", []any{"linear"}, []any{"zoom"}, 4, 0.45, 11, 1},
			})
	}
	text := func(from, sourceLayer, placement string, min, max int) {
		font := func(name string) []any { return []any{"literal", []string{name}} }
		layout := object{
			"text-field":       get("name"),
			"text-font":        []any{"match", get("weight"), 3, font("Noto Sans Italic"), font("Noto Sans Bold")},
			"text-size":        []any{"max", 10, []any{"*", 55, get("size")}},
			"text-max-width":   7,
			"symbol-placement": placement,
		}
		if sourceLayer == "roadnames" {
			layout["text-font"] = []string{"Noto Sans Regular"}
			layout["text-letter-spacing"] = 0.05
		} else {
			// A name with an icon sits under it, or above if there is no room.
			has := []any{"has", "icon"}
			layout["icon-image"] = []any{"step", []any{"zoom"},
				[]any{"case", has, get("icon"), ""},
				dotZoom, []any{"case", []any{"all", has, []any{"!=", get("dot"), 1}}, get("icon"), ""}}
			layout["icon-allow-overlap"] = false
			layout["text-optional"] = true
			layout["icon-size"] = []any{"match", []any{"coalesce", get("dot"), 0}, 1, 0.5, 1}
			layout["text-variable-anchor-offset"] = anchors()
		}
		add(from+"-"+sourceLayer, "symbol", from, sourceLayer, min, max, layout,
			object{"text-color": get("color"), "text-halo-color": get("halo"), "text-halo-width": 1.2})
	}
	// The first band also covers the zooms below it.
	start := func(i int) int {
		if i == 0 {
			return 0
		}
		return bands[i].min
	}

	for i, b := range bands {
		source(b.id, "standard", b.min, b.max)
		add(b.id+"-areas", "fill", b.id, "areas", start(i), b.until,
			object{"fill-sort-key": get("order")},
			object{"fill-color": get("fill"), "fill-antialias": false})
	}
	for i, b := range bands {
		for _, part := range []string{"casing", "fill"} {
			line(b.id, part, start(i), min(b.until, detailZoom))
		}
	}
	line("road", "casing", roadZoom, 24)
	line("road", "fill", roadZoom, 24)
	for i, b := range bands {
		text(b.id, "roadnames", "line-center", start(i), min(b.until, detailZoom))
	}
	text("road", "roadnames", "line-center", 0, 24)
	// Names of places are placed first, then these signs, then names of roads.
	add("road-shields", "symbol", "road", "shields", 6, 24,
		object{"icon-image": get("icon"), "icon-padding": 30}, object{})
	for _, b := range placeBands {
		text(b.id, "places", "point", b.min, b.until)
	}
	text("road", "places", "point", 0, 24)
	for i, b := range bands {
		text(b.id, "places", "point", start(i), b.until)
	}

	return json.Marshal(object{"version": 8, "glyphs": Glyphs, "sources": sources, "layers": layers})
}
