//go:build genwinget

// Rebuilds winget.dat, the trimmed copy of Microsoft's public app list. It isn't part of
// the app. With a copy of the list in ../winget-pkgs:
//
//	git clone --depth 1 --no-checkout https://github.com/microsoft/winget-pkgs ../winget-pkgs
//	go run -tags genwinget . ../winget-pkgs > winget.new && mv winget.new winget.dat
//	go test ./...
package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

func init() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run -tags genwinget . path/to/winget-pkgs > winget.dat")
		os.Exit(2)
	}
	if err := generate(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func generate(repo string) error {
	names, err := exec.Command("git", "-C", repo, "-c", "core.quotepath=off", "ls-tree", "-r", "--name-only", "HEAD", "manifests").Output()
	if err != nil {
		return err
	}
	// Only the newest version of each app is read.
	type version struct{ number, dir string }
	newest := map[string]version{}
	var files []string
	for _, line := range strings.Split(string(names), "\n") {
		if !strings.Contains(line, ".locale.") {
			continue
		}
		files = append(files, line)
		p := strings.Split(line, "/")
		id := strings.Join(p[:len(p)-2], "/")
		if v, ok := newest[id]; !ok || newer(p[len(p)-2], v.number) {
			newest[id] = version{p[len(p)-2], strings.Join(p[:len(p)-1], "/")}
		}
	}
	dirs := map[string]bool{}
	for _, v := range newest {
		dirs[v.dir] = true
	}
	cmd := exec.Command("git", "-C", repo, "cat-file", "--batch")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	var ask []string
	for _, f := range files {
		if dirs[f[:strings.LastIndexByte(f, '/')]] {
			ask = append(ask, f)
		}
	}
	go func() {
		for _, f := range ask {
			fmt.Fprintln(in, "HEAD:"+f)
		}
		_ = in.Close()
	}()
	type key struct {
		name    string
		company uint16
	}
	apps := map[key]listedApp{}
	mixed := map[key]bool{}
	short := map[key]listedApp{} // names with the company's own name taken off the front
	put := func(to map[key]listedApp, k key, a listedApp) {
		if old, ok := to[k]; ok {
			if family(old.kind) != family(a.kind) {
				mixed[k] = true
			}
			if old.votes >= a.votes {
				return
			}
		}
		to[k] = a
	}
	r := bufio.NewReaderSize(pipe, 1<<20)
	read, kept := 0, 0
	for range ask {
		head, err := r.ReadString('\n')
		if err != nil {
			return err
		}
		size, err := strconv.Atoi(strings.TrimSpace(head[strings.LastIndexByte(head, ' ')+1:]))
		if err != nil {
			return fmt.Errorf("unexpected answer from git: %s", head)
		}
		body := make([]byte, size+1)
		if _, err := io.ReadFull(r, body); err != nil {
			return err
		}
		m := parseManifest(string(body))
		if m.typ != "defaultLocale" {
			continue
		}
		read++
		kind, votes := manifestKind(m)
		if kind == "" {
			continue
		}
		kept++
		company := companyPrint(m.publisher)
		app := listedApp{company, kind, votes}
		for _, n := range []string{m.name, m.moniker} {
			k := norm(plainName(n))
			if len(k) >= 2 && !genericWords[k] {
				put(apps, key{k, company}, app)
			}
		}
		if words := strings.Fields(plainName(m.name)); len(words) > 1 && companyPrint(words[0]) == company {
			if k := norm(strings.Join(words[1:], " ")); len(k) >= 5 && !genericWords[k] {
				put(short, key{k, company}, app)
			}
		}
	}
	for k, a := range short {
		if _, ok := apps[k]; !ok {
			apps[k] = a
		}
	}
	index := map[string]int{}
	for i, k := range kindTable {
		index[k.kind] = i
	}
	var lines []string
	for k, a := range apps {
		if !mixed[k] {
			lines = append(lines, fmt.Sprintf("%s\t%s\t%d\t%s", k.name, strconv.FormatUint(uint64(k.company), 36), index[a.kind], strings.Repeat("x", a.votes)))
		}
	}
	sort.Strings(lines)
	var out bytes.Buffer
	z, _ := flate.NewWriter(&out, flate.BestCompression)
	// The list's own notice travels with every copy. The app skips lines that aren't apps.
	notice, err := exec.Command("git", "-C", repo, "show", "HEAD:LICENSE").Output()
	if err != nil {
		return err
	}
	_, _ = io.WriteString(z, "App names from https://github.com/microsoft/winget-pkgs\n"+string(notice)+"\n"+strings.Join(lines, "\n"))
	_ = z.Close()
	fmt.Fprintf(os.Stderr, "%d apps read, %d with a clear kind, %d names, %d KB\n", read, kept, len(lines), out.Len()>>10)
	_, err = os.Stdout.Write(out.Bytes())
	return err
}

type manifest struct {
	typ, name, publisher, moniker, short, long string
	tags                                       []string
}

// parseManifest reads the few fields needed from a manifest. They're plain YAML with one
// field a line, and longer text indented under its field.
func parseManifest(text string) manifest {
	var m manifest
	field := ""
	more := map[string]*string{"ShortDescription": &m.short, "Description": &m.long}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if item := strings.TrimSpace(line); strings.HasPrefix(item, "- ") && field == "Tags" {
			m.tags = append(m.tags, unquote(item[2:]))
			continue
		}
		if strings.HasPrefix(line, " ") || line == "" {
			if p := more[field]; p != nil {
				*p += " " + strings.TrimSpace(line)
			}
			continue
		}
		i := strings.Index(line, ":")
		if i < 0 || strings.HasPrefix(line, "#") {
			continue
		}
		field = line[:i]
		v := unquote(line[i+1:])
		switch field {
		case "PackageName":
			m.name = v
		case "Publisher":
			m.publisher = v
		case "Moniker":
			m.moniker = v
		case "ManifestType":
			m.typ = v
		case "ShortDescription":
			m.short = v
		case "Description":
			m.long = v
		}
	}
	return m
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 1 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		s = s[1 : len(s)-1]
	}
	return s
}

// manifestKind asks the tags, the short description and the long one separately. Two votes
// mean the tags and a description agree, or the tags alone are clear enough. An exact
// kind like Code editor needs two of the three, or it's called Developer tools.
func manifestKind(m manifest) (string, int) {
	byTags, strength := kindFromTags(m.tags)
	short, long := kindFromText(m.name+" . "+m.short), kindFromText(m.long)
	text := short
	if text == "" {
		text = long
	}
	if byTags == "" && short != "" && long != "" && family(short) != family(long) {
		return "", 0
	}
	if byTags != "" && text != "" && family(byTags) != family(text) {
		return "", 0
	}
	votes := 1
	if byTags != "" && text != "" || short != "" && short == long || byTags != "" && strength >= 2 && byTags != kindGame {
		votes = 2
	}
	said := map[string]int{byTags: 1}
	said[short]++
	said[long]++
	kind := byTags
	for _, k := range []string{short, long} {
		if kind == "" || k != "" && k != kind && said[k] > said[kind] && family(k) == family(kind) {
			kind = k
		}
	}
	if kind == "" {
		return "", 0
	}
	if said[kind] < 2 && strength < 2 && votes == 2 {
		kind = family(kind)
	}
	return kind, votes
}

// newer compares version numbers piece by piece.
func newer(a, b string) bool {
	split := func(s string) []string {
		return strings.FieldsFunc(s, func(r rune) bool { return r == '.' || r == '-' || r == '_' || r == '+' || r == ' ' })
	}
	x, y := split(a), split(b)
	for i := 0; i < len(x) && i < len(y); i++ {
		m, e1 := strconv.Atoi(x[i])
		n, e2 := strconv.Atoi(y[i])
		switch {
		case e1 == nil && e2 == nil && m != n:
			return m > n
		case e1 == nil && e2 != nil:
			return true
		case e1 != nil && e2 == nil:
			return false
		case e1 != nil && x[i] != y[i]:
			return x[i] > y[i]
		}
	}
	return len(x) > len(y)
}
