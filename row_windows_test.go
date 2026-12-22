//go:build windows

package main

import (
	"bytes"
	"testing"
	"time"
	"unsafe"
)

// picture draws onto a fresh w by h bitmap and returns its pixels. l and t are where its
// corner is in the coordinates draw uses, the way a list paints through a buffer.
func picture(t *testing.T, l, top, w, h int32, draw func(dc uintptr)) []byte {
	t.Helper()
	dc := gd("CreateCompatibleDC", 0)
	info := struct {
		size          uint32
		w, h          int32
		planes, bits  uint16
		comp, sizeImg uint32
		x, y          int32
		used, imp     uint32
	}{size: 40, w: w, h: -h, planes: 1, bits: 32}
	var bits uintptr
	bmp := gd("CreateDIBSection", dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		t.Fatal("no bitmap")
	}
	old := gd("SelectObject", dc, bmp)
	gd("SetViewportOrgEx", dc, uintptr(-l), uintptr(-top), 0)
	draw(dc)
	gd("GdiFlush")
	out := bytes.Clone(unsafe.Slice((*byte)(ptr(bits)), int(w*h*4)))
	gd("SelectObject", dc, old)
	gd("DeleteObject", bmp)
	gd("DeleteDC", dc)
	return out
}

// A row has to look the same wherever the list's buffer starts, and when Windows asks
// for only a part of it.
func TestRowIsTheSameThroughAnyBuffer(t *testing.T) {
	startGDIPlus()
	loadFonts()
	now := time.Now()
	f := &Folder{Rel: `Local\Discovery`, Path: `C:\x\Local\Discovery`, Owner: "The Finals", Identified: true,
		Verdict: VerdictLeftover, Size: 568 << 20, Newest: now.AddDate(0, 0, -56)}
	for _, scale := range []int32{96, 144, 168, 192} {
		for _, picked := range []string{"", f.Rel} {
			u := &winUI{dpi: scale, view: []*Folder{f, f}, now: now, biggest: f.Size, selPath: picked,
				checked: map[string]bool{}, theme: darkTheme}
			u.cols = [6]float64{colPick: 44, colOwner: 300, colSize: 104, colChanged: 116, colStatus: 166}
			w, h := u.S(730), u.S(rowH)
			head := u.S(headH)
			r := winRect{0, head + h, w, head + 2*h} // the second row, under the headings
			draw := func(dc uintptr) {
				u.c.onto(dc, r, float64(u.dpi)/96, func(w, h float64) { u.paintRow(&u.c, 1, w, h) })
			}
			whole := picture(t, r.l, r.t, w, h, draw)
			shades := map[[3]byte]bool{}
			for i := 0; i < len(whole); i += 4 {
				shades[[3]byte(whole[i:])] = true
			}
			if len(shades) < 20 {
				t.Fatal("the row came out empty")
			}
			for _, b := range []winRect{
				{0, head, w, head + 2*h},                      // everything under the headings
				{u.S(44), r.t, w, r.b},                        // from the second column on
				{u.S(564), r.t, w, r.b},                       // the last column only
				{u.S(100), r.t + u.S(10), u.S(400), r.b + 40}, // a piece of the middle
			} {
				got := picture(t, b.l, b.t, b.w(), b.h(), draw)
				for y := max(r.t, b.t); y < min(r.b, b.b); y++ {
					for x := b.l; x < b.r; x++ {
						i, j := ((y-r.t)*w+x)*4, ((y-b.t)*b.w()+x-b.l)*4
						if !bytes.Equal(whole[i:i+3], got[j:j+3]) {
							t.Fatalf("%d%%, picked %q, buffer %v: pixel %d,%d differs", scale*100/96, picked, b, x, y)
						}
					}
				}
			}
		}
	}
}
