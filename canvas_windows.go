package main

// The drawing kit behind the look the trace apps share. Shapes go through GDI+,
// which smooths edges, and words and solid boxes through GDI, which is quicker.
// Positions are in 100% pixels and scaled to the screen here, so layout code
// never deals with DPI. Text is placed by its baseline.

import (
	_ "embed"
	"math"
	"sort"
	"strings"
	"syscall"
	"unicode"
	"unsafe"
)

var (
	gdiplus = systemDLL("gdiplus.dll")
	lazy    = map[string]*syscall.LazyProc{}
)

func dllCall(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	p := lazy[n]
	if p == nil {
		p = d.NewProc(n)
		lazy[n] = p
	}
	r, _, _ := p.Call(a...)
	return r
}
func gp(n string, a ...uintptr) uintptr { return dllCall(gdiplus, "Gdip"+n, a...) }
func gd(n string, a ...uintptr) uintptr { return dllCall(gdi32, n, a...) }
func f32(v float64) uintptr             { return uintptr(math.Float32bits(float32(v))) }

func startGDIPlus() {
	in := struct {
		version                 uint32
		callback                uintptr
		suppressBackground, ext int32
	}{version: 1}
	var token uintptr
	dllCall(gdiplus, "GdiplusStartup", uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&in)), 0)
}

// Headings use two cuts of Archivo, the typeface on the website, built into the
// program (license in fonts/OFL.txt). Everything else is Windows' own Segoe UI.
var (
	//go:embed fonts/TraceDisplay.ttf
	ttfDisplay []byte
	//go:embed fonts/TraceText.ttf
	ttfText []byte
)

func loadFonts() {
	for _, b := range [][]byte{ttfDisplay, ttfText} {
		var n uint32
		gd("AddFontMemResourceEx", uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, uintptr(unsafe.Pointer(&n)))
	}
}

const (
	disp = "Trace Display"
	mid  = "Trace Text"
	body = "Segoe UI"
	semi = "Segoe UI Semibold"
)

// argb is a color with its opacity, 0 to 1.
func argb(c uint32, alpha float64) uintptr {
	return uintptr(uint32(math.Round(alpha*255))<<24 | c&0xFFFFFF)
}

type pt struct{ x, y float64 }

type canvas struct {
	dc, g    uintptr
	s        float64  // scale: 1 at 100%, 2 at 200%
	dry      bool     // measuring only: work out sizes without drawing
	top, bot float64  // what's visible, so rows scrolled out of sight cost nothing
	shapes   bool     // GDI+ drew last, so the context is the way it left it
	clipped  bool     // drawing is limited to box4
	box4     [4]int32 // in screen pixels: left, top, right, bottom
	fonts    map[string]uintptr
	brushes  map[uint32]uintptr
}

// begin points the canvas at a device context for one drawing. The context has to be a
// new one of our own in memory, so nothing an earlier drawing did to it is left: on, onto
// and copyFrom see to that.
func (c *canvas) begin(dc uintptr, scale, height float64) {
	if scale != c.s {
		c.dropFonts()
	}
	c.dc, c.s, c.top, c.bot = dc, scale, 0, height
	c.shapes, c.clipped = false, false
	gd("SetBkMode", dc, 1)
	gd("SetTextAlign", dc, 24) // baseline
	gp("CreateFromHDC", dc, uintptr(unsafe.Pointer(&c.g)))
	simBegin(c)
	gp("SetSmoothingMode", c.g, 4)
	gp("SetPixelOffsetMode", c.g, 4)
}

func (c *canvas) end() {
	gp("Flush", c.g, 1)
	gp("DeleteGraphics", c.g)
	simEnd(c)
	c.g = 0
}

// on draws on a bitmap. The bitmap can be kept, but its device context never is.
func (c *canvas) on(bmp uintptr, scale, height float64, draw func()) {
	was := *c
	mem := gd("CreateCompatibleDC", 0)
	old := gd("SelectObject", mem, bmp)
	c.begin(mem, scale, height)
	draw()
	c.end()
	gd("SelectObject", mem, gd("GetStockObject", 13)) // let go of our font
	gd("SelectObject", mem, old)
	gd("DeleteDC", mem)
	c.dc, c.g, c.top, c.bot = was.dc, was.g, was.top, was.bot
	c.shapes, c.clipped, c.box4 = was.shapes, was.clipped, was.box4
}

// copyFrom copies w by h pixels at x, y of a bitmap to the same place on dc, or to dx, dy
// further along.
func copyFrom(bmp, dc uintptr, x, y, w, h, dx, dy int32) {
	mem := gd("CreateCompatibleDC", 0)
	old := gd("SelectObject", mem, bmp)
	gd("BitBlt", dc, uintptr(x+dx), uintptr(y+dy), uintptr(w), uintptr(h), mem, uintptr(x), uintptr(y), 0xCC0020)
	gd("SelectObject", mem, old)
	gd("DeleteDC", mem)
}

// onto draws a picture of its own and copies it to a place on someone else's device
// context, such as a list's or a button's. Its places start at that place's top left
// corner. A list on Windows paints through a buffer whose origin isn't the corner, and
// GDI+ loses that origin, so nothing is ever drawn straight onto such a context.
func (c *canvas) onto(dc uintptr, r winRect, scale float64, draw func(w, h float64)) {
	w, h := r.r-r.l, r.b-r.t
	if w <= 0 || h <= 0 {
		return
	}
	bmp := gd("CreateCompatibleBitmap", dc, uintptr(w), uintptr(h))
	c.on(bmp, scale, float64(h)/scale, func() { draw(float64(w)/scale, float64(h)/scale) })
	copyFrom(bmp, dc, 0, 0, w, h, r.l, r.t)
	gd("DeleteObject", bmp)
}

func (c *canvas) dropFonts() {
	for _, f := range c.fonts {
		gd("DeleteObject", f)
	}
	c.fonts = map[string]uintptr{}
}

func (c *canvas) dropBrushes() {
	for _, b := range c.brushes {
		gd("DeleteObject", b)
	}
	c.brushes = map[uint32]uintptr{}
}

func (c *canvas) hidden(y0, y1 float64) bool { return c.dry || y1 < c.top || y0 > c.bot }

func (c *canvas) px(v float64) int32 { return int32(math.Round(v * c.s)) }

// rect fills a solid box.
func (c *canvas) rect(x, y, w, h float64, k uint32) {
	if c.hidden(y, y+h) {
		return
	}
	b := c.brushes[k]
	if b == 0 {
		if c.brushes == nil {
			c.brushes = map[uint32]uintptr{}
		}
		b = gd("CreateSolidBrush", colorRef(k))
		c.brushes[k] = b
	}
	c.gdi()
	r := winRect{c.px(x), c.px(y), c.px(x + w), c.px(y + h)}
	r.r, r.b = max(r.r, r.l+1), max(r.b, r.t+1)
	procFillRect.Call(c.dc, uintptr(unsafe.Pointer(&r)), b)
}

func solid(k uintptr) uintptr {
	var b uintptr
	gp("CreateSolidFill", k, uintptr(unsafe.Pointer(&b)))
	return b
}

func (c *canvas) pen(k uintptr, w float64, dash ...float32) uintptr {
	var p uintptr
	gp("CreatePen1", k, f32(w*c.s), 2, uintptr(unsafe.Pointer(&p)))
	gp("SetPenLineJoin", p, 2)
	if len(dash) > 0 {
		gp("SetPenDashArray", p, uintptr(unsafe.Pointer(&dash[0])), uintptr(len(dash)))
	} else {
		gp("SetPenLineCap197819", p, 2, 2, 0)
	}
	return p
}

// box draws a rounded box. fill and edge are argb colors, and 0 leaves one out.
func (c *canvas) box(x, y, w, h, r float64, fill, edge uintptr, edgeW float64) {
	if c.hidden(y, y+h) || w <= 0 || h <= 0 {
		return
	}
	if edge != 0 { // keep the edge inside the box
		x, y, w, h = x+edgeW/2, y+edgeW/2, w-edgeW, h-edgeW
	}
	r = min(r, w/2, h/2)
	c.shape()
	var p uintptr
	gp("CreatePath", 0, uintptr(unsafe.Pointer(&p)))
	d := 2 * r * c.s
	x, y, w, h = x*c.s, y*c.s, w*c.s, h*c.s
	if d < 1 {
		gp("AddPathRectangle", p, f32(x), f32(y), f32(w), f32(h))
	} else {
		gp("AddPathArc", p, f32(x), f32(y), f32(d), f32(d), f32(180), f32(90))
		gp("AddPathArc", p, f32(x+w-d), f32(y), f32(d), f32(d), f32(270), f32(90))
		gp("AddPathArc", p, f32(x+w-d), f32(y+h-d), f32(d), f32(d), f32(0), f32(90))
		gp("AddPathArc", p, f32(x), f32(y+h-d), f32(d), f32(d), f32(90), f32(90))
		gp("ClosePathFigure", p)
	}
	if fill != 0 {
		b := solid(fill)
		gp("FillPath", c.g, b, p)
		gp("DeleteBrush", b)
	}
	if edge != 0 {
		pn := c.pen(edge, edgeW)
		gp("DrawPath", c.g, pn, p)
		gp("DeletePen", pn)
	}
	gp("DeletePath", p)
}

func (c *canvas) circle(x, y, r float64, k uintptr) {
	if c.hidden(y-r, y+r) {
		return
	}
	c.shape()
	b := solid(k)
	gp("FillEllipse", c.g, b, f32((x-r)*c.s), f32((y-r)*c.s), f32(2*r*c.s), f32(2*r*c.s))
	gp("DeleteBrush", b)
}

func (c *canvas) ring(x, y, r, w float64, k uintptr) {
	if c.hidden(y-r, y+r) {
		return
	}
	c.shape()
	p := c.pen(k, w)
	gp("DrawEllipse", c.g, p, f32((x-r)*c.s), f32((y-r)*c.s), f32(2*r*c.s), f32(2*r*c.s))
	gp("DeletePen", p)
}

func (c *canvas) scaled(pp []pt) []float32 {
	o := make([]float32, 0, len(pp)*2)
	for _, p := range pp {
		o = append(o, float32(p.x*c.s), float32(p.y*c.s))
	}
	return o
}

func (c *canvas) line(k uintptr, w float64, pp []pt, dash ...float32) {
	if c.dry || len(pp) < 2 {
		return
	}
	c.shape()
	p, a := c.pen(k, w, dash...), c.scaled(pp)
	gp("DrawLines", c.g, p, uintptr(unsafe.Pointer(&a[0])), uintptr(len(pp)))
	gp("DeletePen", p)
}

func (c *canvas) poly(k uintptr, pp []pt) {
	if c.dry || len(pp) < 3 {
		return
	}
	c.shape()
	b, a := solid(k), c.scaled(pp)
	gp("FillPolygon", c.g, b, uintptr(unsafe.Pointer(&a[0])), uintptr(len(pp)), 0)
	gp("DeleteBrush", b)
}

// polyFade fills a shape with a fade from a at top to b at bot.
func (c *canvas) polyFade(pp []pt, top, bot float64, a, b uintptr) {
	if c.dry || len(pp) < 3 {
		return
	}
	c.shape()
	r := [4]float32{0, float32(top*c.s) - 1, 100, float32((bot-top)*c.s) + 2}
	var br uintptr
	gp("CreateLineBrushFromRect", uintptr(unsafe.Pointer(&r)), a, b, 1, 0, uintptr(unsafe.Pointer(&br)))
	q := c.scaled(pp)
	gp("FillPolygon", c.g, br, uintptr(unsafe.Pointer(&q[0])), uintptr(len(pp)), 0)
	gp("DeleteBrush", br)
}

// crossed is where two boxes (left, top, right, bottom) overlap.
func crossed(a, b [4]int32) [4]int32 {
	o := [4]int32{max(a[0], b[0]), max(a[1], b[1]), min(a[2], b[2]), min(a[3], b[3])}
	if o[2] <= o[0] || o[3] <= o[1] {
		return [4]int32{}
	}
	return o
}

// clip limits everything f draws to one box.
func (c *canvas) clip(x, y, w, h float64, f func()) {
	was, on, top, bot := c.box4, c.clipped, c.top, c.bot
	b := [4]int32{c.px(x), c.px(y), c.px(x + w), c.px(y + h)}
	if on {
		b = crossed(b, was)
	}
	c.top, c.bot = max(top, y), min(bot, y+h)
	c.setClip(b, true)
	f()
	c.setClip(was, on)
	c.top, c.bot = top, bot
}

func (c *canvas) setClip(b [4]int32, on bool) {
	c.gdi()
	c.box4, c.clipped = b, on
	if !on {
		b = [4]int32{-30000, -30000, 30000, 30000}
	}
	b = simClip(c, b)
	gp("SetClipRect", c.g, f32(float64(b[0])), f32(float64(b[1])), f32(float64(b[2]-b[0])), f32(float64(b[3]-b[1])), 0)
	c.clipDC()
}

func (c *canvas) clipDC() {
	if !c.clipped {
		gd("SelectClipRgn", c.dc, 0)
		return
	}
	b := c.box4
	r := gd("CreateRectRgn", uintptr(b[0]), uintptr(b[1]), uintptr(b[2]), uintptr(b[3]))
	gd("SelectClipRgn", c.dc, r)
	gd("DeleteObject", r)
}

// shape goes before anything GDI+ draws, and gdi before anything GDI draws. On Windows,
// GDI+ takes over the context it draws on: it changes the origin and the clip, and only
// puts them back when it's deleted. So nothing here saves and restores the context
// itself, and GDI gets its own settings again after every run of shapes.
func (c *canvas) shape() {
	c.shapes = true
	simShape(c)
}

func (c *canvas) gdi() {
	if c.shapes {
		c.shapes = false
		gp("Flush", c.g, 1)
		gd("SetViewportOrgEx", c.dc, 0, 0, 0)
		c.clipDC()
	}
}

// measured runs draw without drawing anything and returns how tall it was.
func (c *canvas) measured(draw func() float64) float64 {
	was := c.dry
	c.dry = true
	defer func() { c.dry = was }()
	return draw()
}

const (
	hanBody = "Microsoft YaHei UI"
	hanBold = "Microsoft YaHei UI Bold"
)

// Measure and draw Han text with YaHei. Other glyphs missing from the
// heading faces retain the existing Segoe UI fallback.
func face(name, s string) string {
	if strings.IndexFunc(s, isHan) >= 0 {
		if name == body {
			return hanBody
		}
		return hanBold
	}
	if name != disp && name != mid {
		return name
	}
	for _, r := range s {
		if r > 0xFF && !strings.ContainsRune("‘’“”–—…•", r) {
			return semi
		}
	}
	return name
}

func (c *canvas) font(name string, size float64) uintptr {
	key := name + string(rune(int(size*10)))
	if f := c.fonts[key]; f != 0 {
		return f
	}
	if c.fonts == nil {
		c.fonts = map[string]uintptr{}
	}
	weight := uintptr(400)
	if name == hanBold {
		name = hanBody
		weight = 700
	} else if name == semi {
		weight = 600
	}
	f := gd("CreateFontW", uintptr(uint32(-c.px(size))), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wstr(name))))
	c.fonts[key] = f
	return f
}

func (c *canvas) width(s, name string, size float64) float64 {
	u, err := syscall.UTF16FromString(s)
	if err != nil || len(u) < 2 {
		return 0
	}
	gd("SelectObject", c.dc, c.font(face(name, s), size))
	var sz [2]int32
	gd("GetTextExtentPoint32W", c.dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	return float64(sz[0]) / c.s
}

const (
	left = iota
	center
	right
)

// text draws s with its baseline at y and returns its width.
func (c *canvas) text(s string, x, y float64, name string, size float64, k uint32, align ...int) float64 {
	w := c.width(s, name, size)
	if w == 0 || c.hidden(y-size, y+size/2) {
		return w
	}
	if len(align) > 0 {
		x -= w * float64(align[0]) / 2
	}
	c.gdi()
	gd("SetTextColor", c.dc, colorRef(k))
	u, _ := syscall.UTF16FromString(s)
	gd("ExtTextOutW", c.dc, uintptr(c.px(x)), uintptr(c.px(y)), 0, 0, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), 0)
	return w
}

// cut shortens s with an ellipsis until it fits in w.
func (c *canvas) cut(s string, w float64, name string, size float64) string {
	if c.width(s, name, size) <= w+.01 { // room for rounding, when w is the text's own width
		return s
	}
	r := []rune(s)
	for len(r) > 1 && c.width(string(r)+"…", name, size) > w {
		r = r[:len(r)-1]
	}
	return strings.TrimRight(string(r), " ") + "…"
}

// fit is text that never runs past w.
func (c *canvas) fit(s string, x, y, w float64, name string, size float64, k uint32, align ...int) float64 {
	return c.text(c.cut(s, w, name, size), x, y, name, size, k, align...)
}

// lines breaks s into lines no wider than w. Long words and paths continue on the next line.
func (c *canvas) lines(s string, w float64, name string, size float64) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		r := []rune(strings.TrimSpace(para))
		for len(r) > 0 {
			// Measure with the same face used to draw each resulting line. Keep
			// Latin words together and allow breaks between Chinese characters.
			n := sort.Search(len(r), func(i int) bool { return c.width(string(r[:i+1]), name, size) > w })
			if n < len(r) {
				last := max(1, n)
				for n > 0 && !lineBreak(r[n-1], r[n]) {
					n--
				}
				if n == 0 { // a single long path or name
					n = last
				}
			}
			out = append(out, strings.TrimSpace(string(r[:n])))
			r = r[n:]
			for len(r) > 0 && unicode.IsSpace(r[0]) {
				r = r[1:]
			}
		}
	}
	return out
}

func isHan(r rune) bool { return r > 0x2fff && unicode.Is(unicode.Han, r) }

func lineBreak(prev, next rune) bool {
	if strings.ContainsRune("（《【“‘", prev) || strings.ContainsRune("。，、！？：；）》】”’…", next) {
		return false
	}
	return unicode.IsSpace(prev) || unicode.IsSpace(next) || isHan(prev) || isHan(next) || strings.ContainsRune("。，、！？：；）》】”’", prev)
}

// wrap draws s over as many lines as it needs, lead apart, and returns the last
// baseline. With nothing to draw it returns y - lead.
func (c *canvas) wrap(s string, x, y, w float64, name string, size, lead float64, k uint32) float64 {
	y -= lead
	for _, ln := range c.lines(s, w, name, size) {
		y += lead
		c.text(ln, x, y, name, size, k)
	}
	return y
}

// Marks, drawn as lines so a state never depends on color alone.

func (c *canvas) tick(x, y, s, w float64, k uintptr) {
	if !c.hidden(y-s, y+s) {
		c.line(k, w, []pt{{x - s, y + s*.05}, {x - s*.25, y + s*.72}, {x + s, y - s*.68}})
	}
}

// alert is a triangle with an exclamation mark, on background bg.
func (c *canvas) alert(x, y, s float64, k, bg uintptr) {
	if c.hidden(y-s, y+s) {
		return
	}
	c.poly(k, []pt{{x, y - s}, {x + s*1.1, y + s}, {x - s*1.1, y + s}})
	c.line(bg, s*.2, []pt{{x, y - s*.3}, {x, y + s*.28}})
	c.circle(x, y+s*.65, s*.13, bg)
}
