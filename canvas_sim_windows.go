//go:build windows && gdiplus_sim

package main

import "unsafe"

// Wine's GDI+ leaves a device context the way it found it. The real one doesn't, and that
// has put words in the wrong place and left old pages on the screen while everything looked
// right under Wine. With -tags gdiplus_sim the canvas does what real Windows does:
//
//   - It never draws outside the clip the context had when drawing began.
//   - At its first shape it saves the context, and puts the origin and the clip back to none.
//   - It only restores the context when drawing ends, by the number it saved it under.

var sim struct {
	saved uintptr
	had   [4]int32
}

func simBegin(c *canvas) {
	sim.saved = 0
	gd("GetClipBox", c.dc, uintptr(unsafe.Pointer(&sim.had)))
	b := simClip(c, [4]int32{-30000, -30000, 30000, 30000})
	gp("SetClipRect", c.g, f32(float64(b[0])), f32(float64(b[1])), f32(float64(b[2]-b[0])), f32(float64(b[3]-b[1])), 0)
}

func simShape(c *canvas) {
	if sim.saved == 0 && c.dc != 0 {
		sim.saved = gd("SaveDC", c.dc)
		gd("SetViewportOrgEx", c.dc, 0, 0, 0)
		gd("SelectClipRgn", c.dc, 0)
	}
}

func simEnd(c *canvas) {
	if sim.saved != 0 {
		gd("RestoreDC", c.dc, sim.saved)
	}
}

func simClip(_ *canvas, b [4]int32) [4]int32 { return crossed(b, sim.had) }
