package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Mark is the person's verdict on a label. Marks live in FolderTrace's own folder.
type Mark struct {
	Right  bool   `json:"right"`
	Actual string `json:"actual,omitempty"`
}

type Marks map[string]Mark

func marksPath(dir string) string { return filepath.Join(dir, "marks.json") }

func LoadMarks(dir string) Marks {
	m := Marks{}
	data, err := readWithBackup(marksPath(dir))
	if err != nil {
		return m
	}
	if json.Unmarshal(data, &m) != nil {
		return Marks{}
	}
	return m
}

// SaveMarks writes only to FolderTrace's own marks file.
func SaveMarks(dir string, m Marks) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return writeWithBackup(marksPath(dir), data)
}

// writeWithBackup saves a copy next to the file first, then the file itself. If the PC
// loses power partway through, one of the two is still whole, and readWithBackup uses
// whichever one is. Nothing is renamed or deleted.
func writeWithBackup(path string, data []byte) error {
	if err := os.WriteFile(path+".bak", data, 0o644); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// readWithBackup reads a file saved by writeWithBackup, falling back to the copy when the
// file is missing or damaged.
func readWithBackup(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err == nil && json.Valid(data) {
		return data, nil
	}
	if b, berr := os.ReadFile(path + ".bak"); berr == nil && json.Valid(b) {
		return b, nil
	}
	return data, err
}

func markKey(f *Folder) string { return strings.ToLower(f.Rel) }

// MarkScore counts marks for folders in this scan only.
func MarkScore(all []*Folder, m Marks) (right, total int) {
	for _, f := range all {
		if v, ok := m[markKey(f)]; ok {
			total++
			if v.Right {
				right++
			}
		}
	}
	return right, total
}

func csvSafe(s string) string {
	if s != "" && strings.ContainsAny(s[:1], "=+-@\t\r") {
		return "'" + s // stops a spreadsheet treating a folder name as a formula
	}
	return s
}

// ReportCSV builds the report. It holds folder names and labels, not file contents.
func ReportCSV(all []*Folder, m Marks, now time.Time) []byte {
	var b bytes.Buffer
	b.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&b)
	// Report labels are intentionally stable across UI languages.
	_ = w.Write([]string{
		english.text("csv.name"), english.text("csv.location"), english.text("csv.owner"), english.text("csv.kind"),
		english.text("csv.identified"), english.text("csv.status"), english.text("csv.confidence"), english.text("csv.bytes"),
		english.text("csv.size"), english.text("csv.files"), english.text("csv.changed"), english.text("csv.date"),
		english.text("csv.contains"), english.text("csv.saves"), english.text("csv.why"), english.text("csv.advice"),
		english.text("csv.evidence"), english.text("csv.related"), english.text("csv.check"), english.text("csv.actual"),
	})
	for _, f := range all {
		check, actual := "", ""
		if v, ok := m[markKey(f)]; ok {
			check = english.text("csv.wrong")
			if v.Right {
				check = english.text("csv.right")
			}
			actual = v.Actual
		}
		date := ""
		if !f.Newest.IsZero() {
			date = f.Newest.Format("2006-01-02")
		}
		yes := func(on bool) string {
			if on {
				return english.text("csv.yes")
			}
			return english.text("csv.no")
		}
		_ = w.Write([]string{csvSafe(f.Name), csvSafe(f.Rel), csvSafe(f.Owner), f.Kind, yes(f.Identified), f.Verdict.String(), f.Confidence,
			fmt.Sprint(f.Size), FormatSize(f.Size), fmt.Sprint(f.Files), english.age(f.Newest, now), date, english.contains(f), yes(f.Saves),
			csvSafe(f.Why), csvSafe(f.Advice), csvSafe(strings.Join(f.Evidence, "; ")), csvSafe(english.related(f)), check, csvSafe(actual)})
	}
	w.Flush()
	return b.Bytes()
}

// dataDirOverride points the demo build at its own folder.
var dataDirOverride string

var copyOldOnce sync.Once

// copyOldDataDir copies marks from the folder versions before the rename used, so
// people keep their right and wrong marks. It only reads the old folder and leaves it
// in place.
func copyOldDataDir(old, dir string) {
	copyOldOnce.Do(func() {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			return
		}
		entries, err := os.ReadDir(old)
		if err != nil || os.MkdirAll(dir, 0o755) != nil {
			return
		}
		for _, e := range entries {
			if !e.Type().IsRegular() {
				continue
			}
			if b, err := os.ReadFile(filepath.Join(old, e.Name())); err == nil {
				_ = os.WriteFile(filepath.Join(dir, e.Name()), b, 0o644)
			}
		}
	})
}

// ---- One-time review prompt ----

// FolderTrace asks for a rating or feedback once, ever, right after a cleanup works.
// Whatever the person picks, even closing the box, it never asks again. Nothing is
// unlocked or held back either way.

func reviewPromptPath(dir string) string { return filepath.Join(dir, "review-prompt.txt") }

// ReviewPromptDue reports whether the one-time prompt hasn't been shown yet.
func ReviewPromptDue(dir string) bool {
	if dir == "" {
		return false
	}
	_, err := os.Stat(reviewPromptPath(dir))
	return os.IsNotExist(err)
}

// MarkReviewPromptShown records the prompt before it opens, so a crash can't bring it back.
// If the note can't be saved, the prompt isn't shown at all.
func MarkReviewPromptShown(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	return os.WriteFile(reviewPromptPath(dir), []byte("Asked on "+time.Now().Format("2006-01-02")+"\n"), 0o644) == nil
}

// ---- "I use this" marks ----

// UseMark records that the person said they use a folder, and what FolderTrace could see
// at the time, so it can tell later if that stopped being true.
type UseMark struct {
	Since    string   `json:"since"`              // the day it was marked, 2006-01-02
	Programs []string `json:"programs,omitempty"` // program files inside it then
}

type UseMarks map[string]UseMark

func useMarksPath(dir string) string { return filepath.Join(dir, "in-use.json") }

func LoadUseMarks(dir string) UseMarks {
	m := UseMarks{}
	data, err := readWithBackup(useMarksPath(dir))
	if err != nil || json.Unmarshal(data, &m) != nil || m == nil {
		return UseMarks{}
	}
	return m
}

// SaveUseMarks writes only to FolderTrace's own folder.
func SaveUseMarks(dir string, m UseMarks) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return writeWithBackup(useMarksPath(dir), data)
}

// ---- Cleanup stats & UI settings ----

// Stats tracks the total space and number of folders removed.
type Stats struct {
	CleanedBytes int64 `json:"cleaned_bytes"`
	CleanedCount int   `json:"cleaned_count"`
}

func statsPath(dir string) string { return filepath.Join(dir, "stats.json") }

func LoadStats(dir string) Stats {
	if dir == "" {
		return Stats{}
	}
	var s Stats
	data, err := readWithBackup(statsPath(dir))
	if err != nil || json.Unmarshal(data, &s) != nil {
		return Stats{}
	}
	return s
}

func AddCleanup(dir string, freed int64, count int) (Stats, error) {
	s := LoadStats(dir)
	if count <= 0 && freed <= 0 {
		return s, nil
	}
	s.CleanedBytes += freed
	s.CleanedCount += count
	if dir == "" {
		return s, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return s, err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return s, err
	}
	return s, writeWithBackup(statsPath(dir), data)
}

// Settings holds the local language choice, theme mode and dimming preference.
type Settings struct {
	Language string `json:"language,omitempty"`
	Theme    string `json:"theme,omitempty"`
	Dim      bool   `json:"dim,omitempty"`
}

func settingsPath(dir string) string { return filepath.Join(dir, "settings.json") }

func LoadSettings(dir string) Settings {
	if dir == "" {
		return Settings{Theme: "auto", Language: "auto"}
	}
	var s Settings
	data, err := readWithBackup(settingsPath(dir))
	if err != nil || json.Unmarshal(data, &s) != nil {
		return Settings{Theme: "auto", Language: "auto"}
	}
	if s.Theme != "light" && s.Theme != "dark" {
		s.Theme = "auto"
	}
	s.Language = languageChoice(s.Language)
	return s
}

func SaveSettings(dir string, s Settings) error {
	if dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeWithBackup(settingsPath(dir), data)
}
