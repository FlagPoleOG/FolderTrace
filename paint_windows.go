package main

import (
	"fmt"
	"math"
	"strings"
	"unsafe"
)

// Everything the window draws. Places are in 100% pixels, and the canvas scales them.

const (
	edge  = 24.0 // the margin around everything
	rowH  = 54   // a list row
	headH = 30.0 // the strip of column names
	btnH  = 34.0
	mapY  = 140.0
)

func (u *winUI) invalidateAll() {
	_, _, _ = procInvalidateRect.Call(u.hwnd, 0, 0)
}

func (u *winUI) invalidateBox(x, y, w, h float64) {
	s := float64(u.dpi) / 96
	r := winRect{int32(x * s), int32(y * s), int32((x+w)*s) + 1, int32((y+h)*s) + 1}
	_, _, _ = procInvalidateRect.Call(u.hwnd, uintptr(unsafe.Pointer(&r)), 0)
}

func (u *winUI) invalidateField() { u.invalidateBox(0, 0, u.w, u.fieldH) }

// measuring gets the canvas ready to measure text outside a repaint.
func (u *winUI) measuring() *canvas {
	if u.measureDC == 0 {
		u.measureDC, _, _ = procCreateCompatibleDC.Call(0)
	}
	if s := float64(u.dpi) / 96; s != u.c.s {
		u.c.dropFonts()
		u.c.s = s
	}
	u.c.dc = u.measureDC
	return &u.c
}

// buffered draws into memory first, then copies the part that needs it, so nothing
// flickers.
func (u *winUI) buffered(dc uintptr, w, h int32, part winRect, draw func(c *canvas)) {
	bmp, _, _ := procCreateCompatibleBitmap.Call(dc, uintptr(w), uintptr(h))
	c, scale := &u.c, float64(u.dpi)/96
	c.on(bmp, scale, float64(h)/scale, func() {
		c.clip(float64(part.l)/scale, float64(part.t)/scale, float64(part.w())/scale, float64(part.h())/scale, func() { draw(c) })
	})
	copyFrom(bmp, dc, part.l, part.t, part.w(), part.h(), 0, 0)
	_, _, _ = procDeleteObject.Call(bmp)
}

func (u *winUI) paint() {
	var ps paintStruct
	dc, _, _ := procBeginPaint.Call(u.hwnd, uintptr(unsafe.Pointer(&ps)))
	defer procEndPaint.Call(u.hwnd, uintptr(unsafe.Pointer(&ps)))
	if ps.rc.w() <= 0 || ps.rc.h() <= 0 {
		return
	}
	u.buffered(dc, u.width, u.height, ps.rc, func(c *canvas) {
		t := &u.theme
		c.rect(0, 0, u.w, u.fieldH, t.field)
		c.rect(0, u.fieldH, u.w, u.h-u.fieldH, t.bg)
		if t.hc {
			c.rect(0, u.fieldH-1, u.w, 1, t.fieldLine)
		}
		if c.top < u.fieldH {
			u.drawField(c)
		}
		if c.bot <= u.fieldH {
			return
		}
		if u.scanning {
			u.drawSteps(c)
			return
		}
		u.drawSearch(c)
		if len(u.view) == 0 {
			u.drawEmpty(c)
		}
		u.drawBar(c)
		u.drawCase(c)
	})
}

// ---- The color field ----

func (u *winUI) drawField(c *canvas) {
	t := &u.theme
	c.text("FolderTrace", edge, 33, disp, 21, t.fieldInk)
	where := "AppData"
	if u.tab == idTabProg {
		where = "Program Files"
	}
	w := u.w - 2*edge
	if u.scanning {
		u.progMu.Lock()
		p, stage := u.prog, u.stage
		u.progMu.Unlock()
		c.fit(stage, edge, 94, w, disp, 44, t.fieldInk)
		c.fit("Nothing is removed unless you check it and choose Delete checked. Nothing leaves this PC.", edge, 120, w, body, 15, t.fieldSoft)
		u.drawReading(c, p)
		return
	}
	big, sub := headline(u.sum, where, len(u.all) > 0)
	if u.stats.CleanedCount > 0 {
		sub += fmt.Sprintf("   Freed so far: %s (%s).", FormatSize(u.stats.CleanedBytes), folders(u.stats.CleanedCount))
	}
	if right, total := MarkScore(u.all, u.marks); total > 0 {
		sub += fmt.Sprintf("   Your check: %d of %d right.", right, total)
	}
	c.fit(big, edge, 94, w, disp, 44, t.fieldInk)
	c.fit(sub, edge, 120, w, body, 15, t.fieldSoft)
	u.drawMap(c)
}

// folder is a rounded box with a folder's tab at its top left.
func (c *canvas) folder(x, y, w, h, tabW, tabH, r float64, fill, edgeK uintptr, ew float64) {
	if c.hidden(y, y+h) || w <= 0 || h <= 0 {
		return
	}
	if edgeK != 0 {
		x, y, w, h = x+ew/2, y+ew/2, w-ew, h-ew
	}
	r = min(r, w/2, (h-tabH)/2)
	s := c.s
	c.shape()
	var p uintptr
	gp("CreatePath", 0, uintptr(unsafe.Pointer(&p)))
	arc := func(cx, cy, from float64) {
		gp("AddPathArc", p, f32((cx-r)*s), f32((cy-r)*s), f32(2*r*s), f32(2*r*s), f32(from), f32(90))
	}
	arc(x+r, y+r, 180)
	gp("AddPathLine", p, f32((x+tabW-tabH*.4)*s), f32(y*s), f32((x+tabW+tabH*.6)*s), f32((y+tabH)*s))
	arc(x+w-r, y+tabH+r, 270)
	arc(x+w-r, y+h-r, 0)
	arc(x+r, y+h-r, 90)
	gp("ClosePathFigure", p)
	if fill != 0 {
		b := solid(fill)
		gp("FillPath", c.g, b, p)
		gp("DeleteBrush", b)
	}
	if edgeK != 0 {
		pn := c.pen(edgeK, ew)
		gp("DrawPath", c.g, pn, p)
		gp("DeletePen", pn)
	}
	gp("DeletePath", p)
}

const tileGap = 4.0

func (u *winUI) drawMap(c *canvas) {
	t := &u.theme
	for i := range u.tiles {
		u.drawTile(c, &u.tiles[i], i == u.hoverTile)
	}
	if u.hoverTile < 0 || u.hoverTile >= len(u.tiles) {
		return
	}
	h := &u.tiles[u.hoverTile]
	s := ""
	if h.folder != nil {
		s = fmt.Sprintf("%s · %s · %s", tileName(h.folder), FormatSize(h.size), u.cellText(h.folder, colStatus))
	} else {
		s = fmt.Sprintf("%s · %s together", h.name(), FormatSize(h.size))
	}
	tw := min(c.width(s, semi, 13.5)+24, u.w-2*edge)
	x := max(edge, min(u.w-edge-tw, h.x+(h.w-tileGap-tw)/2))
	y := h.y - 36
	if y < mapY { // keep off the lines above the map
		y = h.y + h.h - tileGap - 38
		if h.h < 110 { // no room under the folder's own words
			y = h.y + h.h + 2
		}
	}
	c.box(x, y, tw, 30, 7, argb(t.surface, 1), argb(t.muted, 1), 1)
	c.fit(s, x+12, y+20, tw-24, semi, 13.5, t.ink)
}

func (t *tile) name() string {
	if t.folder != nil {
		return tileName(t.folder)
	}
	if t.left {
		return commas(len(t.group)) + " smaller leftovers"
	}
	return commas(len(t.group)) + " smaller folders"
}

func (u *winUI) drawTile(c *canvas, b *tile, hover bool) {
	t := &u.theme
	x, y, w, h := b.x, b.y, b.w-tileGap, b.h-tileGap
	if c.hidden(y-5, y+h+5) || w < 1 || h < 1 {
		return
	}
	r := min(7, h/5, w/5)
	ink, soft, under := t.fieldInk, t.fieldSoft, t.field // under is what a tick shows against
	verdict, checked, picked := VerdictInUse, false, false
	if b.folder != nil {
		verdict, checked, picked = b.folder.Verdict, u.checked[b.folder.Path], b.folder.Rel == u.selPath
	} else if b.left {
		verdict = VerdictLeftover
	}
	solidInk := argb(t.fieldInk, 1)
	var hcEdge uintptr // High Contrast has no shades, so blocks get outlines there
	if t.hc {
		hcEdge = solidInk
	}
	top := 0.0
	switch verdict {
	case VerdictLeftover:
		ink, soft, under = t.field, mix(t.field, t.fieldInk, .08), t.fieldInk
		if t.hc {
			soft = t.field
		}
		top = min(10, h*.16)
		c.folder(x, y, w, h, min(w*.42, 86), top, r, solidInk, 0, 0)
	case VerdictUnsure:
		c.box(x, y, w, h, r, 0, solidInk, 1.5)
	case VerdictWindows:
		c.box(x, y, w, h, r, argb(t.blockLow, 1), hcEdge, 1)
	default:
		soft = t.fieldInk
		c.box(x, y, w, h, r, argb(t.blockHigh, 1), hcEdge, 1)
	}
	if t.hc && verdict != VerdictLeftover {
		c.box(x+1, y+1, w-2, h-2, r, argb(t.field, 1), 0, 0)
	}
	if checked {
		cx, cy, cr := x+w-20, y+top+18, 10.0
		if w <= 60 || h < 40 {
			cx, cy, cr = x+w/2, y+(h+top)/2, min(7, w/2-2, (h-top)/2-1)
		}
		c.circle(cx, cy, cr, argb(ink, 1))
		c.tick(cx, cy, cr*.46, cr*.2, argb(under, 1))
	}
	if picked {
		c.box(x-3.5, y-3.5, w+7, h+7, r+3, 0, solidInk, 2)
	} else if hover {
		c.box(x-2.5, y-2.5, w+5, h+5, r+2, 0, argb(t.fieldInk, .7), 1.5)
	}
	name, big := b.name(), w > 200 && h > 48
	pad := 12.0
	if w < 110 {
		pad = 9
	}
	room := w - 2*pad
	if checked {
		room -= 26
	}
	if b.group != nil && w <= 74 && w > 30 && h > 20 {
		c.fit(commas(len(b.group)), x+w/2, y+(h+top)/2+5, w-6, semi, 14.5, ink, center)
		return
	}
	if w <= 74 || h <= 34 {
		if verdict == VerdictUnsure && !checked && w > 12 && h > 14 {
			c.text("?", x+w/2, y+h/2+5.5, semi, 15, t.fieldInk, center)
		}
		return
	}
	if verdict == VerdictUnsure {
		name = "? " + name
	}
	font, size, second := semi, 14.5, FormatSize(b.size)
	if b.group != nil { // two short lines fit where one long one wouldn't
		name, second = commas(len(b.group))+" small", "folders"
		if b.left {
			second = "leftovers"
		}
	}
	if big {
		font, size = disp, 19
	}
	ty := y + top + size + 8
	c.fit(name, x+pad, ty, room, font, size, ink)
	if h-top > 50 {
		c.fit(second, x+pad, ty+19, w-2*pad, body, 13.5, soft)
	}
}

// drawReading shows a scan as it goes: a small folder for every folder, filled once
// it's been read.
func (u *winUI) drawReading(c *canvas, p Progress) {
	t := &u.theme
	x, w, h := edge, u.w-2*edge, u.fieldH-mapY-24-58
	n, done := p.Total, p.Done
	// The biggest shapes that all still fit.
	g, gh, cols := 0.0, 0.0, 0
	for g = 36; g > 12; g-- {
		gh = g * .9
		cols = int(w / g)
		if math.Ceil(float64(n)/float64(cols))*gh <= h {
			break
		}
	}
	most := cols * int(h/gh)
	switch {
	case n == 0: // still finding out how many there are
		n, done = min(most, 3*cols), -1
	case n > most: // more than fit, so each one stands for a few
		done, n = done*most/n, most
	}
	g = w / float64(cols)
	for i := 0; i < n; i++ {
		bx, by := x+float64(i%cols)*g, mapY+float64(i/cols)*gh
		fw, fh := g*.86, gh*.84
		var fill, line uintptr
		switch {
		case i < done:
			fill = argb(t.fieldInk, 1)
		case i == done:
			fill, line = argb(mix(t.field, t.fieldInk, .5), 1), argb(t.fieldInk, 1)
		default:
			line = argb(mix(t.field, t.fieldInk, .4), 1)
		}
		c.folder(bx, by, fw, fh, fw*.45, fh*.14, fh*.1, fill, line, 1.25)
	}
	y := mapY + math.Ceil(float64(n)/float64(cols))*gh + 30
	if p.Total > 0 {
		c.text(commas(p.Done)+" of "+folders(p.Total), x, y, disp, 21, t.fieldInk)
		y += 22
	}
	c.text(c.cutPath(p.Current, w, body, 14), x, y, body, 14, t.fieldSoft)
}

// cutPath shortens a path in the middle, so its start and its end both show.
func (c *canvas) cutPath(s string, w float64, name string, size float64) string {
	if c.width(s, name, size) <= w {
		return s
	}
	r := []rune(s)
	a, b := len(r)/3, len(r)/3+1
	for b < len(r)-1 && c.width(string(r[:a])+"…"+string(r[b:]), name, size) > w {
		if a > 8 && a > (len(r)-b)/2 {
			a--
		} else {
			b++
		}
	}
	return string(r[:a]) + "…" + string(r[b:])
}

// tileAt finds the block under a point, or -1.
func (u *winUI) tileAt(x, y float64) int {
	if u.scanning {
		return -1
	}
	for i := range u.tiles {
		b := &u.tiles[i]
		if x >= b.x && x < b.x+b.w-tileGap && y >= b.y && y < b.y+b.h-tileGap {
			return i
		}
	}
	return -1
}

// pickTile shows the folder behind a block in the list, or the small ones behind a
// grouped block.
func (u *winUI) pickTile(b tile) {
	clearSearch := func() {
		_, _, _ = procSetWindowTextW.Call(u.search, uintptr(unsafe.Pointer(wstr(""))))
	}
	if b.folder == nil {
		clearSearch()
		if b.left {
			u.setFilter(idLeftover)
		} else {
			u.setFilter(idAll)
		}
		return
	}
	here := func() bool {
		for _, f := range u.view {
			if f == b.folder {
				return true
			}
		}
		return false
	}
	shown := here()
	u.selPath, u.caseScroll = b.folder.Rel, 0
	u.msg, u.msgErr = "", false
	if shown {
		u.rebuildView()
	} else {
		if u.editText(u.search) != "" {
			u.loadingUI = true // one rebuild is enough
			clearSearch()
			u.loadingUI = false
		}
		u.setFilter(idAll)
	}
	_, _, _ = procSetFocus.Call(u.list)
}

// ---- The working area ----

func (u *winUI) drawSteps(c *canvas) {
	t := &u.theme
	y := c.wrap("You can keep using your PC while this runs. FolderTrace reads names, sizes, dates, what's installed, and small log and settings files, but never browser data or passwords. Nothing leaves this PC.",
		edge, u.fieldH+40, min(760, u.w-2*edge), body, 15, 23, t.muted) + 46
	for i, s := range []string{"Checking what's installed on this PC", "Reading AppData folders", "Reading Program Files folders"} {
		ink, font := t.ink, semi
		x := edge + 11
		switch {
		case i < u.step:
			c.circle(x, y, 11, argb(t.accent, 1))
			c.tick(x, y, 5, 2, argb(t.accentInk, 1))
		case i == u.step:
			c.ring(x, y, 9.5, 3, argb(t.accent, 1))
			c.circle(x, y, 3.5, argb(t.accent, 1))
		default:
			c.ring(x, y, 10, 1.5, argb(mix(t.line, t.muted, .4), 1))
			ink, font = t.muted, body
		}
		c.text(s, edge+36, y+5, font, 15, ink)
		y += 40
	}
}

func (u *winUI) focused(h uintptr) bool {
	f, _, _ := procGetFocus.Call()
	return f == h
}

// inputFrame is the box around an edit control.
func (u *winUI) inputFrame(c *canvas, r [4]float64, focus bool) {
	t := &u.theme
	k, w := t.muted, 1.0
	if focus {
		k, w = t.accent, 2
	}
	c.box(r[0], r[1], r[2], r[3], 8, argb(t.surface, 1), argb(k, 1), w)
}

func (u *winUI) drawSearch(c *canvas) {
	t := &u.theme
	u.inputFrame(c, u.searchBox, u.focused(u.search))
	x, y := u.searchBox[0]+18, u.searchBox[1]+16
	c.ring(x, y, 5, 1.5, argb(t.muted, 1))
	c.line(argb(t.muted, 1), 1.5, []pt{{x + 4, y + 4}, {x + 8, y + 8}})
}

func (u *winUI) drawEmpty(c *canvas) {
	t := &u.theme
	x, y, w, h := edge, u.rowsY, u.listW, u.rowsH
	c.box(x, y, w, h, 12, argb(t.surface, 1), argb(t.line, 1), 1)
	head, sub := "No folders here", "Nothing on this tab has that label."
	good := false
	q := strings.TrimSpace(u.editText(u.search))
	n := u.sum.Counts[VerdictUnsure]
	switch {
	case len(u.all) == 0:
		head, sub = "No results yet", "Choose Scan again to try once more."
	case q != "":
		head, sub = "No match for “"+q+"”", "Press Esc to clear the search."
	case u.filter == idLeftover:
		head, sub, good = "No leftovers here", "Everything found belongs to something you still have.", true
		if n == 1 {
			sub = "1 folder is marked Not sure. It's worth a look next."
		} else if n > 1 {
			sub = commas(n) + " folders are marked Not sure. Those are worth a look next."
		}
	case u.filter == idUnsure:
		head, sub, good = "Nothing to sort out", "Every folder here has a likely owner or is safe to leave.", true
	case u.filter == idEmpty:
		head, sub = "No empty folders", "Every folder here has something in it."
	}
	cx, cy := x+w/2, y+h/2
	if h > 150 {
		k := argb(t.good, 1)
		if good {
			c.circle(cx, cy-42, 24, k)
			c.tick(cx, cy-42, 10, 3.2, argb(t.surface, 1))
		} else {
			c.folder(cx-22, cy-62, 44, 36, 20, 6, 4, 0, argb(t.muted, 1), 2)
		}
		cy += 14
	}
	c.fit(head, cx, cy+4, w-40, disp, 24, t.ink, center)
	lines := c.lines(sub, w-60, body, 15)
	for i, s := range lines {
		c.text(s, cx, cy+30+float64(i)*21, body, 15, t.muted, center)
	}
}

const trashNote = "Goes to the Recycle Bin, so you can put it back."

// barLines is what the bar under the list says, over as many lines as it needs.
func (u *winUI) barLines(c *canvas) []string {
	s, w := u.msg, u.listW-36
	if len(u.checked) > 0 {
		w -= u.deleteW() + 12
		if s == "" {
			s = trashNote
		}
	}
	if s == "" {
		return nil
	}
	lines := c.lines(s, w, body, 14)
	if len(lines) > 5 {
		lines = append(lines[:4], c.cut(strings.Join(lines[4:], " "), w, body, 14))
	}
	return lines
}

func (u *winUI) deleteW() float64 {
	return u.c.width(u.controls[idDelete].text, semi, 14.5) + 40
}

func (u *winUI) drawBar(c *canvas) {
	if len(u.barText) == 0 {
		return
	}
	t := &u.theme
	x, y, h := edge, u.barY, u.barH
	var line uintptr
	if t.hc {
		line = argb(t.line, 1)
	}
	c.box(x, y, u.listW, h, 10, argb(t.inset, 1), line, 1)
	k := t.muted
	if u.msg != "" {
		k = t.ink
	}
	if u.msgErr {
		k = t.bad
	}
	ty := y + h/2 - float64(len(u.barText)-1)*9.5 + 5
	for i, s := range u.barText {
		c.text(s, x+18, ty+float64(i)*19, body, 14, k)
	}
}

// ---- The list ----

func (u *winUI) checkbox(c *canvas, x, y float64, on bool) {
	t := &u.theme
	if on {
		c.box(x, y-9, 18, 18, 4, argb(t.accent, 1), 0, 0)
		c.tick(x+9, y, 5, 2, argb(t.accentInk, 1))
		return
	}
	c.box(x, y-9, 18, 18, 4, 0, argb(t.muted, 1), 1.5)
}

func (u *winUI) allChecked() bool {
	n := 0
	for _, f := range u.view {
		if f.Verdict == VerdictWindows {
			continue
		}
		if !u.checked[f.Path] {
			return false
		}
		n++
	}
	return n > 0
}

func (u *winUI) drawListHead(dc uintptr, r winRect) {
	u.buffered(dc, r.w(), r.h(), winRect{0, 0, r.w(), r.h()}, func(c *canvas) {
		t := &u.theme
		h := float64(r.h()) / c.s
		c.rect(0, 0, float64(r.w())/c.s, h, t.bg)
		c.rect(0, h-1, float64(r.w())/c.s, 1, t.line)
		x := 0.0
		for i, cw := range u.cols {
			switch {
			case i == colPick:
				u.checkbox(c, 12, h/2-1, u.allChecked())
			case cw > 0:
				font, k := body, t.muted
				if u.sortCol == i {
					font, k = semi, t.ink
				}
				w := c.fit(colTitles[i], x, h/2+4, cw-18, font, 13, k)
				if u.sortCol == i {
					ax, ay := x+min(w, cw-18)+6, h/2-2.5
					p := []pt{{ax, ay}, {ax + 9, ay}, {ax + 4.5, ay + 5.5}}
					if u.sortAsc {
						p = []pt{{ax, ay + 5.5}, {ax + 9, ay + 5.5}, {ax + 4.5, ay}}
					}
					c.poly(argb(t.ink, 1), p)
				}
			}
			x += cw
		}
	})
}

// drawRow draws one folder in the list.
func (u *winUI) drawRow(dc uintptr, i int) {
	if i < 0 || i >= len(u.view) {
		return
	}
	var r winRect // left 0 asks for the whole row
	if send(u.list, 0x100E, uintptr(i), uintptr(unsafe.Pointer(&r))) == 0 {
		return
	}
	u.c.onto(dc, r, float64(u.dpi)/96, func(w, h float64) { u.paintRow(&u.c, i, w, h) })
}

// paintRow draws a folder's row w wide and h tall, from the top left corner.
func (u *winUI) paintRow(c *canvas, i int, w, h float64) {
	f, t := u.view[i], &u.theme
	x, y := 0.0, 0.0
	c.rect(x, y, w, h, t.bg)
	if i > 0 {
		c.rect(x, y, w, 1, t.line)
	}
	if f.Rel == u.selPath {
		ew := 1.25
		if u.focused(u.list) {
			ew = 2
		}
		c.box(x, y+3, w, h-5, 8, argb(t.tint, 1), argb(t.accent, 1), ew)
	}
	my := y + h/2 + 1
	if f.Verdict != VerdictWindows {
		u.checkbox(c, x+12, my, u.checked[f.Path])
	}
	x += u.cols[colPick]
	k, name := t.ink, f.Owner
	if f.Guessed || !f.Identified {
		k = mix(t.ink, t.muted, .55)
	}
	if name == "" {
		name = "Unknown owner"
	}
	cw := u.cols[colOwner] - 16
	c.fit(name, x, y+24, cw, semi, 15.5, k)
	c.text(c.cutPath(f.Rel, cw, body, 12.5), x, y+42, body, 12.5, t.muted)
	x += u.cols[colOwner]
	c.text(FormatSize(f.Size), x, y+24, semi, 15.5, t.ink)
	bw := u.cols[colSize] - 16
	c.box(x, y+34, bw, 5, 2.5, argb(t.inset, 1), 0, 0)
	if u.biggest > 0 && f.Size > 0 {
		bk := t.muted
		if f.Verdict == VerdictLeftover {
			bk = t.warn
		}
		c.box(x, y+34, max(5, bw*float64(f.Size)/float64(u.biggest)), 5, 2.5, argb(bk, 1), 0, 0)
	}
	x += u.cols[colSize]
	c.fit(FormatAge(f.Newest, u.now), x, y+32, u.cols[colChanged]-12, body, 14, t.ink)
	x += u.cols[colChanged]
	u.statusMark(c, f.Verdict, x+7, y+27.5, 6.5, t.muted, t.warn, t.good, t.bg)
	c.fit(u.cellText(f, colStatus), x+20, y+32, u.cols[colStatus]-26, semi, 14, u.verdictColor(f.Verdict))
}

func (u *winUI) verdictColor(v Verdict) uint32 {
	switch v {
	case VerdictInUse:
		return u.theme.good
	case VerdictLeftover:
		return u.theme.warn
	}
	return u.theme.muted
}

// statusMark is a label's own shape, so it never rests on color alone: a folder for
// left over, a question mark for not sure, a tick for in use.
func (u *winUI) statusMark(c *canvas, v Verdict, x, y, r float64, quiet, warn, good, on uint32) {
	switch v {
	case VerdictLeftover:
		c.folder(x-r, y-r*.8, 2*r, 1.7*r, r*.9, r*.38, r*.2, 0, argb(warn, 1), 1.6)
	case VerdictUnsure:
		c.ring(x, y, r*.95, 1.5, argb(quiet, 1))
		c.text("?", x, y+r*.55, semi, r*1.55, quiet, center)
	case VerdictInUse:
		c.circle(x, y, r, argb(good, 1))
		c.tick(x, y, r*.48, 1.7, argb(on, 1))
	case VerdictWindows:
		q := r * .78
		for _, d := range []pt{{-q, -q}, {.12 * r, -q}, {-q, .12 * r}, {.12 * r, .12 * r}} {
			c.rect(x+d.x, y+d.y, q-.12*r, q-.12*r, quiet)
		}
	default:
		c.folder(x-r, y-r*.8, 2*r, 1.7*r, r*.9, r*.38, r*.2, 0, argb(quiet, 1), 1.4)
	}
}

// ---- The folder card ----

func (u *winUI) drawCase(c *canvas) {
	t := &u.theme
	x, y, w, h := u.caseX, u.fieldH+18, u.caseW, u.h-u.fieldH-18-16
	c.box(x, y, w, h, 12, argb(t.surface, 1), argb(t.line, 1), 1)
	const p = 20.0
	f := u.selected()
	if f == nil {
		c.wrap("Select a folder to see who it probably belongs to and why.", x+p, y+36, w-2*p, body, 15, 22, t.muted)
		return
	}
	bot := u.caseBtnY - 12
	view := bot - y - 8
	full := c.measured(func() float64 { return u.caseText(c, f, x+p, y, w-2*p) }) + 8 - y
	u.caseMost = max(0, full-view-8)
	u.caseScroll = min(u.caseScroll, u.caseMost)
	c.clip(x+2, y+8, w-4, view, func() { u.caseText(c, f, x+p, y-u.caseScroll, w-2*p) })
	if u.caseMost > 0 {
		// How far down the text you are, and that there's more.
		bh := max(24, view*view/(view+u.caseMost))
		c.box(x+w-10, y+8+(view-bh)*u.caseScroll/u.caseMost, 4, bh, 2, argb(mix(t.surface, t.muted, .6), 1), 0, 0)
		c.rect(x+1, bot, w-2, 1, t.line)
	}
	c.rect(x+p, u.caseMarkY-9, w-2*p, 1, t.line)
	if mk, ok := u.marks[markKey(f)]; ok && !mk.Right {
		u.inputFrame(c, u.noteBox, u.focused(u.note))
	}
	c.fit("Is this label right?", x+p, y+h-p-btnH+22, w-2*p-170, body, 13.5, t.muted)
}

// caseText draws what's known about a folder and returns where it ended.
func (u *winUI) caseText(c *canvas, f *Folder, x, y, w float64) float64 {
	t := &u.theme
	status, conf := f.Verdict.String(), " · "+strings.ToLower(f.Confidence)+" confidence"
	if f.UserSaid {
		status, conf = "In use", " · you said so"
	}
	u.statusMark(c, f.Verdict, x+7, y+27, 7.5, t.muted, t.warn, t.good, t.surface)
	sw := c.text(status, x+22, y+32, semi, 14.5, u.verdictColor(f.Verdict))
	c.fit(conf, x+22+sw, y+32, w-22-sw, body, 14.5, t.muted)
	head := f.Owner
	if !f.Identified && !f.Guessed || head == "" {
		head = "Unknown owner"
	}
	// The kind goes beside a short name, so it takes no room from the advice below.
	kindW, beside := c.width(f.Kind, semi, 13)+22, false
	if nw := c.width(head, disp, 30); f.Kind != "" && nw+12+kindW <= w {
		beside = true
		u.kindTag(c, f.Kind, x+nw+12, y+43.5, kindW)
	}
	y = c.wrap(head, x, y+66, w, disp, 30, 32, t.ink)
	if f.Guessed {
		y += 20
		c.text("Guessed from the folder's name", x, y, body, 13.5, t.muted)
	}
	if f.Kind != "" && !beside {
		u.kindTag(c, f.Kind, x, y+11, kindW)
		y += 36
	}
	files := " files"
	if f.Files == 1 {
		files = " file"
	}
	y = c.wrap(FormatSize(f.Size)+" in "+commas(f.Files)+files+" · "+f.Contains(), x, y+22, w, body, 13.5, 18, t.muted)
	y += 18
	c.text(c.cutPath(f.Path, w, body, 13.5), x, y, body, 13.5, t.muted)
	if bd := f.Breakdown(); bd != "" {
		y = c.wrap("Inside: "+bd, x, y+18, w, body, 13.5, 18, t.muted)
	}
	y = c.wrap(f.Why, x, y+28, w, body, 15, 21, t.ink)
	y = c.wrap(f.Advice, x, y+28, w, semi, 15, 21, t.ink)
	if rel := RelatedText(f, u.now); rel != "" {
		y = c.wrap(rel, x, y+26, w, body, 13.5, 18, t.muted)
	}
	return y
}

// kindTag draws what kind of app a folder belongs to, such as Tools (Python).
func (u *winUI) kindTag(c *canvas, kind string, x, y, w float64) {
	edge := uintptr(0)
	if u.theme.hc {
		edge = argb(u.theme.ink, 1) // High Contrast has no shades to tell it apart by
	}
	c.box(x, y, w, 24, 12, argb(u.theme.inset, 1), edge, 1)
	c.text(kind, x+11, y+16.5, semi, 13, u.theme.ink)
}

// scrollCase scrolls the folder card when the mouse is over it.
func (u *winUI) scrollCase(lParam uintptr, delta float64) bool {
	p := point{int32(int16(lParam)), int32(int16(lParam >> 16))}
	_, _, _ = procScreenToClient.Call(u.hwnd, uintptr(unsafe.Pointer(&p)))
	x, y := float64(p.x)/u.c.s, float64(p.y)/u.c.s
	if u.scanning || u.caseMost == 0 || x < u.caseX || y < u.fieldH {
		return false
	}
	u.caseScroll = max(0, min(u.caseMost, u.caseScroll-delta/120*54))
	u.invalidateBox(u.caseX, u.fieldH, u.caseW, u.h-u.fieldH)
	return true
}

// ---- Buttons ----

func (u *winUI) buttonW(id int) float64 {
	b, c := u.controls[id], &u.c
	switch b.kind {
	case kindTab:
		return c.width(b.text, semi, 14) + 28
	case kindFilter:
		w := c.width(b.text, semi, 14) + 8 + c.width(b.count, semi, 14) + 2*u.pillPad
		if id == idLeftover || id == idUnsure {
			w += 22
		}
		return w
	}
	return c.width(b.text, semi, 14) + 36
}

func (u *winUI) drawButton(di *drawItemStruct) {
	b := u.byHwnd[di.hwndItem]
	if b == nil {
		return
	}
	u.buffered(di.hDC, di.rc.w(), di.rc.h(), di.rc, func(c *canvas) {
		u.drawFace(c, b, float64(di.rc.w())/c.s, float64(di.rc.h())/c.s, di.itemState&odsSelected != 0,
			di.itemState&odsFocus != 0 && di.itemState&odsNoFocusRect == 0)
	})
}

func (u *winUI) drawFace(c *canvas, b *control, w, h float64, pressed, focus bool) {
	t := &u.theme
	under, fill, line, ink := t.surface, uint32(0), uint32(0), t.ink
	filled, lined, r := false, false, 8.0
	paint := func(k uint32) { fill, filled = k, true }
	outline := func(k uint32) { line, lined = k, true }
	// What a press or the mouse does to a button: a step toward its text color.
	step := 0.0
	if b.hover {
		step = .1
	}
	if pressed {
		step = .22
	}
	switch b.kind {
	case kindTab:
		under, ink, r = t.field, t.fieldInk, h/2
		if b.on {
			ink = t.field
			paint(t.fieldInk)
		} else if step > 0 {
			paint(mix(t.field, t.fieldInk, step+.04))
		}
	case kindField:
		under, ink = t.field, t.fieldInk
		outline(mix(t.field, t.fieldInk, .65))
		if step > 0 {
			paint(mix(t.field, t.fieldInk, step+.04))
		}
	case kindFilter:
		under, r = t.bg, h/2
		if b.on {
			ink = t.accentInk
			paint(mix(t.accent, t.accentInk, step*.6))
		} else {
			outline(mix(t.line, t.muted, .3))
			if step > 0 {
				paint(mix(t.bg, t.ink, step))
			}
		}
	case kindPrimary, kindSecondary, kindToggle:
		solid := b.kind == kindPrimary || b.kind == kindToggle && b.on
		if b.id == idDelete {
			under = t.inset
		} else if b.id == idOpen && len(u.checked) > 0 {
			solid = false // Delete checked is the main thing to press then
		}
		if solid {
			ink = t.accentInk
			paint(mix(t.accent, t.accentInk, step*.6))
		} else {
			ink = t.accent
			if t.hc {
				ink = t.ink
			}
			outline(ink)
			if step > 0 {
				paint(mix(under, ink, step))
			}
		}
	case kindMark:
		outline(mix(t.line, t.muted, .6))
		if b.on {
			ink = t.accentInk
			paint(t.accent)
			lined = false
		} else if step > 0 {
			paint(mix(under, ink, step))
		}
	}
	if t.hc && !b.on && !(b.kind == kindPrimary && filled) {
		filled = false // no shades in High Contrast
		if step > 0 {
			outline(t.accent)
		}
	}
	c.rect(0, 0, w, h, under)
	var fk, lk uintptr
	if filled {
		fk = argb(fill, 1)
	}
	if lined {
		lk = argb(line, 1)
	}
	c.box(0, 0, w, h, r, fk, lk, 1.25)
	switch {
	case b.id == idMore:
		for i := -1.0; i < 2; i++ {
			c.circle(w/2+i*6.5, h/2, 2, argb(ink, 1))
		}
	case b.kind == kindFilter:
		x := u.pillPad
		soft := t.muted
		if b.on {
			soft = ink
		}
		if b.id == idLeftover || b.id == idUnsure {
			v, quiet := VerdictLeftover, t.warn
			if b.id == idUnsure {
				v = VerdictUnsure
			}
			if b.on {
				quiet = ink
			}
			u.statusMark(c, v, x+6, h/2, 7, soft, quiet, soft, under)
			x += 22
		}
		x += c.text(b.text, x, h/2+5, semi, 14, ink) + 8
		c.text(b.count, x, h/2+5, semi, 14, soft)
	default:
		size, x, s := 14.0, w/2, b.text
		if b.id == idDelete {
			size = 14.5
		}
		if b.kind == kindMark && b.on {
			tw := c.width(s, semi, size)
			c.tick(x-tw/2-2, h/2, 4.5, 2, argb(ink, 1))
			x += 8
		}
		c.fit(s, x, h/2+size*.36, w-8, semi, size, ink, center)
	}
	if focus {
		c.box(2.5, 2.5, w-5, h-5, max(2, r-2.5), 0, argb(ink, 1), 1.5)
	}
}

// ---- Layout ----

// layout gives everything its place for the window's size and what's being shown.
func (u *winUI) layout() {
	var rc winRect
	_, _, _ = procGetClientRect.Call(u.hwnd, uintptr(unsafe.Pointer(&rc)))
	u.width, u.height = rc.r, rc.b
	if u.width == 0 || u.height == 0 || u.list == 0 {
		return
	}
	c := u.measuring()
	u.w, u.h = float64(rc.r)/c.s, float64(rc.b)/c.s
	place := func(h uintptr, x, y, w, ht float64) {
		u.move(h, winRect{c.px(x), c.px(y), c.px(x + w), c.px(y + ht)})
	}
	button := func(id int, x, y, w float64) { place(u.controls[id].hwnd, x, y, w, btnH) }
	showing := func(on bool, ids ...int) {
		for _, id := range ids {
			u.show(u.controls[id].hwnd, on)
		}
	}
	has := !u.scanning || len(u.all) > 0
	ready := !u.scanning

	// The field: name and tabs, then the answer, then the map.
	u.fieldH = math.Round(max(300, min(480, u.h*.457)))
	x := edge + c.width("FolderTrace", disp, 21) + 26
	for _, id := range []int{idTabApp, idTabProg} {
		w := u.buttonW(id)
		button(id, x, 10, w)
		x += w + 4
	}
	button(idMore, u.w-edge-46, 10, 46)
	w := u.buttonW(idRescan)
	button(idRescan, u.w-edge-56-w, 10, w)
	w = u.buttonW(idStop)
	button(idStop, u.w-edge-w, 10, w)
	showing(has, idTabApp, idTabProg)
	showing(ready, idRescan, idMore)
	showing(!ready, idStop)
	layoutTiles(u.tiles, edge, mapY, u.w-2*edge+tileGap, u.fieldH-mapY-24+tileGap)

	// Below it, the list on the left and the picked folder on the right.
	u.caseW = max(340, min(420, u.w*.316))
	u.caseX = u.w - edge - u.caseW
	u.listW = u.caseX - 20 - edge
	y := u.fieldH + 18
	filters := []int{idLeftover, idUnsure, idEmpty, idAll}
	total := 0.0
	for _, u.pillPad = range []float64{15, 11, 8} {
		total = 0
		for _, id := range filters {
			total += u.buttonW(id) + 8
		}
		if total+150 <= u.listW {
			break
		}
	}
	x = edge
	for _, id := range filters {
		w := u.buttonW(id)
		button(id, x, y, w)
		x += w + 8
	}
	showing(ready, filters...)
	sw := max(90, min(206, u.listW-total-4))
	u.searchBox = [4]float64{edge + u.listW - sw, y, sw, btnH}
	place(u.search, u.searchBox[0]+34, y+7, sw-44, 20)
	u.show(u.search, ready)

	u.rowsY = y + 46
	bottom := u.h - 12
	u.barText = u.barLines(c)
	if len(u.barText) > 0 {
		u.barH = max(50, float64(len(u.barText))*19+22)
		u.barY = u.h - 16 - u.barH
		bottom = u.barY - 8
	}
	u.rowsH = bottom - u.rowsY
	dw := u.deleteW()
	button(idDelete, edge+u.listW-8-dw, u.barY+u.barH/2-btnH/2, dw)
	showing(ready && len(u.checked) > 0, idDelete)
	place(u.list, edge, u.rowsY, u.listW, u.rowsH)
	u.fitColumns()
	u.show(u.list, ready && len(u.view) > 0)

	// The folder card's own buttons, from the bottom up.
	f := u.selected()
	on := f != nil && ready
	mk, marked := Mark{}, false
	if f != nil {
		mk, marked = u.marks[markKey(f)]
	}
	const p = 20.0
	x, w = u.caseX+p, u.caseW-2*p
	by := u.h - 16 - p - btnH
	// Both keep room for a tick, so nothing moves when one is picked.
	button(idWrong, x+w-84, by, 84)
	button(idRight, x+w-84-8-80, by, 80)
	wrong := on && marked && !mk.Right
	u.caseMarkY = by
	if wrong {
		u.caseMarkY -= btnH + 8
	}
	u.noteBox = [4]float64{x, u.caseMarkY, w, btnH}
	place(u.note, x+12, u.caseMarkY+7, w-24, 20)
	u.show(u.note, wrong)
	u.caseBtnY = u.caseMarkY - 18 - btnH
	// Look it up is for the folders FolderTrace couldn't settle on its own. I use this
	// is for anything the person knows better about, and for taking that back.
	lookup := on && (f.Verdict == VerdictUnsure || !f.Identified)
	useThis := on && f.Verdict != VerdictWindows && (f.Verdict != VerdictInUse || f.UserSaid)
	row := []int{idOpen}
	if lookup {
		row = append(row, idLookup)
	}
	if useThis {
		row = append(row, idUseThis)
	}
	spare := w - 8*float64(len(row)-1)
	even := spare / float64(len(row)) // one width for all, unless a longer name needs more
	need := 0.0
	for _, id := range row {
		need = max(need, u.buttonW(id)-20)
	}
	if need <= even {
		for i, id := range row {
			button(id, x+float64(i)*(even+8), u.caseBtnY, even)
		}
	} else {
		for _, id := range row {
			spare -= u.buttonW(id) - 36
		}
		at := x
		for _, id := range row {
			bw := u.buttonW(id) - 36 + spare/float64(len(row))
			button(id, at, u.caseBtnY, bw)
			at += bw + 8
		}
	}
	showing(on, idRight, idWrong, idOpen)
	showing(lookup, idLookup)
	showing(useThis, idUseThis)
	if f != nil {
		if b := u.controls[idUseThis]; b.on != f.UserSaid {
			b.on = f.UserSaid
			_, _, _ = procInvalidateRect.Call(b.hwnd, 0, 0)
		}
	}
}

// fitColumns sizes the columns to exactly fill the list, so there's no gap beside the
// last header. The list's client width already allows for the scrollbar.
func (u *winUI) fitColumns() {
	var rc winRect
	_, _, _ = procGetClientRect.Call(u.list, uintptr(unsafe.Pointer(&rc)))
	total := float64(rc.w()) / u.c.s
	if total <= 0 {
		return
	}
	// The folder's path shows under its owner, so its own column stays closed.
	u.cols = [6]float64{colPick: 44, colSize: 104, colChanged: 116, colStatus: 166}
	u.cols[colOwner] = max(80, total-44-104-116-166)
	at, sum := int32(0), 0.0
	for i, w := range u.cols {
		sum += w
		end := u.c.px(sum)
		send(u.list, lvmSetColumnWidth, uintptr(i), uintptr(end-at))
		at = end
	}
}
