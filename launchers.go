package main

import (
	"path/filepath"
	"strings"
)

// Readers for game launchers' own records of what they installed. Each one only reads
// files and registry keys the launcher keeps on this PC.

const (
	sourceUbisoft   = "your Ubisoft Connect library"
	sourceEA        = "your EA app library"
	sourceRiot      = "your Riot Client games"
	sourceBattleNet = "your Battle.net library"
	sourceXbox      = "your Xbox app games"
)

// riotInstallPath reads product_install_full_path from a Riot product_settings.yaml.
func riotInstallPath(text string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if v, ok := strings.CutPrefix(line, "product_install_full_path:"); ok {
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			return filepath.FromSlash(v)
		}
	}
	return ""
}

// installPathsIn pulls install folders out of Battle.net's product.db. It's a protobuf
// file, so each path is stored as a length byte followed by text like
// "C:/Program Files (x86)/Diablo IV". Only that exact length is read.
func installPathsIn(data []byte) []string {
	var out []string
	seen := map[string]bool{}
	for i := 1; i+2 < len(data); i++ {
		if data[i+1] != ':' || (data[i+2] != '/' && data[i+2] != '\\') {
			continue
		}
		c := data[i] | 0x20
		n := int(data[i-1])
		if c < 'a' || c > 'z' || n < 5 || n > 127 || i+n > len(data) {
			continue
		}
		raw := data[i : i+n]
		ok := true
		for _, b := range raw {
			ok = ok && b >= 0x20 && b < 0x7f
		}
		if !ok {
			continue
		}
		p := filepath.FromSlash(strings.TrimRight(string(raw), `/\ `))
		if seen[strings.ToLower(p)] {
			continue
		}
		seen[strings.ToLower(p)] = true
		out = append(out, p)
	}
	return out
}

// skipEAKeys are EA's own tools, not games.
var skipEAKeys = map[string]bool{"ea desktop": true, "ea core": true, "origin": true, "ea app": true, "eacorewebhelper": true}
