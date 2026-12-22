package main

import (
	"bytes"
	"compress/flate"
	_ "embed"
	"hash/fnv"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// ---- Clue 2: Microsoft's public app list ----

// winget.dat is a trimmed copy of the community app list behind Windows' winget command
// (https://github.com/microsoft/winget-pkgs, MIT License, Copyright (c) Microsoft
// Corporation; the notice is in licenses/winget-pkgs.txt). It holds app names and the
// kind their tags and descriptions point to, and none of the descriptions themselves.
// It's read from inside the .exe, so nothing is looked up online. winget_gen.go rebuilds it.
//
//go:embed winget.dat
var wingetData []byte

type listedApp struct {
	company uint16 // a short fingerprint of who makes it
	kind    string
	votes   int // 2 when the app's tags and its description agree
}

var wingetApps = sync.OnceValue(func() map[string][]listedApp { return readAppList(wingetData) })

// The list is one app a line, sorted by name: name, company, kind and votes. A name
// shared by several apps has several lines.
func readAppList(data []byte) map[string][]listedApp {
	raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(data)))
	if err != nil {
		return nil
	}
	lines := strings.Split(string(raw), "\n")
	out := make(map[string][]listedApp, len(lines))
	for _, line := range lines {
		p := strings.Split(line, "\t")
		if len(p) != 4 {
			continue
		}
		c, _ := strconv.ParseUint(p[1], 36, 16)
		k, _ := strconv.Atoi(p[2])
		if k < 0 || k >= len(kindTable) {
			continue
		}
		out[p[0]] = append(out[p[0]], listedApp{uint16(c), kindTable[k].kind, len(p[3])})
	}
	return out
}

// companyPrint shortens a company name to compare it. Only the first word that sets it
// apart counts, since "Mozilla" and "Mozilla Corporation" are the same company.
func companyPrint(s string) uint16 {
	key := companyKey(s)
	if key == "" {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.Fields(key)[0]))
	return uint16(h.Sum32())
}

// listClue looks the folder's owner up by its whole name. A guessed owner is never
// looked up, and the company has to match when it's known, because unrelated apps
// share names: there are two programs called Insomnia, and one is for keeping a PC awake.
func listClue(f *Folder) []kindClue {
	if !f.Identified || f.Owner == "" || f.kb != nil && f.kb.Group {
		return nil
	}
	company := maker(f)
	if ownApp(f) && f.app.Publisher != "" {
		company = f.app.Publisher
	}
	if out := lookUpKind(wingetApps(), f.Owner, company, f.kb != nil); out != nil || !ownApp(f) {
		return out
	}
	return lookUpKind(wingetApps(), f.app.Name, company, f.kb != nil)
}

var nameEnding = regexp.MustCompile(`(?i)[\s-]+((32|64)-?bit|x64|x86|\d{1,4})$`)

// plainName is an app's name without its version or build: Sublime Text 4, calibre 64bit.
func plainName(s string) string {
	s = cleanName(s)
	for {
		short := nameEnding.ReplaceAllString(s, "")
		if short == s || len(norm(short)) < 4 {
			return s
		}
		s = short
	}
}

func lookUpKind(list map[string][]listedApp, name, company string, wellKnown bool) []kindClue {
	key := norm(plainName(name))
	if len(key) < 2 {
		return nil
	}
	apps, most := list[key], 2
	if print := companyPrint(company); print != 0 {
		var same []listedApp
		for _, a := range apps {
			if a.company == print {
				same = append(same, a)
			}
		}
		apps = same
	} else if !wellKnown && len(distinctive(tokens(name))) < 2 {
		// One word and no company to check it against isn't much to go on.
		most = 1
	}
	if len(apps) == 0 {
		return nil
	}
	best := apps[0]
	for _, a := range apps[1:] {
		if family(a.kind) != family(best.kind) {
			return nil
		}
		if a.votes > best.votes {
			best = a
		}
	}
	return []kindClue{{kind: best.kind, votes: min(best.votes, most), from: fromList}}
}
