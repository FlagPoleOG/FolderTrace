package main

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Folder shapes copied from how real apps lay out AppData. Each line is:
//
//	folder | app ; company ; where it's listed ; what its program says it is | tag | files
//
// A tag of - means there isn't enough to go on, so no tag is the right answer. Files
// have a size after *, and {a,b} stands for several names. @90 on the folder makes it 90
// days old.

var sizeRE = regexp.MustCompile(`\*(\d+)([KMG]?)$`)

type shape struct {
	line, rel, want, about string
	app                    *App
}

var shapeSources = map[string]string{"pc": sourceInstalled, "steam": sourceSteam, "epic": sourceEpic, "gog": sourceGOG,
	"store": sourceStore, "path": sourcePath, "riot": sourceRiot, "bnet": sourceBattleNet, "xbox": sourceXbox, "ubi": sourceUbisoft,
	"ea": sourceEA, "programs": sourceUserProgs, "shortcut": sourceShortcut}

// build makes a shape's files. They're sparse, so a 7 GB cache takes no room.
func (f *fixture) build(line string) shape {
	f.t.Helper()
	p := strings.Split(line, "|")
	if len(p) != 4 {
		f.t.Fatalf("bad shape: %s", line)
	}
	for i := range p {
		p[i] = strings.TrimSpace(p[i])
	}
	s := shape{line: line, rel: p[0], want: p[2]}
	age := 5
	if i := strings.LastIndexByte(p[0], '@'); i > 0 {
		if days, err := strconv.Atoi(p[0][i+1:]); err == nil {
			s.rel, age = p[0][:i], days
		}
	}
	s.rel = strings.ReplaceAll(s.rel, `\ `, " ")
	if p[1] != "" {
		a := append(strings.Split(p[1], ";"), "", "", "")
		for i := range a {
			a[i] = strings.TrimSpace(a[i])
		}
		s.about = a[3]
		here := strings.HasSuffix(a[2], "*") // installed in this very folder
		a[2] = strings.TrimSuffix(a[2], "*")
		if a[2] != "" {
			s.app = &App{Name: a[0], Publisher: a[1], Source: shapeSources[a[2]]}
			if here {
				s.app.Paths = []string{f.path(s.rel)}
			}
			if i := strings.IndexByte(s.rel, '\\'); a[2] == "store" && i > 0 {
				s.app.Aliases = []string{filepath.Base(f.path(s.rel))}
			}
		}
	}
	for _, name := range strings.Fields(strings.ReplaceAll(p[3], `\ `, "\x00")) {
		name = strings.ReplaceAll(name, "\x00", " ")
		size := int64(1000)
		if m := sizeRE.FindStringSubmatch(name); m != nil {
			size, _ = strconv.ParseInt(m[1], 10, 64)
			size <<= map[string]uint{"": 0, "K": 10, "M": 20, "G": 30}[m[2]]
			name = sizeRE.ReplaceAllString(name, "")
		}
		names := []string{name}
		if a, rest, ok := strings.Cut(name, "{"); ok {
			list, end, _ := strings.Cut(rest, "}")
			names = nil
			for _, x := range strings.Split(list, ",") {
				names = append(names, a+x+end)
			}
		}
		for _, n := range names {
			f.sparse(s.rel+`\`+n, size, age)
		}
	}
	return s
}

// On Windows a truncate alone reserves actual disk space for the full file.
var makeSparse = func(path string) {}

func (f *fixture) sparse(rel string, size int64, ageDays int) {
	f.t.Helper()
	f.file(rel, 0, ageDays)
	if size >= 1<<20 {
		makeSparse(f.path(rel))
	}
	if err := os.Truncate(f.path(rel), size); err != nil {
		f.t.Fatal(err)
	}
	when := f.now.Add(-time.Duration(ageDays) * 24 * time.Hour)
	_ = os.Chtimes(f.path(rel), when, when)
}

var testSteam = buildSteamIndex([]steamGame{
	{Name: "Palworld", Type: "game", Dir: "Palworld", Exes: []string{"Palworld.exe"}},
	{Name: "ARC Raiders", Type: "game", Dir: "ARC Raiders", Exes: []string{`PioneerGame\Binaries\Win64\PioneerGame.exe`}},
	{Name: "RimWorld", Type: "game", Dir: "RimWorld", Exes: []string{"RimWorldWin64.exe"}},
	{Name: "VRChat", Type: "game", Dir: "VRChat", Exes: []string{"VRChat.exe"}},
	{Name: "Stardew Valley", Type: "game", Dir: "Stardew Valley", Exes: []string{"Stardew Valley.exe"}},
	{Name: "Factorio", Type: "game", Dir: "Factorio", Exes: []string{"bin/x64/factorio.exe"}},
	{Name: "ELDEN RING", Type: "game", Dir: "ELDEN RING", Exes: []string{"Game/eldenring.exe"}},
	{Name: "Baldur's Gate 3", Type: "game", Dir: "Baldurs Gate 3", Exes: []string{"bin/bg3.exe"}},
	{Name: "Valheim", Type: "game", Dir: "Valheim", Exes: []string{"valheim.exe"}},
	{Name: "VTube Studio", Type: "application", Dir: "VTube Studio", Exes: []string{"VTube Studio.exe"}},
	{Name: "Wallpaper Engine", Type: "application", Dir: "wallpaper_engine", Exes: []string{"launcher.exe"}},
	{Name: "Blender", Type: "application", Dir: "Blender", Exes: []string{"blender.exe"}},
})

// checkShapes scans each shape on its own and sorts the tags into right, wrong and none.
func checkShapes(t *testing.T, lines string) (right, wrong, none, blank int, report string) {
	t.Helper()
	oldDetails := programDetails
	defer func() { programDetails = oldDetails }()
	var b strings.Builder
	for _, line := range strings.Split(lines, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := newFixture(t)
		s := f.build(line)
		inv := &Inventory{Steam: testSteam}
		about := s.about
		if s.app != nil {
			if s.app.Paths == nil {
				s.app.Paths = []string{f.path(`Installed\` + s.app.Name)}
			}
			if s.app.Source != sourceStore && s.app.Source != sourcePath {
				_ = os.MkdirAll(s.app.Paths[0], 0o755)
			}
			inv.Apps = []App{*s.app}
			programDetails = func(string) string { return about }
		}
		var stop atomic.Bool
		var got *Folder
		for _, x := range Scan(f.roots, inv, &stop, nil, func(x *Folder) {
			if s.app == nil {
				x.About = about
			}
		}) {
			if x.Rel == s.rel {
				got = x
			}
		}
		if got == nil {
			t.Errorf("no row for %s", s.rel)
			continue
		}
		// The tag comes after the label and has no say in it.
		plain := &Folder{Path: got.Path, Root: got.Root, Rel: got.Rel, Name: got.Name}
		measure(plain, nil)
		Classify(plain, inv, time.Now())
		if plain.Verdict != got.Verdict || plain.Confidence != got.Confidence {
			t.Errorf("%s: %s/%s with a tag, %s/%s without", s.rel, got.Verdict, got.Confidence, plain.Verdict, plain.Confidence)
		}
		note := ""
		switch {
		case s.want == "-" && got.Kind == "":
			blank++
		case got.Kind == s.want:
			right++
		case got.Kind == "":
			none++
			note = "UNTAGGED"
		default:
			wrong++
			note = "WRONG"
		}
		if note != "" {
			fmt.Fprintf(&b, "%-8s %s: got %q, want %q (owner %q, %s)\n", note, s.rel, got.Kind, s.want, got.Owner, got.KindFrom)
		}
	}
	return right, wrong, none, blank, b.String()
}

func TestKindsNeedClearClues(t *testing.T) {
	inside := func(k string) kindClue { return kindClue{kind: k, strong: true, from: fromInside} }
	built := func(k string) kindClue { return kindClue{kind: k, votes: 1, backs: true, from: fromInside} }
	list := func(k string, n int) kindClue { return kindClue{kind: k, votes: n, from: fromList} }
	says := func(k string) kindClue { return kindClue{kind: k, votes: 1, from: fromProgram} }
	for _, c := range []struct {
		name  string
		clues []kindClue
		want  string
	}{
		{"nothing", nil, ""},
		{"strong contents alone", []kindClue{inside(kindPython)}, kindPython},
		{"one weak clue", []kindClue{list(kindChat, 1)}, ""},
		{"how it's built, alone", []kindClue{built(kindUnity)}, ""},
		{"two that agree", []kindClue{list(kindChat, 1), says(kindChat)}, kindChat},
		{"two that don't", []kindClue{list(kindChat, 2), says(kindMedia)}, ""},
		{"contents against a clear listing", []kindClue{inside(kindPython), list(kindDesign, 2)}, ""},
		{"contents that disagree", []kindClue{inside(kindPython), inside(kindEmail)}, ""},
		{"a CAD app made with Unity", []kindClue{built(kindUnity), list(kind3D, 2)}, kind3D},
		{"a launcher full of games", []kindClue{inside(kindGame), list(kindLauncher, 2)}, kindLauncher},
		{"the more exact name", []kindClue{inside(kindPython), list(kindDev, 2)}, kindPython},
		{"two exact names in one family", []kindClue{list(kindNode, 1), says(kindJava)}, kindDev},
		{"an engine and a listing", []kindClue{built(kindUnity), list(kindGame, 1)}, kindUnity},
	} {
		if got, _ := decideKind(c.clues); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAppListLookup(t *testing.T) {
	list := map[string][]listedApp{
		"insomnia": {{companyPrint("Kong"), kindDev, 2}, {companyPrint("Sleepless Labs"), kindSystem, 2}},
		"notely":   {{companyPrint("Notely Inc."), kindOffice, 2}},
	}
	kind := func(name, company string, known bool) string {
		if c := lookUpKind(list, name, company, known); len(c) > 0 {
			return fmt.Sprint(c[0].kind, " ", c[0].votes)
		}
		return ""
	}
	for _, c := range []struct{ name, company, want string }{
		{"Insomnia", "Kong", kindDev + " 2"}, // the right one of two
		{"Insomnia", "", ""},                 // could be either
		{"Insomnia", "Someone Else", ""},     // neither
		{"Notely 4.2 (x64)", "Notely", kindOffice + " 2"},
		{"Notely", "", kindOffice + " 1"}, // one word with no company needs a second clue
		{"Notely Extras", "Notely", ""},   // only whole names count
	} {
		if got := kind(c.name, c.company, false); got != c.want {
			t.Errorf("%s by %q: got %q, want %q", c.name, c.company, got, c.want)
		}
	}
	apps := wingetApps()
	if len(apps) < 5000 {
		t.Fatalf("only %d names in the app list", len(apps))
	}
	if len(wingetData) > 150<<10 {
		t.Errorf("the app list is %d KB. It's meant to stay small.", len(wingetData)>>10)
	}
	if readAppList([]byte("not a list")) != nil {
		t.Error("a damaged list should read as nothing")
	}
}

// uv's cache holds unpacked Python packages, and scipy's own test files end in .sav. That
// used to make the card say "Game saves".
func TestPackagesArentGameSaves(t *testing.T) {
	f := newFixture(t)
	f.sparse(`Local\uv\cache\archive-v0\a1\torch\torch.dll`, 900<<20, 1)
	f.sparse(`Local\uv\cache\archive-v0\a1\scipy\io\tests\data\x.sav`, 20<<10, 1)
	f.file(`Roaming\npm\node_modules\game-kit\saves\a.js`, 900, 1)
	f.file(`Roaming\SomeTool\Lib\site-packages\scipy\x.sav`, 900, 1)
	all := f.scan(&Inventory{Apps: []App{{Name: "uv", Source: sourcePath}}})
	x := want(t, all, `Local\uv`, VerdictInUse, "uv")
	if x.Saves || x.Contains() != "Cache and logs" || x.Breakdown() != "900 MB cache & logs" {
		t.Errorf("uv: saves %v, %q, inside %q", x.Saves, x.Contains(), x.Breakdown())
	}
	if x.Kind != kindPython || !strings.Contains(x.Advice, "uv cache clean") || !strings.Contains(x.Why, "Python packages") {
		t.Errorf("uv: %q %q %q", x.Kind, x.Why, x.Advice)
	}
	for _, rel := range []string{`Roaming\npm`, `Roaming\SomeTool`} {
		if all[rel].Saves {
			t.Errorf("%s has no saves", rel)
		}
	}
}

func TestRealSavesStillWarn(t *testing.T) {
	f := newFixture(t)
	f.file(`Local\Discovery\Saved\SaveGames\slot.sav`, 5000, 400)
	f.file(`Local\Discovery\Saved\Config\WindowsClient\GameUserSettings.ini`, 5000, 400)
	f.file(`Local\OddGame\cache\slot1.sav`, 5000, 400) // nothing says what this is, so warn
	f.file(`Roaming\Ledger\save\books.json`, 5000, 400)
	f.file(`Local\UnrealCache\Saved\Temp\slot1.sav`, 5000, 2)
	all := f.scan(&Inventory{})
	x := want(t, all, `Local\Discovery`, VerdictLeftover, "The Finals")
	if x.Contains() != "Game saves, settings" || x.Breakdown() != "5 KB game saves · 5 KB settings" && !strings.Contains(x.Breakdown(), "game saves") {
		t.Errorf("The Finals: %q, inside %q", x.Contains(), x.Breakdown())
	}
	const backup = "Don't remove this without a backup."
	for _, rel := range []string{`Local\Discovery`, `Local\OddGame`, `Roaming\Ledger`} {
		if !strings.HasPrefix(all[rel].Advice, backup) {
			t.Errorf("%s: %s", rel, all[rel].Advice)
		}
	}
	if got := all[`Roaming\Ledger`].Contains(); got != "Saved data" {
		t.Errorf("a save folder with nothing game-like in it: %q", got)
	}
	if !all[`Local\UnrealCache`].Saves {
		t.Error("an Unreal game's saves count wherever they are")
	}
}

func TestKindIsSearchedAndReported(t *testing.T) {
	a := &Folder{Rel: `Local\uv`, Owner: "uv", Kind: kindPython}
	b := &Folder{Rel: `Local\Other`, Owner: "Other"}
	if got := FilterFolders([]*Folder{a, b}, nil, "python", colSize, false, nil); len(got) != 1 || got[0] != a {
		t.Errorf("searching for a tag found %d folders", len(got))
	}
	if !strings.Contains(string(ReportCSV([]*Folder{a}, nil, time.Now())), "uv,"+kindPython) {
		t.Error("the report should say the kind")
	}
	if !strings.Contains(readNotice(), "Copyright (c) Microsoft Corporation") {
		t.Error("the app list has to carry its license notice")
	}
}

func readNotice() string {
	raw, _ := io.ReadAll(flate.NewReader(bytes.NewReader(wingetData)))
	return string(raw[:min(len(raw), 2000)])
}

// Every scan does this for every file, so it has to stay cheap.
func BenchmarkNote(b *testing.B) {
	parts := strings.Split("cache/archive-v0/a1b2c3/torch/include/aten/ops/x.h", "/")
	var s insides
	for i := 0; i < b.N; i++ {
		s.note(parts, "x.h", ".h", 1000)
	}
}
