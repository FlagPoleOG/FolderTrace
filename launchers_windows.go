//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func readUbisoft(inv *Inventory) {
	k, ok := openKey(syscall.HKEY_LOCAL_MACHINE, `SOFTWARE\Ubisoft\Launcher\Installs`, wow32Key)
	if !ok {
		return
	}
	defer syscall.RegCloseKey(k)
	for _, id := range subKeys(k) {
		s, ok := openKey(k, id, wow32Key)
		if !ok {
			continue
		}
		dir := filepath.Clean(filepath.FromSlash(regString(s, "InstallDir")))
		_ = syscall.RegCloseKey(s)
		if dir == "." || !exists(dir) {
			continue
		}
		inv.Apps = append(inv.Apps, App{Name: filepath.Base(dir), Publisher: "Ubisoft", Source: sourceUbisoft,
			Paths: []string{dir}, Aliases: folderAliases(dir)})
	}
}

func readEA(inv *Inventory) {
	for _, base := range []string{`SOFTWARE\Electronic Arts`, `SOFTWARE\EA Games`} {
		for _, view := range []uint32{wow32Key, wow64Key} {
			k, ok := openKey(syscall.HKEY_LOCAL_MACHINE, base, view)
			if !ok {
				continue
			}
			for _, game := range subKeys(k) {
				if skipEAKeys[strings.ToLower(game)] {
					continue
				}
				s, ok := openKey(k, game, view)
				if !ok {
					continue
				}
				dir := regString(s, "Install Dir")
				if dir == "" {
					dir = regString(s, "InstallDir")
				}
				_ = syscall.RegCloseKey(s)
				dir = filepath.Clean(dir)
				if dir == "." || !exists(dir) {
					continue
				}
				inv.Apps = append(inv.Apps, App{Name: game, Publisher: "Electronic Arts", Source: sourceEA,
					Paths: []string{dir}, Aliases: folderAliases(dir)})
			}
			_ = syscall.RegCloseKey(k)
		}
	}
}

func readRiot(inv *Inventory) {
	base := os.Getenv("ProgramData")
	if base == "" {
		return
	}
	files, _ := filepath.Glob(filepath.Join(base, "Riot Games", "Metadata", "*", "*.product_settings.yaml"))
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil || len(data) > 1<<20 {
			continue
		}
		dir := riotInstallPath(string(data))
		if dir == "" || !exists(dir) {
			continue
		}
		inv.Apps = append(inv.Apps, App{Name: filepath.Base(dir), Publisher: "Riot Games", Source: sourceRiot,
			Paths: []string{dir}, Aliases: folderAliases(dir)})
	}
}

func readBattleNet(inv *Inventory) {
	base := os.Getenv("ProgramData")
	if base == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(base, "Battle.net", "Agent", "product.db"))
	if err != nil || len(data) > 16<<20 {
		return
	}
	for _, dir := range installPathsIn(data) {
		if !exists(dir) || strings.Contains(strings.ToLower(dir), `\programdata\`) {
			continue
		}
		inv.Apps = append(inv.Apps, App{Name: filepath.Base(dir), Publisher: "Blizzard Entertainment", Source: sourceBattleNet,
			Paths: []string{dir}, Aliases: folderAliases(dir)})
	}
}

// readXbox lists games the Xbox app installed, which go in an XboxGames folder on each drive.
func readXbox(inv *Inventory) {
	for _, drive := range fixedDrives() {
		dirs, _ := os.ReadDir(filepath.Join(drive, "XboxGames"))
		for _, d := range dirs {
			if !d.IsDir() || strings.EqualFold(d.Name(), "GameSave") {
				continue
			}
			dir := filepath.Join(drive, "XboxGames", d.Name())
			inv.Apps = append(inv.Apps, App{Name: d.Name(), Source: sourceXbox, Paths: []string{dir},
				Aliases: folderAliases(dir)})
		}
	}
}
