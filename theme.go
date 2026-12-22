package main

import "math"

// The look the trace apps share: a field of the app's own color across the top,
// blue for FolderTrace, over a working area that's the same in all of them.
// Colors are 0xRRGGBB.

type palette struct {
	field, fieldInk, fieldSoft, fieldLine uint32 // the color field: ground, text, quiet text, outlines
	blockLow, blockHigh                   uint32 // blocks on the map: Windows' own a step darker, in use a step lighter
	bg, surface, inset, line, ink, muted  uint32 // the working area
	accent, accentInk, good, warn, bad    uint32
	tint                                  uint32 // behind the selected row
	dark, hc                              bool
}

var (
	darkGround = palette{
		bg: 0x0D1117, surface: 0x161D27, inset: 0x1F2834, line: 0x2B3545, ink: 0xE6E9EF, muted: 0xA3ADBD,
		good: 0x6FD6A6, warn: 0xF2A93B, bad: 0xFF8378, dark: true,
	}
	lightGround = palette{
		bg: 0xF3F5F8, surface: 0xFFFFFF, inset: 0xE8ECF1, line: 0xD5DCE4, ink: 0x0D1117, muted: 0x4C5868,
		good: 0x17744A, warn: 0x8A5200, bad: 0xB8301F,
	}
	darkTheme  = darkGround.with(0x1D5F88, 0xFFFFFF, 0x8CCBEC, 0x0D1117)
	lightTheme = lightGround.with(0x1D5F88, 0xFFFFFF, 0x1D5F88, 0xFFFFFF)
	// The Dim versions keep the layout and turn the field down.
	darkDim  = darkGround.with(0x0F2738, 0xEAF4FA, 0x8CCBEC, 0x0D1117)
	lightDim = lightGround.with(0xD3E6F1, 0x0C2C41, 0x1D5F88, 0xFFFFFF)
)

func (p palette) with(field, ink, accent, onAccent uint32) palette {
	p.field, p.fieldInk, p.accent, p.accentInk = field, ink, accent, onAccent
	p.fieldSoft, p.fieldLine = mix(field, ink, 0.87), mix(field, ink, 0.5)
	p.blockLow, p.blockHigh = mix(field, 0x000000, 0.22), mix(field, 0xFFFFFF, 0.15)
	if !p.fieldDark() {
		p.blockLow, p.blockHigh = mix(field, 0x000000, 0.12), mix(field, 0xFFFFFF, 0.5)
	}
	p.tint = mix(p.bg, accent, 0.09)
	if p.dark {
		p.tint = mix(p.bg, accent, 0.14)
	}
	return p
}

// fieldDark says whether the field is dark, which decides if Windows draws light
// or dark buttons in the title bar.
func (p palette) fieldDark() bool {
	return contrastRatio(p.field, 0xFFFFFF) > contrastRatio(p.field, 0x000000)
}

// choosePalette picks the colors: Windows High Contrast always wins, then the
// saved choice, then Windows' own app mode. dim turns the color field down.
func choosePalette(choice string, dim, sysDark, highContrast bool, hc palette) palette {
	if highContrast {
		return hc
	}
	dark := sysDark
	switch choice {
	case "light":
		dark = false
	case "dark":
		dark = true
	}
	switch {
	case dark && dim:
		return darkDim
	case dark:
		return darkTheme
	case dim:
		return lightDim
	}
	return lightTheme
}

// mix blends a toward b; f=0 gives a, f=1 gives b.
func mix(a, b uint32, f float64) uint32 {
	ch := func(s uint) uint32 {
		x, y := float64((a>>s)&0xFF), float64((b>>s)&0xFF)
		return uint32(math.Round(x+(y-x)*f)) << s
	}
	return ch(16) | ch(8) | ch(0)
}

// contrastRatio is the WCAG contrast ratio between two colors, 1 to 21.
func contrastRatio(a, b uint32) float64 {
	lum := func(rgb uint32) float64 {
		lin := func(v uint32) float64 {
			c := float64(v) / 255
			if c <= 0.03928 {
				return c / 12.92
			}
			return math.Pow((c+0.055)/1.055, 2.4)
		}
		return 0.2126*lin((rgb>>16)&0xFF) + 0.7152*lin((rgb>>8)&0xFF) + 0.0722*lin(rgb&0xFF)
	}
	la, lb := lum(a), lum(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// hcPalette maps Windows' High Contrast system colors onto the app's palette.
// A label never depends on color alone, there or anywhere: it always has a word
// or a shape too.
func hcPalette(win, text, hi, hiText uint32) palette {
	return palette{
		field: win, fieldInk: text, fieldSoft: text, fieldLine: text, blockLow: win, blockHigh: win,
		bg: win, surface: win, inset: win, line: text, ink: text, muted: text,
		accent: hi, accentInk: hiText, good: text, warn: text, bad: text, tint: win,
		dark: contrastRatio(win, 0xFFFFFF) > contrastRatio(win, 0x000000), hc: true,
	}
}
