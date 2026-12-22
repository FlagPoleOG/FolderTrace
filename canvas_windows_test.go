//go:build windows

package main

import (
	"bytes"
	"testing"
	"unsafe"
)

// Run these both ways. Plain Wine is kinder than real Windows, so -tags gdiplus_sim makes
// GDI+ behave the way it does there:
//
//	GOOS=windows go test -c -tags gdiplus_sim -o t.exe . && wine t.exe -test.run Canvas

// kept is a bitmap that stays between drawings, the way a window's picture does.
func kept(t *testing.T, w, h int32) (bmp uintptr, pixels func() []byte) {
	t.Helper()
	info := struct {
		size          uint32
		w, h          int32
		planes, bits  uint16
		comp, sizeImg uint32
		x, y          int32
		used, imp     uint32
	}{size: 40, w: w, h: -h, planes: 1, bits: 32}
	var bits uintptr
	bmp = gd("CreateDIBSection", 0, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		t.Fatal("no bitmap")
	}
	t.Cleanup(func() { gd("DeleteObject", bmp) })
	return bmp, func() []byte {
		gd("GdiFlush")
		out := bytes.Clone(unsafe.Slice((*byte)(*(*unsafe.Pointer)(unsafe.Pointer(&bits))), int(w*h*4)))
		for i := 3; i < len(out); i += 4 {
			out[i] = 0
		}
		return out
	}
}

// page draws a page with everything that has gone wrong before: words and boxes before and
// after shapes, a box inside the clip that starts with a shape, and more after it.
func page(c *canvas, n int) {
	ink, ground := uint32(0xF2F5F9), []uint32{0x0D1117, 0x0B3D30, 0x1D5F88}[n%3]
	c.rect(0, 0, 400, 300, ground)
	c.text([]string{"Live", "Settings", "History"}[n%3], 20, 40, semi, 24, ink)
	c.box(20, 60, 360, 40, 8, argb(ink, .2), argb(ink, 1), 1.5)
	c.text("On the box", 30, 85, body, 14, ink)
	c.clip(40, 110, 200, 60, func() {
		c.circle(60, 120, 25, argb(ink, 1))
		c.rect(0, 150, 400, 40, ink)
		c.text("Cut off on the right and at the bottom", 100, 172, body, 20, ink)
	})
	c.line(argb(ink, 1), 2, []pt{{20, 200}, {200, 230 + float64(n*5)}, {380, 200}})
	c.text("Under the line", 200, 260, body, 14, ink, center)
	c.ring(350, 260, 15, 3, argb(ink, 1))
	c.rect(20, 280, 360, 2, ink)
}

func TestCanvasPartialPaintsAddUp(t *testing.T) {
	startGDIPlus()
	loadFonts()
	for _, scale := range []float64{1, 1.5, 1.75, 2} {
		c := &canvas{}
		w, h := int32(400*scale), int32(300*scale)
		whole := func(n int) []byte {
			bmp, pixels := kept(t, w, h)
			c.on(bmp, scale, 300, func() { page(c, n) })
			return pixels()
		}
		bmp, pixels := kept(t, w, h)
		part := func(n int, x, y, w, h float64) {
			c.on(bmp, scale, 300, func() { c.clip(x, y, w, h, func() { page(c, n) }) })
		}
		same := func(when string, n int) {
			t.Helper()
			got, want := pixels(), whole(n)
			for i := 0; i < len(got); i += 4 {
				if !bytes.Equal(got[i:i+4], want[i:i+4]) {
					t.Fatalf("%d%%, %s: pixel %d,%d is %x, want %x", int(scale*100), when, int32(i/4)%w, int32(i/4)/w, got[i:i+3], want[i:i+3])
				}
			}
		}
		part(0, 0, 0, 400, 300)
		same("first paint", 0)
		// Small repaints, the way the moving dot and the graph make them, then another page.
		part(0, 300, 0, 100, 40)
		part(0, 0, 200, 400, 60)
		same("small repaints", 0)
		part(1, 0, 0, 400, 300)
		same("page switch after small repaints", 1)
		part(1, 300, 0, 100, 40)
		part(2, 0, 0, 400, 140) // a repaint in two halves
		part(2, 0, 140, 400, 160)
		same("page switch in two halves", 2)
	}
}

// A drawing in the middle of another, such as a button's, leaves the outer one alone.
func TestCanvasDrawingInsideAnother(t *testing.T) {
	startGDIPlus()
	loadFonts()
	c := &canvas{}
	want, wantPixels := kept(t, 400, 300)
	c.on(want, 1, 300, func() { page(c, 0) })
	got, gotPixels := kept(t, 400, 300)
	other, _ := kept(t, 400, 300)
	c.on(got, 1, 300, func() {
		c.rect(0, 0, 400, 300, 0)
		c.circle(50, 50, 20, argb(0xFFFFFF, 1))
		c.on(other, 1, 300, func() { page(c, 2) })
		page(c, 0)
	})
	if !bytes.Equal(wantPixels(), gotPixels()) {
		t.Error("the outer drawing changed")
	}
}
