package main

import (
	"strings"
	"testing"
)

func TestLanguageLayout(t *testing.T) {
	restoreLanguage(t)
	startGDIPlus()
	loadFonts()
	for _, dpi := range []int32{96, 144, 192} {
		u := &winUI{dpi: dpi}
		c := u.measuring()
		for _, lang := range []string{"en", "zh-CN"} {
			setLanguage(lang, "")
			check := func(s, font string, size, room float64) {
				t.Helper()
				if width := c.width(s, font, size); width > room+0.01 {
					t.Errorf("%s at %d DPI: %q needs %.1f, have %.1f", lang, dpi, s, width, room)
				}
			}
			// Minimum window size, allowing 24 pixels for the non-client frame.
			const field = 1040 - 24 - 2*edge
			for _, key := range []string{"scan.first", "scan.drives", "scan.app", "scan.program", "scan.check", "scan.new"} {
				text := tr(key)
				check(text, disp, c.fitSize(text, disp, 44, 22, field), field)
			}
			for v := VerdictInUse; v <= VerdictEmpty; v++ {
				check(v.display(), semi, 14, 166-26)
				if width := c.width(v.display(), semi, 14.5) + c.width(confidenceText("Medium"), body, 14.5); width > 340-40-22 {
					t.Errorf("%s at %d DPI: status and confidence %.1f", lang, dpi, width)
				}
			}
			for kind := range kindKeys {
				check(kindText(kind), semi, 13, 340-40-22)
			}
			check(tr("card.check"), body, 13.5, 340-40-180)
			check(tr("action.right"), semi, 14, 80-24)
			check(tr("action.wrong"), semi, 14, 84-24)
			labels := []string{"action.open", "action.lookup", "action.use"}
			var width float64
			for _, key := range labels {
				width += c.width(tr(key), semi, 14) + 8
			}
			if width+16 > 340-40 {
				t.Errorf("%s at %d DPI: card buttons need %.1f", lang, dpi, width+16)
			}
			for _, text := range []string{tr("advice.candidate", "Spotify"), tr("advice.uv"), tr("scan.privacy"), tr("reason.unreadable", tr("reason.noMatch")), strings.Repeat("很长的文件夹名称", 15)} {
				lines := c.lines(text, 300, semi, 15)
				for _, line := range lines {
					check(line, semi, 15, 300)
				}
				if strings.Join(strings.Fields(strings.Join(lines, "")), "") != strings.Join(strings.Fields(text), "") {
					t.Errorf("lost text at %d DPI: %q", dpi, lines)
				}
			}
		}
		gd("DeleteDC", u.measureDC)
		c.dropFonts()
	}
}
