// Package icon draws the NetFuse tray icon and the .ico used by the installer and shortcuts.
package icon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
)

// size is the tray icon's edge in pixels. The artwork is vector-like, so any size renders cleanly.
const size = 64

// icoSizes are the sizes packed into the .ico, so Windows picks a sharp one for the taskbar, the
// Start menu, the desktop and the installer.
var icoSizes = []int{16, 32, 48, 64}

type rgb struct{ r, g, b float64 }

func mix(a, b rgb, t float64) rgb {
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

// The logo (docs/logo.svg) lives in a 512x512 box: three links on the left fuse into one beam that
// ends in an arrow. These are its coordinates.
var (
	dotsY = [3]float64{138, 256, 374}
	// cubic curves from each outer link into the centre line
	curveTop    = [4][2]float64{{190, 138}, {262, 138}, {262, 256}, {334, 256}}
	curveBottom = [4][2]float64{{190, 374}, {262, 374}, {262, 256}, {334, 256}}
	arrow       = [3][2]float64{{330, 196}, {430, 256}, {330, 316}}
)

func bezier(c [4][2]float64, t float64) (x, y float64) {
	u := 1 - t
	x = u*u*u*c[0][0] + 3*u*u*t*c[1][0] + 3*u*t*t*c[2][0] + t*t*t*c[3][0]
	y = u*u*u*c[0][1] + 3*u*u*t*c[1][1] + 3*u*t*t*c[2][1] + t*t*t*c[3][1]
	return
}

// segments is every stroke of the logo as straight pieces: flattened curves plus the straight runs.
var segments = func() [][4]float64 {
	segs := [][4]float64{
		{96, 138, 190, 138},
		{96, 256, 334, 256},
		{96, 374, 190, 374},
	}
	for _, c := range [][4][2]float64{curveTop, curveBottom} {
		px, py := c[0][0], c[0][1]
		for i := 1; i <= 24; i++ {
			x, y := bezier(c, float64(i)/24)
			segs = append(segs, [4]float64{px, py, x, y})
			px, py = x, y
		}
	}
	return segs
}()

// State is what the tray icon shows: merging, switched off, or paused by itself (waiting for a second
// connection), which is the grey logo with an amber pause badge.
type State int

const (
	Off State = iota
	On
	Paused
)

// Render draws the logo at n x n pixels. on is the colour version (system-wide mode on), off a grey one.
func Render(on bool, n int) *image.NRGBA {
	if on {
		return RenderState(On, n)
	}
	return RenderState(Off, n)
}

// RenderState draws the logo for one tray state at n x n pixels.
func RenderState(st State, n int) *image.NRGBA {
	bgA, bgB := rgb{15, 23, 42}, rgb{30, 58, 138}
	lineA, lineB := rgb{34, 211, 238}, rgb{163, 230, 53}
	if st != On {
		bgA, bgB = rgb{63, 63, 70}, rgb{82, 82, 91}
		lineA, lineB = rgb{212, 212, 216}, rgb{244, 244, 245}
	}
	s := float64(n) / 512
	// Thin strokes vanish at 16 px, so never let them get narrower than about one pixel.
	half := math.Max(15*s, 0.55) / s // half stroke width, in logo units
	dotR := math.Max(26*s, 1.1) / s
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			// back to logo units; one pixel is 1/s units, which is the anti-aliasing width
			px, py := (float64(x)+0.5)/s, (float64(y)+0.5)/s
			aa := 1 / s
			bgCov := clamp01(roundRectCover(px, py, 512, 112, aa))
			if bgCov == 0 {
				continue
			}
			col := mix(bgA, bgB, (px+py)/1024)
			t := clamp01((px - 96) / 238)
			beam := mix(lineA, lineB, t)
			cov := 0.0
			for _, sg := range segments {
				cov = math.Max(cov, clamp01((half-distToSeg(px, py, sg[0], sg[1], sg[2], sg[3]))/aa+0.5))
			}
			col = mix(col, beam, cov)
			dot := 0.0
			for _, dy := range dotsY {
				dot = math.Max(dot, clamp01((dotR-math.Hypot(px-96, py-dy))/aa+0.5))
			}
			col = mix(col, lineA, dot)
			col = mix(col, lineB, clamp01(triCover(px, py, aa)))
			if st == Paused {
				// amber badge in the bottom-right corner with two white pause bars
				const cx, cy, r = 392.0, 392.0, 112.0
				ring := clamp01((r+14-math.Hypot(px-cx, py-cy))/aa + 0.5) // dark rim so it stands out
				col = mix(col, rgb{15, 23, 42}, ring)
				col = mix(col, rgb{245, 158, 11}, clamp01((r-math.Hypot(px-cx, py-cy))/aa+0.5))
				bars := 0.0
				for _, bx := range [2]float64{cx - 38, cx + 14} {
					bars = math.Max(bars, boxCover(px, py, bx, cy-48, bx+24, cy+48, aa))
				}
				col = mix(col, rgb{255, 255, 255}, bars)
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(col.r + 0.5), uint8(col.g + 0.5), uint8(col.b + 0.5), uint8(bgCov*255 + 0.5)})
		}
	}
	return img
}

// PNG is the tray icon as a PNG.
func PNG(on bool) []byte {
	if on {
		return PNGState(On)
	}
	return PNGState(Off)
}

// PNGState is the tray icon of one state as a PNG.
func PNGState(st State) []byte {
	var b bytes.Buffer
	png.Encode(&b, RenderState(st, size))
	return b.Bytes()
}

// ICO packs the logo at several sizes into an .ico. The entries are plain bitmaps (not PNG-compressed),
// the form every Windows tool, including the Inno Setup compiler, accepts as an icon file.
func ICO(on bool) []byte {
	if on {
		return ICOState(On)
	}
	return ICOState(Off)
}

// ICOState is ICO for one tray state.
func ICOState(st State) []byte {
	entries := make([][]byte, len(icoSizes))
	for i, n := range icoSizes {
		entries[i] = dib(RenderState(st, n), n)
	}
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, [3]uint16{0, 1, uint16(len(icoSizes))}) // reserved, type=icon, count
	offset := 6 + 16*len(icoSizes)
	for i, n := range icoSizes {
		ico.Write([]byte{byte(n), byte(n), 0, 0})                 // width, height, colours, reserved
		binary.Write(&ico, binary.LittleEndian, [2]uint16{1, 32}) // planes, bits per pixel
		binary.Write(&ico, binary.LittleEndian, uint32(len(entries[i])))
		binary.Write(&ico, binary.LittleEndian, uint32(offset))
		offset += len(entries[i])
	}
	for _, e := range entries {
		ico.Write(e)
	}
	return ico.Bytes()
}

// dib is one .ico image: a BITMAPINFOHEADER, the pixels as bottom-up BGRA, and an all-zero AND mask
// (the alpha channel does the transparency).
func dib(img *image.NRGBA, n int) []byte {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, struct {
		Size                 uint32
		Width, Height        int32
		Planes, Bits         uint16
		Compression, ImgSize uint32
		XPPM, YPPM           int32
		Used, Important      uint32
	}{Size: 40, Width: int32(n), Height: int32(2 * n), Planes: 1, Bits: 32})
	for y := n - 1; y >= 0; y-- {
		for x := 0; x < n; x++ {
			c := img.NRGBAAt(x, y)
			b.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	b.Write(make([]byte, ((n+31)/32*4)*n))
	return b.Bytes()
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

func distToSeg(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := clamp01(((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy))
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

// roundRectCover is how much of the pixel at (px, py) lies inside a w x w rounded square of radius r.
func roundRectCover(px, py, w, r, aa float64) float64 {
	qx, qy := math.Abs(px-w/2)-(w/2-r), math.Abs(py-w/2)-(w/2-r)
	d := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
	return clamp01(0.5 - d/aa)
}

// triCover is how much of the pixel lies inside the arrow head.
func triCover(px, py, aa float64) float64 {
	d := math.Inf(-1) // signed distance to the triangle: negative inside
	for i := 0; i < 3; i++ {
		a, b := arrow[i], arrow[(i+1)%3]
		ex, ey := b[0]-a[0], b[1]-a[1]
		l := math.Hypot(ex, ey)
		// the points are listed clockwise, so the outward normal is (ey, -ex)
		d = math.Max(d, ((px-a[0])*ey-(py-a[1])*ex)/l)
	}
	return clamp01(0.5 - d/aa)
}

// boxCover is how much of the pixel lies inside the rectangle (x0,y0)-(x1,y1).
func boxCover(px, py, x0, y0, x1, y1, aa float64) float64 {
	dx := math.Max(math.Max(x0-px, px-x1), 0)
	dy := math.Max(math.Max(y0-py, py-y1), 0)
	inside := math.Min(math.Min(px-x0, x1-px), math.Min(py-y0, y1-py))
	d := math.Hypot(dx, dy)
	if d == 0 {
		d = -inside
	}
	return clamp01(0.5 - d/aa)
}
