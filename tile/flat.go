package tile

import (
	"encoding/binary"
	"math"
)

// table is one FlatBuffers table. Reads outside the buffer panic; Decode recovers.
type table struct {
	b   []byte
	pos int
}

var le = binary.LittleEndian

func root(b []byte) table { return table{b, int(le.Uint32(b))} }

// field returns the position of field i, or 0 if it is absent.
func (t table) field(i int) int {
	vtable := t.pos - int(int32(le.Uint32(t.b[t.pos:])))
	slot := 4 + 2*i
	if slot >= int(le.Uint16(t.b[vtable:])) {
		return 0
	}
	if off := int(le.Uint16(t.b[vtable+slot:])); off != 0 {
		return t.pos + off
	}
	return 0
}

func (t table) follow(pos int) int { return pos + int(le.Uint32(t.b[pos:])) }

func (t table) u8(i int) uint8 {
	if p := t.field(i); p != 0 {
		return t.b[p]
	}
	return 0
}

func (t table) i32(i int) int {
	if p := t.field(i); p != 0 {
		return int(int32(le.Uint32(t.b[p:])))
	}
	return 0
}

func (t table) i64(i int) int64 {
	if p := t.field(i); p != 0 {
		return int64(le.Uint64(t.b[p:]))
	}
	return 0
}

func (t table) f32(i int) float32 {
	if p := t.field(i); p != 0 {
		return math.Float32frombits(le.Uint32(t.b[p:]))
	}
	return 0
}

func (t table) table(i int) (table, bool) {
	p := t.field(i)
	if p == 0 {
		return table{}, false
	}
	return table{t.b, t.follow(p)}, true
}

// vector returns the element count of field i and the position of its first element.
func (t table) vector(i int) (n, start int) {
	p := t.field(i)
	if p == 0 {
		return 0, 0
	}
	v := t.follow(p)
	return int(le.Uint32(t.b[v:])), v + 4
}

func (t table) bytes(i int) []byte {
	n, start := t.vector(i)
	return t.b[start : start+n]
}

func (t table) tables(i int) []table {
	n, start := t.vector(i)
	out := make([]table, n)
	for k := range out {
		out[k] = table{t.b, t.follow(start + 4*k)}
	}
	return out
}
