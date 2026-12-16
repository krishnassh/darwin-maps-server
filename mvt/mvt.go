// Package mvt writes a tile as a Mapbox Vector Tile (version 2), which MapLibre reads.
package mvt

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"

	"github.com/krishnassh/darwin-maps-server/tile"
)

// ImageNames: an "icon" property is PlaceImage followed by a place's attributes, or
// ShieldImage followed by "id/variant/sizeGroup/text".
const (
	PlaceImage  = "poi/"
	ShieldImage = "shield/"
)

// dot is 1 for the mark beside a town or city (its category, attribute 6, is 3 or 411),
// which is only drawn when zoomed out.
func dot(attributes string) float32 {
	list := "," + attributes + ","
	if strings.Contains(list, ",6:3,") || strings.Contains(list, ",6:411,") {
		return 1
	}
	return 0
}

// Geometry types.
const (
	point      = 1
	lineString = 2
	polygon    = 3
)

// Encode returns the layers "areas", "roads", "places" (names at a point), "roadnames"
// (names along a line) and "shields". Icons and shields name images; see ImageNames.
func Encode(t tile.Tile) []byte {
	areas, roads := newLayer("areas"), newLayer("roads")
	places, names := newLayer("places"), newLayer("roadnames")
	shields := newLayer("shields")

	for i, a := range t.Areas {
		areas.add(polygon, triangles(a.Triangles), "fill", a.Fill, "order", float32(i))
	}
	for _, r := range t.Roads {
		roads.add(lineString, geometry(r.Lines),
			"fill", r.Fill, "casing", r.Casing,
			"fillWidth", r.FillWidth, "casingWidth", r.CasingWidth)
	}
	for _, l := range t.Labels {
		layer, kind, shape := places, point, position(l.Line[0])
		if len(l.Line) > 1 {
			layer, kind, shape = names, lineString, geometry([][]tile.Point{l.Line})
		}
		properties := []any{"name", l.Text, "color", l.Color, "halo", l.Halo,
			"size", l.Size, "weight", float32(l.Weight)}
		if l.Icon != "" && kind == point {
			properties = append(properties, "icon", PlaceImage+l.Icon, "dot", dot(l.Icon))
		}
		layer.add(kind, shape, properties...)
	}
	for _, s := range t.Shields {
		shields.add(point, position(s.At), "icon",
			fmt.Sprintf("%s%d/%d/%d/%s", ShieldImage, s.ID, s.Variant, s.SizeGroup, s.Text))
	}

	var out []byte
	for _, l := range []*layer{areas, roads, places, names, shields} {
		out = l.appendTo(out)
	}
	return out
}

// layer collects features and the keys and values they share.
type layer struct {
	name                   string
	features, keys, values []byte
	keyIndex, valueIndex   map[string]uint64
}

func newLayer(name string) *layer {
	return &layer{name: name, keyIndex: map[string]uint64{}, valueIndex: map[string]uint64{}}
}

// add appends a feature. Properties are name and value pairs.
func (l *layer) add(kind int, shape []byte, properties ...any) {
	if len(shape) == 0 {
		return
	}
	var tags []byte
	for i := 0; i < len(properties); i += 2 {
		key := properties[i].(string)
		k := intern(&l.keys, l.keyIndex, 3, []byte(key))
		v := intern(&l.values, l.valueIndex, 4, value(properties[i+1]))
		tags = binary.AppendUvarint(binary.AppendUvarint(tags, k), v)
	}
	f := field(nil, 2, tags)
	f = append(f, 3<<3, byte(kind))
	l.features = field(l.features, 2, field(f, 4, shape))
}

func (l *layer) appendTo(dst []byte) []byte {
	if len(l.features) == 0 {
		return dst
	}
	b := field(nil, 1, []byte(l.name))
	b = append(append(append(b, l.features...), l.keys...), l.values...)
	b = binary.AppendUvarint(append(b, 5<<3), tile.Extent)
	b = append(b, 15<<3, 2) // version
	return field(dst, 3, b)
}

// intern returns the index of data in a list, adding it if it is new.
func intern(list *[]byte, index map[string]uint64, number int, data []byte) uint64 {
	i, ok := index[string(data)]
	if !ok {
		i = uint64(len(index))
		index[string(data)] = i
		*list = field(*list, number, data)
	}
	return i
}

// value encodes a Value message.
func value(v any) []byte {
	switch v := v.(type) {
	case string:
		return field(nil, 1, []byte(v))
	case float32:
		return binary.LittleEndian.AppendUint32([]byte{2<<3 | 5}, math.Float32bits(v))
	case tile.Color:
		s := fmt.Sprintf("rgba(%d,%d,%d,%.3f)", v[0], v[1], v[2], float64(v[3])/255)
		return value(s)
	}
	panic(fmt.Sprintf("mvt: unsupported value %T", v))
}

// writer builds geometry: commands with zigzag deltas from the last position.
type writer struct {
	out  []byte
	last tile.Point
}

const (
	moveTo    = 1
	lineTo    = 2
	closePath = 7
)

func (w *writer) command(id, count int) {
	w.out = binary.AppendUvarint(w.out, uint64(count<<3|id))
}

func (w *writer) to(p tile.Point) {
	w.out = binary.AppendVarint(w.out, int64(p.X-w.last.X))
	w.out = binary.AppendVarint(w.out, int64(p.Y-w.last.Y))
	w.last = p
}

func (w *writer) line(points []tile.Point) {
	w.command(moveTo, 1)
	w.to(points[0])
	w.command(lineTo, len(points)-1)
	for _, p := range points[1:] {
		w.to(p)
	}
}

func position(p tile.Point) []byte {
	var w writer
	w.command(moveTo, 1)
	w.to(p)
	return w.out
}

func geometry(lines [][]tile.Point) []byte {
	var w writer
	for _, l := range lines {
		w.line(l)
	}
	return w.out
}

// triangles writes each triangle as an outer ring, which has a positive area.
func triangles(list [][3]tile.Point) []byte {
	var w writer
	for _, t := range list {
		a, b, c := t[0], t[1], t[2]
		area := (b.X-a.X)*(c.Y-a.Y) - (c.X-a.X)*(b.Y-a.Y)
		if area == 0 {
			continue
		}
		if area < 0 {
			b, c = c, b
		}
		w.line([]tile.Point{a, b, c})
		w.command(closePath, 1)
	}
	return w.out
}

// field appends a length-delimited protobuf field.
func field(dst []byte, number int, data []byte) []byte {
	dst = binary.AppendUvarint(dst, uint64(number<<3|2))
	dst = binary.AppendUvarint(dst, uint64(len(data)))
	return append(dst, data...)
}
