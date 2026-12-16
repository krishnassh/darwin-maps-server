// Package tile decodes an Apple Maps vector tile (/md/v1/vtile).
//
// The format is FlatBuffers. The field numbers and the point encoding were read from
// Apple's renderer, mk-csr.js 1.63.1, and can change without notice.
package tile

import (
	"fmt"
	"strings"
)

// Extent is the width and height of a tile in the units of Point.
const Extent = 8192

// Point is a position in a tile, x to the right and y down. Shapes run a little
// outside 0..Extent.
type Point struct{ X, Y int }

// Color is red, green, blue and alpha. A zero alpha means the style has no such colour.
type Color [4]uint8

// Road is a set of lines that are drawn alike: a casing under a fill.
type Road struct {
	Lines                  [][]Point
	Fill, Casing           Color
	FillWidth, CasingWidth float32
}

// Area is a filled shape, such as water or a park, as the triangles Apple draws.
type Area struct {
	Triangles [][3]Point
	Fill      Color
}

// Label is a name. It sits at one point, or for a road or river, along a line.
type Label struct {
	Text        string
	Line        []Point // one point, or more for text that follows a line
	Color, Halo Color
	Size        float32 // relative: about 0.25 for a village, 0.6 for a city
	Weight      uint8   // Apple's class of type: 2 for place names, 3 for water
	Icon        string  // what Apple's icon service draws beside the name, or empty
}

// Shield is the sign with a road's number. Apple draws the whole sign, as a picture.
type Shield struct {
	Text      string
	ID        int64
	Variant   uint8
	SizeGroup uint8
	At        Point
}

// Tile is what a vector tile holds.
type Tile struct {
	Areas   []Area // in drawing order
	Roads   []Road
	Labels  []Label
	Shields []Shield
}

// Field numbers.
const (
	rootResources = 1
	rootStyles    = 2
	rootLines     = 3
	rootAreas     = 5
	rootShields   = 7
	rootLabels    = 8
	rootFeatures  = 10

	resourcesIndices = 0
	resourcesPoints  = 2
	bufferData       = 0

	lineBuffer = 0
	lineOffset = 1
	lineCount  = 2
	lineStyles = 4

	areaPointBuffer = 0
	areaIndexBuffer = 1
	areaFirstPoint  = 2
	areaFirstIndex  = 4
	areaIndexCount  = 5
	areaStyles      = 6

	labelStyles = 2
	labelCurves = 5
	labelPoints = 6
	labelIcon   = 9
	labelText   = 14

	// Attributes of places, looked up by a hash.
	featuresIndex = 0
	featuresList  = 1
	attributeList = 0

	shieldText      = 0
	shieldID        = 1
	shieldAt        = 2
	shieldVariant   = 6
	shieldSizeGroup = 7

	curvesZoom = 0
	curvesList = 1

	refZoom = 0
	refKey  = 1

	styleTable = 1
	styleKey   = 0

	lineStyleFill        = 3
	lineStyleWidth       = 5
	lineStyleCasingWidth = 6
	lineStyleCasing      = 7

	areaStyleFill = 5

	textStyleSize   = 2
	textStyleWeight = 9
	textStyleColor  = 3
	textStyleHalo   = 4
)

// Flags and bias of a packed coordinate.
const (
	flagBit = 0x8000 // on y: jump vertex. On x: end cap, which only matters for drawing.
	bias    = 8191
)

type decoder struct {
	zoom            int
	indices, points [][]byte
	styles          map[int64]table
	attributes      map[int64]string
}

// Decode reads a tile, styled for the given zoom. No data is an empty tile.
func Decode(data []byte, zoom int) (out Tile, err error) {
	if len(data) == 0 {
		return Tile{}, nil
	}
	defer func() {
		if r := recover(); r != nil {
			out, err = Tile{}, fmt.Errorf("decode tile: malformed data: %v", r)
		}
	}()

	top := root(data)
	d := decoder{zoom: zoom, styles: map[int64]table{}}
	if res, ok := top.table(rootResources); ok {
		for _, b := range res.tables(resourcesIndices) {
			d.indices = append(d.indices, b.bytes(bufferData))
		}
		for _, b := range res.tables(resourcesPoints) {
			d.points = append(d.points, b.bytes(bufferData))
		}
	}
	for _, entry := range top.tables(rootStyles) {
		if s, ok := entry.table(styleTable); ok && s.field(styleKey) != 0 {
			d.styles[s.i64(styleKey)] = s
		}
	}

	d.attributes = attributes(top)

	for _, t := range top.tables(rootAreas) {
		if a := d.area(t); a.Fill[3] > 0 {
			out.Areas = append(out.Areas, a)
		}
	}
	for _, t := range top.tables(rootLines) {
		if r := d.road(t); len(r.Lines) > 0 {
			out.Roads = append(out.Roads, r)
		}
	}
	for _, t := range top.tables(rootLabels) {
		if l := d.label(t); l.Text != "" && len(l.Line) > 0 {
			out.Labels = append(out.Labels, l)
		}
	}
	for _, t := range top.tables(rootShields) {
		if s := shield(t); s.Text != "" {
			out.Shields = append(out.Shields, s)
		}
	}
	return out, nil
}

// style returns the style named for the zoom nearest to the decoder's.
func (d decoder) style(refs []table) (table, bool) {
	var key int64
	best := -1
	for _, ref := range refs {
		gap := abs(int(ref.u8(refZoom)) - d.zoom)
		if best < 0 || gap < best {
			best, key = gap, ref.i64(refKey)
		}
	}
	s, ok := d.styles[key]
	return s, ok && best >= 0
}

func (d decoder) road(t table) Road {
	buf := d.points[t.u8(lineBuffer)]
	offset, count := int(t.i64(lineOffset)), t.i32(lineCount)
	r := Road{Lines: lines(buf[4*offset : 4*(offset+count)])}
	if s, ok := d.style(t.tables(lineStyles)); ok {
		r.Fill, r.Casing = color(s, lineStyleFill), color(s, lineStyleCasing)
		r.FillWidth, r.CasingWidth = s.f32(lineStyleWidth), s.f32(lineStyleCasingWidth)
	}
	return r
}

func (d decoder) area(t table) Area {
	var a Area
	s, ok := d.style(t.tables(areaStyles))
	if !ok {
		return a
	}
	a.Fill = color(s, areaStyleFill)

	points := d.points[t.u8(areaPointBuffer)]
	indices := d.indices[t.u8(areaIndexBuffer)]
	first, count := t.i32(areaFirstIndex), t.i32(areaIndexCount)
	base := t.i32(areaFirstPoint)
	for i := first; i+3 <= first+count; i += 3 {
		var tri [3]Point
		for k := range tri {
			p, _ := point(points[4*(base+int(le.Uint16(indices[2*(i+k):]))):])
			tri[k] = p
		}
		a.Triangles = append(a.Triangles, tri)
	}
	return a
}

func (d decoder) label(t table) Label {
	var l Label
	if t.field(labelText) == 0 {
		return l
	}
	l.Text = string(t.bytes(labelText))
	if s, ok := d.style(t.tables(labelStyles)); ok {
		l.Color, l.Halo = color(s, textStyleColor), color(s, textStyleHalo)
		l.Size, l.Weight = s.f32(textStyleSize), s.u8(textStyleWeight)
	}

	l.Icon = d.icon(t)

	// A position is two int16, x to the right and y up.
	at := func(pos int) Point { return position(t.b[pos:]) }
	if n, start := t.vector(labelPoints); n > 0 {
		l.Line = []Point{at(start)}
		return l
	}
	for _, curves := range t.tables(labelCurves) {
		n, start := curves.vector(curvesList)
		if len(l.Line) > 0 && int(curves.u8(curvesZoom)) != d.zoom {
			continue
		}
		l.Line = nil
		for c := range n {
			var p [4]Point
			for k := range p {
				p[k] = at(start + 16*c + 4*k)
			}
			l.Line = append(l.Line, bezier(p)...)
		}
	}
	return l
}

// position reads a label's position, two int16, x to the right and y up.
func position(b []byte) Point {
	return Point{int(int16(le.Uint16(b))), Extent - int(int16(le.Uint16(b[2:])))}
}

// attributes reads the lists of key and value pairs that describe places, by hash, written
// as Apple's icon service takes them: "key:value,key:value".
func attributes(top table) map[int64]string {
	out := map[int64]string{}
	features, ok := top.table(rootFeatures)
	if !ok {
		return out
	}
	lists := features.tables(featuresList)
	n, start := features.vector(featuresIndex)
	for i := range n {
		entry := features.b[start+16*i:] // int64 hash, int16 index
		list := lists[le.Uint16(entry[8:])]
		count, first := list.vector(attributeList)
		var pairs []string
		for k := range count {
			pair := list.b[first+16*k:] // int32 key, int64 value
			pairs = append(pairs, fmt.Sprintf("%d:%d", int32(le.Uint32(pair)), int64(le.Uint64(pair[8:]))))
		}
		out[int64(le.Uint64(entry))] = strings.Join(pairs, ",")
	}
	return out
}

// icon returns the attributes of a label's icon at the zoom nearest to the decoder's.
func (d decoder) icon(t table) string {
	n, start := t.vector(labelIcon)
	out, best := "", -1
	for i := range n {
		ref := t.b[start+16*i:] // uint8 zoom, int64 hash
		if gap := abs(int(ref[0]) - d.zoom); best < 0 || gap < best {
			best, out = gap, d.attributes[int64(le.Uint64(ref[8:]))]
		}
	}
	return out
}

func shield(t table) Shield {
	n, start := t.vector(shieldAt)
	if t.field(shieldText) == 0 || n == 0 {
		return Shield{}
	}
	return Shield{
		Text: string(t.bytes(shieldText)), ID: t.i64(shieldID), At: position(t.b[start:]),
		Variant: t.u8(shieldVariant), SizeGroup: t.u8(shieldSizeGroup),
	}
}

// bezier returns points along a cubic Bézier curve.
func bezier(p [4]Point) []Point {
	const steps = 6
	out := make([]Point, 0, steps+1)
	for i := range steps + 1 {
		t := float64(i) / steps
		u := 1 - t
		w := [4]float64{u * u * u, 3 * u * u * t, 3 * u * t * t, t * t * t}
		var x, y float64
		for k := range p {
			x += w[k] * float64(p[k].X)
			y += w[k] * float64(p[k].Y)
		}
		out = append(out, Point{int(x), int(y)})
	}
	return out
}

// color reads a style's colour, which is a vector of four bytes.
func color(s table, field int) Color {
	var c Color
	if s.field(field) != 0 {
		copy(c[:], s.bytes(field))
	}
	return c
}

// point reads a packed point, two little-endian uint16, and whether it is a jump vertex.
func point(b []byte) (Point, bool) {
	x, y := le.Uint16(b), le.Uint16(b[2:])
	return Point{int(x&^flagBit) - bias, Extent - (int(y&^flagBit) - bias)}, y&flagBit != 0
}

// lines splits packed points into polylines. As in Apple's shader, the segment between
// two jump vertices is not drawn.
func lines(buf []byte) [][]Point {
	var out [][]Point
	var line []Point
	var prevJump bool

	for i := 0; i+4 <= len(buf); i += 4 {
		p, jump := point(buf[i:])
		if jump && prevJump {
			if len(line) > 1 {
				out = append(out, line)
			}
			line = nil
		}
		// Jump vertices repeat their neighbour.
		if len(line) == 0 || line[len(line)-1] != p {
			line = append(line, p)
		}
		prevJump = jump
	}
	if len(line) > 1 {
		out = append(out, line)
	}
	return out
}

func abs(v int) int { return max(v, -v) }
