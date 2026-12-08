package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf16"
)

// Startup setups that aren't installed programs, like a server started at boot by a
// scheduled task or a service wrapper, still say where they run from. These helpers read
// that out of task files, wrapper settings and the scripts they start.

var (
	taskExecRE    = regexp.MustCompile(`(?is)<Exec>(.*?)</Exec>`)
	taskCommandRE = regexp.MustCompile(`(?is)<Command>(.*?)</Command>`)
	taskArgsRE    = regexp.MustCompile(`(?is)<Arguments>(.*?)</Arguments>`)
	taskDirRE     = regexp.MustCompile(`(?is)<WorkingDirectory>(.*?)</WorkingDirectory>`)
	taskOffRE     = regexp.MustCompile(`(?is)<Settings>.*?<Enabled>\s*false\s*</Enabled>`)
	percentVarRE  = regexp.MustCompile(`%([A-Za-z0-9_()]+)%`)
	scriptArgRE   = regexp.MustCompile(`(?i)"([^"]+\.(?:ps1|cmd|bat|py|pyw|vbs|js))"|(\S+\.(?:ps1|cmd|bat|py|pyw|vbs|js))\b`)
	anyPathRE     = regexp.MustCompile(`(?i)[a-z]:\\[^\r\n"'<>|*?;]+`)
	winSWExecRE   = regexp.MustCompile(`(?is)<executable>(.*?)</executable>`)
)

// decodeText reads a file that may be UTF-16, as Task Scheduler writes them.
func decodeText(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		u := make([]uint16, 0, len(b)/2)
		for i := 2; i+1 < len(b); i += 2 {
			u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
		}
		return string(utf16.Decode(u))
	}
	return strings.TrimPrefix(string(b), "\ufeff")
}

func expandPercent(s string) string {
	return percentVarRE.ReplaceAllStringFunc(s, func(m string) string {
		if v := os.Getenv(m[1 : len(m)-1]); v != "" {
			return v
		}
		return m
	})
}

func unXML(s string) string {
	return strings.NewReplacer("&quot;", `"`, "&apos;", "'", "&lt;", "<", "&gt;", ">", "&amp;", "&").Replace(strings.TrimSpace(s))
}

// parseTask returns the command and arguments of every action in a task file, or
// nothing if the task is turned off.
func parseTask(text string) (cmds, args, dirs []string) {
	if taskOffRE.MatchString(text) {
		return nil, nil, nil
	}
	field := func(re *regexp.Regexp, block string) string {
		if m := re.FindStringSubmatch(block); m != nil {
			return expandPercent(unXML(m[1]))
		}
		return ""
	}
	for _, e := range taskExecRE.FindAllStringSubmatch(text, 8) {
		c := field(taskCommandRE, e[1])
		if c == "" {
			continue
		}
		cmds = append(cmds, c)
		args = append(args, field(taskArgsRE, e[1]))
		dirs = append(dirs, field(taskDirRE, e[1]))
	}
	return cmds, args, dirs
}

// scriptIn finds a script a command line starts, such as powershell -File x.ps1.
func scriptIn(args string) string {
	m := scriptArgRE.FindStringSubmatch(args)
	if m == nil {
		return ""
	}
	if m[1] != "" {
		return m[1]
	}
	return strings.Trim(m[2], `'`)
}

// existingDirs turns the paths mentioned in some text into folders that exist, walking
// up from files to their folder. Windows' own folders are left out.
func existingDirs(text string, exists func(string) (isDir bool, ok bool)) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range anyPathRE.FindAllString(text, 40) {
		p := strings.TrimRight(strings.TrimSpace(m), `\.,)`)
		for len(p) > 3 {
			if isDir, ok := exists(p); ok {
				if !isDir {
					p = filepath.Dir(p)
				}
				break
			}
			// "C:\Program Files\X\app.exe --flag" or a quoted path followed by text
			i := strings.LastIndexAny(p, ` \`)
			if i <= 2 {
				p = ""
				break
			}
			p = p[:i]
		}
		low := strings.ToLower(p)
		if len(p) <= 3 || strings.Contains(low, `\windows\`) || strings.HasSuffix(low, `\windows`) || seen[low] {
			continue
		}
		seen[low] = true
		out = append(out, p)
	}
	return out
}

// winSWExecutable reads the real program from a WinSW service wrapper's settings file.
func winSWExecutable(xmlText string) string {
	if m := winSWExecRE.FindStringSubmatch(xmlText); m != nil {
		return expandPercent(unXML(m[1]))
	}
	return ""
}
