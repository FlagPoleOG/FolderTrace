package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestMapShowsEveryFolderOnce(t *testing.T) {
	for _, n := range []int{0, 1, 5, 24, 25, 60, 900} {
		var all []*Folder
		var total int64
		for i := 0; i < n; i++ {
			f := &Folder{Rel: fmt.Sprintf(`Local\App %d`, i), Owner: fmt.Sprint("App ", i), Size: int64(5_000_000_000 / (i*i + 1)), Verdict: Verdict(i % 4)}
			all = append(all, f)
			total += f.Size
		}
		all = append(all, &Folder{Rel: `Local\Nothing`, Verdict: VerdictEmpty}) // empty folders take no room
		ts := mapTiles(all)
		if len(ts) > mapMost {
			t.Errorf("%d folders: %d blocks, more than %d", n, len(ts), mapMost)
		}
		seen, size := map[*Folder]int{}, int64(0)
		for _, b := range ts {
			size += b.size
			if b.folder != nil {
				seen[b.folder]++
			}
			for _, f := range b.group {
				seen[f]++
				if (f.Verdict == VerdictLeftover) != b.left {
					t.Errorf("%d folders: %s is in the wrong group", n, f.Rel)
				}
			}
		}
		if len(seen) != n || size != total {
			t.Errorf("%d folders: map shows %d of them, %d of %d bytes", n, len(seen), size, total)
		}
		for f, k := range seen {
			if k != 1 {
				t.Errorf("%s is on the map %d times", f.Rel, k)
			}
		}
	}
}

func TestMapBlocksFillTheBoxWithoutOverlap(t *testing.T) {
	var all []*Folder
	for i := 0; i < 300; i++ {
		all = append(all, &Folder{Rel: fmt.Sprint(i), Size: int64(4_000_000_000 / (i + 1)), Verdict: Verdict(i % 4)})
	}
	ts := mapTiles(all)
	for _, box := range [][2]float64{{1180, 200}, {980, 130}, {2400, 320}, {300, 900}} {
		layoutTiles(ts, 24, 140, box[0], box[1])
		area := 0.0
		for i, a := range ts {
			area += a.w * a.h
			if a.w < 12 || a.h < 12 {
				t.Errorf("%v: block %d is only %.0f by %.0f", box, i, a.w, a.h)
			}
			if a.x < 23.9 || a.y < 139.9 || a.x+a.w > 24.1+box[0] || a.y+a.h > 140.1+box[1] {
				t.Errorf("%v: block %d runs outside the map", box, i)
			}
			for j, b := range ts[:i] {
				if math.Min(a.x+a.w, b.x+b.w)-math.Max(a.x, b.x) > .01 && math.Min(a.y+a.h, b.y+b.h)-math.Max(a.y, b.y) > .01 {
					t.Errorf("%v: blocks %d and %d overlap", box, i, j)
				}
			}
		}
		if math.Abs(area-box[0]*box[1]) > 1 {
			t.Errorf("%v: blocks cover %.0f, want %.0f", box, area, box[0]*box[1])
		}
	}
	layoutTiles(nil, 0, 0, 100, 100) // nothing to lay out is fine
	layoutTiles(ts, 0, 0, 100, -5)
}

func TestHeadline(t *testing.T) {
	if big, _ := headline(Summary{}, "AppData", false); big != "No results" {
		t.Error(big)
	}
	s := Summary{Folders: 1, Size: 1 << 30}
	if big, sub := headline(s, "Program Files", true); big != "Nothing in Program Files looks left over" || sub != FormatSize(1<<30)+" in 1 folder checked." {
		t.Error(big, sub)
	}
	s = Summary{Folders: 1200, LeftoverSize: 1 << 30}
	s.Counts[VerdictLeftover] = 4
	if big, sub := headline(s, "AppData", true); big != FormatSize(1<<30)+" in AppData looks left over" || sub != "4 of 1,200 folders. Read why before removing anything." {
		t.Error(big, sub)
	}
}

func TestTileName(t *testing.T) {
	for _, c := range []struct {
		f    Folder
		want string
	}{
		{Folder{Owner: "Windows", Rel: `Local\Temp`, Verdict: VerdictWindows}, "Temp"},
		{Folder{Owner: "NVIDIA graphics driver", Rel: `Local\NVIDIA`, Verdict: VerdictWindows}, "NVIDIA graphics driver"},
		{Folder{Owner: "Discord", Rel: `Local\Discord`}, "Discord"},
		{Folder{Rel: `Roaming\Thing`}, "Thing"},
	} {
		if got := tileName(&c.f); got != c.want {
			t.Errorf("%s: %q, want %q", c.f.Rel, got, c.want)
		}
	}
}

func TestChoosePalette(t *testing.T) {
	hc := hcPalette(0x000000, 0xFFFFFF, 0x1AEBFF, 0x000000)
	for _, c := range []struct {
		choice             string
		dim, sysDark, high bool
		want               palette
	}{
		{"auto", false, true, false, darkTheme}, {"auto", false, false, false, lightTheme}, {"", true, true, false, darkDim},
		{"light", false, true, false, lightTheme}, {"light", true, true, false, lightDim}, {"dark", false, false, false, darkTheme},
		{"light", true, false, true, hc},
	} {
		if got := choosePalette(c.choice, c.dim, c.sysDark, c.high, hc); got != c.want {
			t.Errorf("%+v picked the wrong colors", c)
		}
	}
}

// Every pair of colors that text is drawn in has to be easy to read (WCAG AA, 4.5 to 1).
func TestColorsAreReadable(t *testing.T) {
	for name, p := range map[string]palette{"dark": darkTheme, "light": lightTheme, "dark dim": darkDim, "light dim": lightDim,
		"high contrast": hcPalette(0x000000, 0xFFFFFF, 0x1AEBFF, 0x000000)} {
		for _, c := range []struct {
			what    string
			ink, on uint32
			least   float64
		}{
			{"headline", p.fieldInk, p.field, 4.5}, {"line under it", p.fieldSoft, p.field, 4.5},
			{"Windows block", p.fieldSoft, p.blockLow, 4.5}, {"in use block", p.fieldInk, p.blockHigh, 4.5},
			{"leftover block", p.field, p.fieldInk, 4.5},
			{"text", p.ink, p.bg, 4.5}, {"quiet text", p.muted, p.bg, 4.5}, {"text on the picked row", p.ink, p.tint, 4.5},
			{"quiet text on the picked row", p.muted, p.tint, 4.5}, {"card text", p.ink, p.surface, 4.5}, {"quiet card text", p.muted, p.surface, 4.5},
			{"bar text", p.muted, p.inset, 4.5}, {"error in the bar", p.bad, p.inset, 4.5},
			{"button", p.accentInk, p.accent, 4.5}, {"outlined button", p.accent, p.surface, 4.5},
			{"left over", p.warn, p.bg, 4.5}, {"left over on the picked row", p.warn, p.tint, 4.5}, {"left over on the card", p.warn, p.surface, 4.5},
			{"in use", p.good, p.bg, 4.5}, {"in use on the picked row", p.good, p.tint, 4.5}, {"in use on the card", p.good, p.surface, 4.5},
		} {
			if r := contrastRatio(c.ink, c.on); r < c.least {
				t.Errorf("%s, %s: %.2f to 1", name, c.what, r)
			}
		}
	}
}

func TestDimSettingIsSaved(t *testing.T) {
	dir := t.TempDir()
	if err := SaveSettings(dir, Settings{Theme: "auto", Dim: true}); err != nil {
		t.Fatal(err)
	}
	if got := LoadSettings(dir); !got.Dim || got.Theme != "auto" {
		t.Errorf("got %+v", got)
	}
}

// Everything is drawn on our own bitmaps, each time through a fresh device context. GDI+
// changes a context it draws on, and on real Windows not all of it was put back: words in
// lists moved, and once a kept context had lost its clip, old pages stayed on the screen.
func TestCanvasAlwaysStartsFresh(t *testing.T) {
	files, _ := filepath.Glob("*_windows.go")
	bad := regexp.MustCompile(`\.begin\(|"CreateFromHDC"|"SaveDC"|"RestoreDC"|"IntersectClipRect"`)
	for _, name := range files {
		if name == "canvas_windows.go" || name == "canvas_sim_windows.go" {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if m := bad.Find(data); m != nil {
			t.Errorf("%s uses %s; draw with on or onto", name, m)
		}
	}
	data, err := os.ReadFile("canvas_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(data), "c.begin("); n != 1 {
		t.Errorf("the canvas starts drawing in %d places, want only on", n)
	}
	for _, gone := range []string{"SaveDC", "RestoreDC"} {
		if strings.Contains(string(data), `"`+gone+`"`) {
			t.Errorf("the canvas uses %s, which GDI+ gets mixed up with", gone)
		}
	}
}
