package icon

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"testing"
)

func TestPNGDecodes(t *testing.T) {
	for _, on := range []bool{true, false} {
		img, err := png.Decode(bytes.NewReader(PNG(on)))
		if err != nil || img.Bounds().Dx() != size {
			t.Fatalf("on=%v: %v %v", on, img, err)
		}
	}
	if bytes.Equal(PNG(true), PNG(false)) {
		t.Fatal("on and off icons are identical")
	}
}

// Every directory entry of the .ico must point at a complete bitmap, or Windows (and the Inno Setup
// compiler, which uses this file as the installer's icon) rejects it.
func TestICOLayout(t *testing.T) {
	b := ICO(true)
	if binary.LittleEndian.Uint16(b[2:]) != 1 || int(binary.LittleEndian.Uint16(b[4:])) != len(icoSizes) {
		t.Fatal("bad ICONDIR")
	}
	for i, n := range icoSizes {
		e := b[6+16*i:]
		size, off := int(binary.LittleEndian.Uint32(e[8:])), int(binary.LittleEndian.Uint32(e[12:]))
		if int(e[0]) != n || off+size > len(b) {
			t.Fatalf("entry %d: width %d offset %d size %d of %d", i, e[0], off, size, len(b))
		}
		want := 40 + 4*n*n + (n+31)/32*4*n
		if size != want {
			t.Fatalf("entry %d is %d bytes, want %d", i, size, want)
		}
	}
}
