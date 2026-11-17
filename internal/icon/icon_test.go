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

func TestStatesDiffer(t *testing.T) {
	off, on, paused := RenderState(Off, 64), RenderState(On, 64), RenderState(Paused, 64)
	if bytes.Equal(off.Pix, on.Pix) || bytes.Equal(off.Pix, paused.Pix) || bytes.Equal(on.Pix, paused.Pix) {
		t.Fatal("tray states must look different")
	}
	// the badge sits bottom-right and is amber
	c := paused.NRGBAAt(49, 49)
	if !(c.R > 200 && c.G > 120 && c.B < 80) {
		t.Fatalf("badge pixel not amber: %v", c)
	}
	for _, st := range []State{Off, On, Paused} {
		if _, err := png.Decode(bytes.NewReader(PNGState(st))); err != nil {
			t.Fatal(err)
		}
		if len(ICOState(st)) < 100 {
			t.Fatal("ico too small")
		}
	}
}
