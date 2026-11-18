package main

import "testing"

func TestLauncherParsing(t *testing.T) {
	yaml := "product_install_full_path: \"C:/Riot Games/VALORANT/live\"\nproduct_install_root: \"C:/Riot Games\"\n"
	if got := riotInstallPath(yaml); got != `C:\Riot Games\VALORANT\live` && got != "C:/Riot Games/VALORANT/live" {
		t.Errorf("riotInstallPath = %q", got)
	}
	a, b := "C:/Program Files (x86)/Diablo IV", "D:/Games/Overwatch"
	db := []byte("\x0a\x0aprometheus\x1a" + string(rune(len(a))) + a + "\x22\x04enUS\x2a" + string(rune(len(b))) + b + "\x00\x01junk C:x")
	got := installPathsIn(db)
	if len(got) != 2 || filepathBase(got[0]) != "Diablo IV" || filepathBase(got[1]) != "Overwatch" {
		t.Fatalf("installPathsIn = %q", got)
	}
}

func filepathBase(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return p
}
