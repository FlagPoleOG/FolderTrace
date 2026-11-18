package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestCompanyMatching(t *testing.T) {
	if companyKey("Ubisoft Entertainment SA") != "ubisoft" || companyKey("Riot Games, Inc.") != "riot" || companyKey("Electronic Arts Inc.") != "electronic arts" {
		t.Error("companyKey")
	}
	// Runtime and SDK makers sign files inside everyone's programs, so they never name a folder.
	if maker(&Folder{Signer: "Microsoft Corporation", Company: "Microsoft Corporation"}) != "" {
		t.Error("Microsoft-signed parts shouldn't name a folder")
	}
	if maker(&Folder{Signer: "Valve Corp.", Company: "Kinetic Games"}) != "Kinetic Games" {
		t.Error("a game's own company should win over Valve's signed steam_api")
	}

	now := time.Now()
	inv := &Inventory{Apps: []App{{Name: "Ubisoft Connect", Publisher: "Ubisoft", Source: sourceInstalled, Paths: []string{`C:\Program Files (x86)\Ubisoft\Ubisoft Game Launcher`}}}}

	// Signed by the same company as an installed launcher, and the product names match.
	f := &Folder{Name: "UbiCtx", Rel: `Local\UbiCtx`, Root: "Local", Path: `C:\x\Local\UbiCtx`, Files: 4, Size: 1 << 20,
		Newest: now.AddDate(-1, 0, 0), Exes: []string{`C:\x\Local\UbiCtx\upc.exe`}, Signer: "Ubisoft Entertainment SA", Product: "Ubisoft Connect"}
	Classify(f, inv, now)
	if f.Verdict != VerdictInUse || f.Owner != "Ubisoft Connect" {
		t.Errorf("same company and product: got %v / %q (%s)", f.Verdict, f.Owner, f.Why)
	}

	// Same company, different product: an old game folder isn't called leftover while the launcher is installed.
	g := &Folder{Name: "zx81q", Rel: `Local\zx81q`, Root: "Local", Path: `C:\x\Local\zx81q`, Files: 4, Size: 1 << 20,
		Newest: now.AddDate(-2, 0, 0), Exes: []string{`C:\x\Local\zx81q\game.exe`}, Signer: "Ubisoft Entertainment SA", Product: "Far Cry"}
	Classify(g, inv, now)
	if g.Verdict != VerdictUnsure || g.Owner == "" || g.Owner == "Unknown" {
		t.Errorf("same company only: got %v / %q (%s)", g.Verdict, g.Owner, g.Why)
	}
}

func TestLookupQuery(t *testing.T) {
	f := &Folder{Name: "5lkt", Root: "Roaming", Rel: `Roaming\Electronic Arts\5lkt`, Path: `C:\Users\someone\AppData\Roaming\Electronic Arts\5lkt`, Signer: "Electronic Arts, Inc."}
	q := lookupQuery(f)
	if q != `"5lkt" Electronic Arts AppData Roaming folder` {
		t.Errorf("lookupQuery = %q", q)
	}
	if u := lookupURL(f); u[:26] != "https://duckduckgo.com/?q=" || strings.Contains(u, "someone") {
		t.Errorf("lookupURL = %q", u)
	}
	g := &Folder{Name: "zx81q", Root: "Local", Rel: `Local\zx81q`, Path: `C:\x\zx81q`, Signer: "Ubisoft Entertainment SA"}
	if q := lookupQuery(g); q != `"zx81q" AppData Local folder Ubisoft Entertainment SA` {
		t.Errorf("lookupQuery with maker = %q", q)
	}
}

func TestSavesSurviveADamagedFile(t *testing.T) {
	dir := t.TempDir()
	m := Marks{`local\x`: {Right: true}}
	if err := SaveMarks(dir, m); err != nil {
		t.Fatal(err)
	}
	// Simulate a power cut while the main file was being written.
	if err := os.WriteFile(marksPath(dir), []byte(`{"local\x`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := LoadMarks(dir); !got[`local\x`].Right {
		t.Errorf("marks were lost: %+v", got)
	}
}
