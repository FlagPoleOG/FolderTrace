package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func restoreLanguage(t *testing.T) {
	t.Helper()
	old := current
	t.Cleanup(func() { current = old })
}

// Indexed verbs let translators change word order. Compare argument numbers,
// types, precision and occurrence counts, not just the number of % signs.
var messageVerb = regexp.MustCompile(`%(?:\[(\d+)\])?(\.?\d*[sdvf]|%)`)

func messageArgs(t *testing.T, key, text string) []string {
	t.Helper()
	if strings.TrimSpace(text) == "" || !utf8.ValidString(text) || strings.ContainsRune(text, '�') {
		t.Errorf("%s: invalid message %q", key, text)
	}
	if strings.Contains(messageVerb.ReplaceAllString(text, ""), "%") {
		t.Errorf("%s: invalid placeholder in %q", key, text)
	}
	var args []string
	n := 1
	for _, m := range messageVerb.FindAllStringSubmatch(text, -1) {
		if m[2] == "%" {
			continue
		}
		if m[1] != "" {
			n, _ = strconv.Atoi(m[1])
		}
		args = append(args, fmt.Sprintf("%d:%s", n, m[2]))
		n++
	}
	slices.Sort(args)
	return args
}

func TestLanguageCatalogs(t *testing.T) {
	if english == nil || catalogFor("zh-CN") == nil {
		t.Fatal("missing required language")
	}
	for _, l := range languages {
		if l.Name == "" || len(l.Match) == 0 {
			t.Errorf("incomplete language metadata for %s", l.Tag)
		}
		for k, e := range english.Messages {
			want := messageArgs(t, k, e)
			got := messageArgs(t, k, l.Messages[k])
			if !slices.Equal(got, want) {
				t.Errorf("%s %s: %v, want %v", l.Tag, k, got, want)
			}
		}
		for k := range l.Messages {
			if _, ok := english.Messages[k]; !ok {
				t.Errorf("no English for %s", k)
			}
		}
	}
	for kind, key := range kindKeys {
		if english.Messages[key] != kind {
			t.Errorf("%s must retain report value %q", key, kind)
		}
	}
	for _, entry := range knownFolders {
		for _, key := range []string{entry.Note, entry.Advice} {
			if key != "" && english.Messages[key] == "" {
				t.Errorf("%s: missing %s", entry.Owner, key)
			}
		}
	}
}

func TestDisplayLanguageAndSwitch(t *testing.T) {
	restoreLanguage(t)
	for _, display := range []string{"zh-CN", "zh-SG", "ZH_hans", "zh-Hans-CN", "zh-Hans-SG"} {
		if got := resolveLanguage("auto", display).Tag; got != "zh-CN" {
			t.Errorf("%s: %s", display, got)
		}
	}
	for _, display := range []string{"", "en-US", "fr-CA", "zh", "zh-TW", "zh-MO", "zh-HK", "zh-Hant", "zh-Hant-CN", "zh-Hant-TW", "zh-CNX"} {
		if got := resolveLanguage("", display).Tag; got != "en" {
			t.Errorf("%s: %s", display, got)
		}
	}
	dir := t.TempDir()
	for _, tc := range []struct{ choice, display, want string }{
		{"zh-CN", "en-US", "重新扫描"}, {"en", "zh-CN", "Scan again"}, {"auto", "zh-SG", "重新扫描"}, {"auto", "zh-TW", "Scan again"},
	} {
		s := Settings{Theme: "dark", Dim: true, Language: tc.choice}
		if err := SaveSettings(dir, s); err != nil {
			t.Fatal(err)
		}
		saved := LoadSettings(dir)
		if saved != s {
			t.Fatalf("settings changed: %+v", saved)
		}
		setLanguage(saved.Language, tc.display)
		if got := tr("action.scan"); got != tc.want {
			t.Errorf("%+v: %s", tc, got)
		}
	}
	if languageChoice("bad") != "auto" {
		t.Fatal("invalid saved choice")
	}
}

func TestEnglishFallback(t *testing.T) {
	l := &catalog{Messages: map[string]string{"action.scan": "  ", "title.none": "无结果"}}
	if l.text("action.scan") != "Scan again" || l.text("reason.running", "工具") != "工具 is running right now and uses this folder." || l.text("title.none") != "无结果" {
		t.Fatal("bad fallback")
	}
	if got := l.text("invalid.key"); got == "" || got == "invalid.key" {
		t.Errorf("exposed bad key: %q", got)
	}
}

func TestSameScanInBothLanguages(t *testing.T) {
	restoreLanguage(t)
	fx := newFixture(t)
	for path, age := range map[string]int{
		"Local/FolderTrace/settings.json": 700, "Local/FolderTrace/sub/old": 700,
		"Local/Discord/app/Discord.exe": 1, "Local/NVIDIA/DXCache/shader": 400,
		"Local/Discovery/Saved/SaveGames/world.sav":           440,
		"Local/uv/cache/archive-v0/x/scipy/tests/example.sav": 60,
		"Local/Mystery/data":                                  2, "Roaming/旧工具/data": 600,
		"Local/old.db": 600, "Roaming/Marked/data": 200,
		"Program Files/PhotoEdit/editor.exe": 300, "Program Files/Common Files/a.dll": 600,
	} {
		fx.file(path, 1024, age)
	}
	fx.file("Local/old.db", 1<<20, 600)
	if err := os.MkdirAll(fx.path("Roaming/Empty"), 0755); err != nil {
		t.Fatal(err)
	}
	inv := &Inventory{Apps: []App{{Name: "Discord", Source: sourceInstalled, Hidden: true}, {Name: "uv", Source: sourcePath}}, Steam: testSteam}
	type decision struct {
		Verdict                           Verdict
		Owner, Confidence, Kind           string
		CanRemove, Saves, Profile, Marked bool
	}
	scan := func(tag string) map[string]decision {
		setLanguage(tag, "")
		app := Scan(fx.roots, inv, nil, nil, nil)
		prog := ScanProgramFiles([]Root{{"Program Files", fx.path("Program Files")}}, inv, nil, nil, nil)
		CrossReference(app, prog, fx.now)
		ApplyUseMarks(app, UseMarks{"roaming\\marked": {Since: fx.now.Format("2006-01-02")}}, fx.now)
		decisions := map[string]decision{}
		for _, f := range append(app, prog...) {
			if strings.HasPrefix(f.Rel, "Local\\FolderTrace") {
				t.Fatalf("own settings directory scanned: %q", f.Rel)
			}
			if f.Why == "" || f.Advice == "" || strings.Contains(f.Why+f.Advice+strings.Join(f.Evidence, ""), "%!") {
				t.Errorf("%s: %s: %s / %s / %v", tag, f.Rel, f.Why, f.Advice, f.Evidence)
			}
			if tag == "zh-CN" && f.Name == "Discovery" && !strings.Contains(f.Advice, "备份") {
				t.Errorf("missing backup warning: %s", f.Advice)
			}
			decisions[f.Rel] = decision{f.Verdict, f.Owner, f.Confidence, f.Kind, f.canRemove(), f.Saves, f.Profile, f.UserSaid}
		}
		return decisions
	}
	en, zh := scan("en"), scan("zh-CN")
	if len(en) < 10 || !en["Roaming\\旧工具"].CanRemove || !en["Roaming\\Marked"].Marked || !en["Local\\Discovery"].Saves || en["Local\\NVIDIA\\DXCache"].CanRemove || en["Local\\(loose files)"].CanRemove || en["Program Files\\Common Files"].CanRemove {
		t.Fatalf("unexpected fixture: %+v", en)
	}
	if !reflect.DeepEqual(en, zh) {
		t.Errorf("language changed scan\nen=%+v\nzh=%+v", en, zh)
	}
}

func TestKindSearchAndReportLanguage(t *testing.T) {
	restoreLanguage(t)
	setLanguage("zh-CN", "")
	now := time.Now()
	f := &Folder{Rel: "Local\\旧程序", Name: "旧程序", Owner: "Example", Kind: kindBrowser, Verdict: VerdictLeftover, Confidence: "High", Why: tr("reason.notInstalled", "Example"), Newest: now}
	for _, q := range []string{"浏览器", "WEB browser", "旧程序"} {
		if got := FilterFolders([]*Folder{f}, nil, q, colSize, false, nil); len(got) != 1 || got[0] != f {
			t.Errorf("search: %q", q)
		}
	}
	data := ReportCSV([]*Folder{f}, nil, now)
	if !bytes.HasPrefix(data, []byte("\xef\xbb\xbf")) || !utf8.Valid(data) {
		t.Fatal("report requires UTF-8 with BOM")
	}
	rows, err := csv.NewReader(bytes.NewReader(data[3:])).ReadAll()
	if err != nil || len(rows) != 2 {
		t.Fatal(err)
	}
	if rows[0][0] != "Folder" || rows[0][5] != "Status" || rows[1][0] != f.Name || rows[1][3] != "Web browser" || rows[1][5] != "Likely leftover" || rows[1][6] != "High" || rows[1][10] != "today" || rows[1][12] != "Empty" || rows[1][14] != f.Why {
		t.Errorf("report: %v", rows)
	}
	if FormatAge(now, now) != "今天" || f.Why != "已安装的程序中没有 Example。" {
		t.Error("UI language lost")
	}
	if got := tr("card.files.other", "3 MB", "2", "设置"); got != "2 个文件，共 3 MB · 设置" {
		t.Error(got)
	}
	if got := (&Folder{Owner: "Shared", Identified: true}).ownerText(); got != "Shared" {
		t.Fatal("translated real program name")
	}
}

func TestEnglishCounts(t *testing.T) {
	restoreLanguage(t)
	setLanguage("en", "")
	if folders(0) != "0 folders" || folders(1) != "1 folder" || folders(2) != "2 folders" {
		t.Fatal("folder count")
	}
	if !strings.HasPrefix(plural("delete.installed", 1, 1), "1 of them belongs") || !strings.HasPrefix(plural("delete.installed", 2, 2), "2 of them belong ") {
		t.Fatal("installation warning count")
	}
}
