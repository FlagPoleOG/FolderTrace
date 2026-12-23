package main

import "strings"

// Canonical kind names are also used by winget, the English report and search.
// Keep the translations at the display boundary.
var kindKeys = map[string]string{
	kindPython:    "kind.Python",
	kindNode:      "kind.Node",
	kindDotNet:    "kind.DotNet",
	kindJava:      "kind.Java",
	kindRust:      "kind.Rust",
	kindGo:        "kind.Go",
	kindDocker:    "kind.Docker",
	kindWSL:       "kind.WSL",
	kindEditor:    "kind.Editor",
	kindDev:       "kind.Dev",
	kindGameDev:   "kind.GameDev",
	kindModels:    "kind.Models",
	kindAI:        "kind.AI",
	kindGame:      "kind.Game",
	kindUnity:     "kind.Unity",
	kindUnreal:    "kind.Unreal",
	kindLauncher:  "kind.Launcher",
	kindGameTools: "kind.GameTools",
	kindEmulator:  "kind.Emulator",
	kindBrowser:   "kind.Browser",
	kindChat:      "kind.Chat",
	kindEmail:     "kind.Email",
	kindMedia:     "kind.Media",
	kindRecording: "kind.Recording",
	kindAudio:     "kind.Audio",
	kindVideoEdit: "kind.VideoEdit",
	kindDesign:    "kind.Design",
	kind3D:        "kind.3D",
	kindOffice:    "kind.Office",
	kindReading:   "kind.Reading",
	kindPasswords: "kind.Passwords",
	kindVPN:       "kind.VPN",
	kindSecurity:  "kind.Security",
	kindCloud:     "kind.Cloud",
	kindBackup:    "kind.Backup",
	kindDownloads: "kind.Downloads",
	kindRemote:    "kind.Remote",
	kindVM:        "kind.VM",
	kindHardware:  "kind.Hardware",
	kindSystem:    "kind.System",
	kindShaders:   "kind.Shaders",
}

func kindText(kind string) string {
	if key, ok := kindKeys[kind]; ok {
		return tr(key)
	}
	return kind
}

var clueKeys = map[string]string{
	clueLog:      "source.clueLog",
	clueCrash:    "source.clueCrash",
	clueSettings: "source.clueSettings",
	clueShortcut: "source.clueShortcut",
}

func sourceText(id string) string {
	if key, ok := clueKeys[id]; ok {
		return tr(key)
	}
	if strings.HasPrefix(id, "source.") {
		return tr(id)
	}
	return id
}

// Descriptions supplied by FolderTrace can be translated. Names read from the
// user's files, installed programs and companies must pass through unchanged.
var ownerKeys = func() map[string]string {
	keys := make(map[string]string)
	for key, name := range english.Messages {
		if strings.HasPrefix(key, "owner.") {
			keys[name] = key
		}
	}
	return keys
}()

func (f *Folder) describe(name string) string {
	fromList := f.ownerFromList || f.kb != nil && f.kb.Owner == name
	shared := f.Verdict == VerdictWindows && (!f.Program || f.Loose || name == "Shared program files")
	unnamed := !f.Identified && !f.Guessed
	if fromList || shared || unnamed {
		if key, ok := ownerKeys[name]; ok {
			return tr(key)
		}
	}
	return name
}

func (f *Folder) ownerText() string { return f.describe(f.Owner) }

func (f *Folder) displayRel() string {
	if f.Loose {
		return strings.TrimSuffix(f.Rel, "(loose files)") + tr("owner.looseFiles")
	}
	return f.Rel
}

func confidenceText(value string) string {
	switch value {
	case "High", "Medium", "Low":
		return tr("confidence." + value)
	}
	return ""
}
