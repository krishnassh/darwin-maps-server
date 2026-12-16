package tile

import (
	"reflect"
	"testing"
)

func TestLines(t *testing.T) {
	pt := func(x, y int, jump bool) []byte {
		ux, uy := uint16(x+bias), uint16(Extent-y+bias)
		if jump {
			uy |= flagBit
		}
		return le.AppendUint16(le.AppendUint16(nil, ux), uy)
	}
	var buf []byte
	for _, p := range [][]byte{
		pt(0, 0, false), pt(10, 0, false), pt(10, 0, true),
		pt(500, 500, true), pt(500, 500, false), pt(600, 500, false),
	} {
		buf = append(buf, p...)
	}

	want := [][]Point{{{0, 0}, {10, 0}}, {{500, 500}, {600, 500}}}
	if got := lines(buf); !reflect.DeepEqual(got, want) {
		t.Fatalf("lines = %v, want %v", got, want)
	}
}

func TestDecodeMalformed(t *testing.T) {
	for _, data := range [][]byte{{1}, {1, 2}, {200, 0, 0, 0, 1}} {
		if _, err := Decode(data, 13); err == nil {
			t.Errorf("Decode(%v): no error", data)
		}
	}
}

func TestDecodeEmpty(t *testing.T) {
	got, err := Decode(nil, 13)
	if err != nil || !reflect.DeepEqual(got, Tile{}) {
		t.Fatalf("Decode(nil) = %v, %v", got, err)
	}
}
