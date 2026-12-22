package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The map: every folder as a block as big as the space it takes, so what's using
// the disk shows at a glance. Leftovers stand out as white folders.

// tile is one block on the map: a folder, or several small ones together.
type tile struct {
	folder     *Folder
	group      []*Folder // the small folders behind a grouped block
	left       bool      // a group of leftovers, not of everything else
	size       int64
	x, y, w, h float64
}

const (
	mapMost  = 34     // blocks at most, so each one stays big enough to read
	mapFloor = 0.0042 // the smallest share of the map a block gets
)

// mapTiles picks what goes on the map, biggest first. Folders too small to see get
// grouped, leftovers apart from the rest, so a pile of small leftovers still shows.
func mapTiles(all []*Folder) []tile {
	var fs []*Folder
	total := 0.0
	for _, f := range all {
		if f.Size > 0 {
			fs = append(fs, f)
			total += float64(f.Size)
		}
	}
	if total == 0 {
		return nil
	}
	sort.SliceStable(fs, func(i, j int) bool { return fs[i].Size > fs[j].Size })
	var out []tile
	var left, rest []*Folder
	var leftSize, restSize int64
	for _, f := range fs {
		if len(fs) <= mapMost-10 || len(out) < mapMost-2 && float64(f.Size) >= total*mapFloor {
			out = append(out, tile{folder: f, size: f.Size})
			continue
		}
		if f.Verdict == VerdictLeftover {
			left, leftSize = append(left, f), leftSize+f.Size
		} else {
			rest, restSize = append(rest, f), restSize+f.Size
		}
	}
	add := func(g []*Folder, size int64, isLeft bool) {
		if len(g) == 1 {
			out = append(out, tile{folder: g[0], size: size})
		} else if len(g) > 1 {
			out = append(out, tile{group: g, left: isLeft, size: size})
		}
	}
	add(rest, restSize, false)
	add(left, leftSize, true)
	sort.SliceStable(out, func(i, j int) bool { return out[i].size > out[j].size })
	return out
}

// layoutTiles gives each tile its place in a box, as close to square as it can.
// Tiles come biggest first. Small ones get a little more room than their share, so
// they can be seen and clicked, and a group gets enough for its label.
func layoutTiles(ts []tile, x, y, w, h float64) {
	total := 0.0
	for _, t := range ts {
		total += float64(t.size)
	}
	least := math.Max(mapFloor, 900/(w*h)) // about 30 by 30
	area := make([]float64, len(ts))
	sum := 0.0
	for i, t := range ts {
		floor := least
		if t.group != nil {
			floor = 0.04
		}
		area[i] = math.Max(float64(t.size), total*floor)
		sum += area[i]
	}
	idx := make([]int, len(ts))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool { return area[idx[a]] > area[idx[b]] })
	if sum == 0 || w <= 0 || h <= 0 {
		return
	}
	scale := w * h / sum
	for i := 0; i < len(idx); {
		side := math.Min(w, h)
		best, row, n := math.Inf(1), 0.0, 0
		for j := i; j < len(idx); j++ {
			s := row + area[idx[j]]*scale
			th, worst := s/side, 0.0
			for k := i; k <= j; k++ {
				l := area[idx[k]] * scale / th
				worst = math.Max(worst, math.Max(th/l, l/th))
			}
			if worst > best {
				break
			}
			best, row, n = worst, s, j-i+1
		}
		th, at := row/side, 0.0
		for k := i; k < i+n; k++ {
			t := &ts[idx[k]]
			l := area[idx[k]] * scale / th
			if w >= h {
				t.x, t.y, t.w, t.h = x, y+at, th, l
			} else {
				t.x, t.y, t.w, t.h = x+at, y, l, th
			}
			at += l
		}
		if w >= h {
			x, w = x+th, w-th
		} else {
			y, h = y+th, h-th
		}
		i += n
	}
}

// tileName is the short name on a block. Windows' own folders all belong to
// Windows, so they go by their folder instead.
func tileName(f *Folder) string {
	if f.Owner == "" || f.Verdict == VerdictWindows && strings.EqualFold(f.Owner, "Windows") {
		_, name, ok := strings.Cut(f.Rel, `\`)
		if ok {
			return name
		}
		return f.Rel
	}
	return f.Owner
}

// headline is the answer at the top of the window, with a quieter line under it.
func headline(s Summary, where string, any bool) (big, sub string) {
	switch {
	case !any:
		return "No results", "Choose Scan again to try once more."
	case s.Counts[VerdictLeftover] == 0:
		return "Nothing in " + where + " looks left over", FormatSize(s.Size) + " in " + folders(s.Folders) + " checked."
	}
	return FormatSize(s.LeftoverSize) + " in " + where + " looks left over",
		commas(s.Counts[VerdictLeftover]) + " of " + folders(s.Folders) + ". Read why before removing anything."
}

func folders(n int) string {
	if n == 1 {
		return "1 folder"
	}
	return commas(n) + " folders"
}

func commas(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
