package main

import "strings"

// ---- Windows' records of programs that have run ----
//
// Windows keeps several lists of programs it has run, all readable without admin rights
// and all kept on this PC. FolderTrace reads only the program paths from them.

// ranProgram is one program Windows remembers running.
type ranProgram struct {
	Path     string // the .exe, as a full path
	Friendly string // the name it gave itself, if the list keeps one
}

// rot13 undoes the letter shift UserAssist uses to hide its names.
func rot13(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return 'a' + (r-'a'+13)%26
		case r >= 'A' && r <= 'Z':
			return 'A' + (r-'A'+13)%26
		}
		return r
	}, s)
}

// knownFolderIDs are the folder IDs UserAssist writes in place of common paths.
var knownFolderIDs = map[string]string{
	"{6d809377-6af0-444b-8957-a3773f02200e}": "ProgramFiles",
	"{7c5a40ef-a0fb-4bfc-874a-c0f2e0b9fa8e}": "ProgramFiles(x86)",
	"{f38bf404-1d43-42f2-9305-67de0b28fc23}": "windir",
	"{1ac14e77-02e7-4e5d-b744-2eb1ae5198b7}": "", // System32: never an app's data
	"{d65231b0-b2f1-4857-a4ce-a8e7c6ea7d27}": "", // SysWOW64
}

// userAssistPath turns a decoded UserAssist name into a full .exe path, or "" when it
// isn't one: shortcuts, Store app IDs and counters are skipped.
func userAssistPath(name string, env func(string) string) string {
	if !strings.HasSuffix(strings.ToLower(name), ".exe") {
		return ""
	}
	if strings.HasPrefix(name, "{") {
		end := strings.Index(name, "}")
		if end < 0 {
			return ""
		}
		v, ok := knownFolderIDs[strings.ToLower(name[:end+1])]
		if !ok || v == "" {
			return ""
		}
		base := env(v)
		if base == "" {
			return ""
		}
		return base + name[end+1:]
	}
	if len(name) < 3 || name[1] != ':' || name[2] != '\\' {
		return ""
	}
	return name
}

// compatStorePath checks a Compatibility Assistant entry, which is already a full path.
func compatStorePath(name string) string {
	if !strings.HasSuffix(strings.ToLower(name), ".exe") || len(name) < 3 || name[1] != ':' {
		return ""
	}
	return name
}

// mergeRan keeps one entry per program, preferring one that has a friendly name.
func mergeRan(lists ...[]ranProgram) []ranProgram {
	idx := map[string]int{}
	var out []ranProgram
	for _, l := range lists {
		for _, p := range l {
			key := strings.ToLower(p.Path)
			if i, ok := idx[key]; ok {
				if out[i].Friendly == "" {
					out[i].Friendly = p.Friendly
				}
				continue
			}
			idx[key] = len(out)
			out = append(out, p)
		}
	}
	return out
}
