package main

// The drawing kit behind the look the trace apps share. Shapes go through GDI+,
// which smooths edges, and words and solid boxes through GDI, which is quicker.
// Positions are in 100% pixels and scaled to the screen here, so layout code
// never deals with DPI. Text is placed by its baseline.

import (
	_ "embed"
	"math"
	"strings"
	"syscall"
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
	s        float64 // scale: 1 at 100%, 2 at 200%
	dry      bool    // measuring only: work out sizes without drawing
	top, bot float64 // what's visible, so rows scrolled out of sight cost nothing
	fonts    map[string]uintptr
	brushes  map[uint32]uintptr
}

// begin points the canvas at a device context for one repaint. It has to be one of our
// own in memory: see onto for the rest.
func (c *canvas) begin(dc uintptr, scale, height float64) {
	if scale != c.s {
		c.dropFonts()
	}
	c.dc, c.s, c.top, c.bot = dc, scale, 0, height
	gd("SetBkMode", dc, 1)
	gd("SetTextAlign", dc, 24) // baseline
	gp("CreateFromHDC", dc, uintptr(unsafe.Pointer(&c.g)))
	gp("SetSmoothingMode", c.g, 4)
	gp("SetPixelOffsetMode", c.g, 4)
}

func (c *canvas) end() {
	gp("Flush", c.g, 1)
	gp("DeleteGraphics", c.g)
	c.g = 0
}

// onto draws a picture of its own and copies it to r on someone else's device context,
// such as a list's. Its places start at r's top left corner. A list on Windows paints
// through a buffer whose origin isn't the corner, and GDI+ sets that origin back to the
// corner while it draws, so words drawn straight onto the list's context land too low.
func (c *canvas) onto(dc uintptr, r winRect, scale float64, draw func(w, h float64)) {
	if r.w() <= 0 || r.h() <= 0 {
		return
	}
	was := c.dc
	mem := gd("CreateCompatibleDC", dc)
	bmp := gd("CreateCompatibleBitmap", dc, uintptr(r.w()), uintptr(r.h()))
	old := gd("SelectObject", mem, bmp)
	c.begin(mem, scale, float64(r.h())/scale)
	draw(float64(r.w())/scale, float64(r.h())/scale)
	c.end()
	gd("BitBlt", dc, uintptr(r.l), uintptr(r.t), uintptr(r.w()), uintptr(r.h()), mem, 0, 0, 0xCC0020)
	gd("SelectObject", mem, old)
	gd("DeleteObject", bmp)
	gd("SelectObject", mem, gd("GetStockObject", 13)) // let go of our font
	gd("DeleteDC", mem)
	c.dc = was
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
	gp("Flush", c.g, 1)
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
	b := solid(k)
	gp("FillEllipse", c.g, b, f32((x-r)*c.s), f32((y-r)*c.s), f32(2*r*c.s), f32(2*r*c.s))
	gp("DeleteBrush", b)
}

func (c *canvas) ring(x, y, r, w float64, k uintptr) {
	if c.hidden(y-r, y+r) {
		return
	}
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
	p, a := c.pen(k, w, dash...), c.scaled(pp)
	gp("DrawLines", c.g, p, uintptr(unsafe.Pointer(&a[0])), uintptr(len(pp)))
	gp("DeletePen", p)
}

func (c *canvas) poly(k uintptr, pp []pt) {
	if c.dry || len(pp) < 3 {
		return
	}
	b, a := solid(k), c.scaled(pp)
	gp("FillPolygon", c.g, b, uintptr(unsafe.Pointer(&a[0])), uintptr(len(pp)), 0)
	gp("DeleteBrush", b)
}

// polyFade fills a shape with a fade from a at top to b at bot.
func (c *canvas) polyFade(pp []pt, top, bot float64, a, b uintptr) {
	if c.dry || len(pp) < 3 {
		return
	}
	r := [4]float32{0, float32(top*c.s) - 1, 100, float32((bot-top)*c.s) + 2}
	var br uintptr
	gp("CreateLineBrushFromRect", uintptr(unsafe.Pointer(&r)), a, b, 1, 0, uintptr(unsafe.Pointer(&br)))
	q := c.scaled(pp)
	gp("FillPolygon", c.g, br, uintptr(unsafe.Pointer(&q[0])), uintptr(len(pp)), 0)
	gp("DeleteBrush", br)
}

// clip limits everything f draws to one box.
func (c *canvas) clip(x, y, w, h float64, f func()) {
	gp("Flush", c.g, 1)
	gp("SetClipRect", c.g, f32(x*c.s), f32(y*c.s), f32(w*c.s), f32(h*c.s), 0)
	gd("SaveDC", c.dc)
	gd("IntersectClipRect", c.dc, uintptr(c.px(x)), uintptr(c.px(y)), uintptr(c.px(x+w)), uintptr(c.px(y+h)))
	top, bot := c.top, c.bot
	c.top, c.bot = max(top, y), min(bot, y+h)
	f()
	c.top, c.bot = top, bot
	gp("Flush", c.g, 1)
	gd("RestoreDC", c.dc, ^uintptr(0))
	gp("ResetClip", c.g)
}

// measured runs draw without drawing anything and returns how tall it was.
func (c *canvas) measured(draw func() float64) float64 {
	was := c.dry
	c.dry = true
	defer func() { c.dry = was }()
	return draw()
}

// face swaps the heading fonts for Segoe UI when s has letters they lack, such
// as a game with a Japanese name.
func face(name, s string) string {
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
	if name == semi {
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
	gp("Flush", c.g, 1)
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

// lines breaks s into lines no wider than w. A single word that's too long is cut.
func (c *canvas) lines(s string, w float64, name string, size float64) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		ln := ""
		for _, wd := range strings.Fields(para) {
			t := strings.TrimSpace(ln + " " + wd)
			if ln != "" && c.width(t, name, size) > w {
				out = append(out, ln)
				ln = wd
			} else {
				ln = t
			}
		}
		if ln != "" {
			out = append(out, c.cut(ln, w, name, size))
		}
	}
	return out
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
