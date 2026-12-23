package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// One file per language. The filename is the saved tag, Name is the menu
// entry in that language, and Match lists Windows display language prefixes.
// Use indexed fmt placeholders (e.g. %[2]s) to change argument order.
//
//go:embed lang/*.json
var languageFiles embed.FS

type catalog struct {
	Tag         string `json:"-"`
	Name        string
	Match       []string
	SentenceGap string
	Messages    map[string]string
}

var languages = readLanguages()
var english = catalogFor("en")

// Changed only on the UI thread between scans. The scan workers read it.
var current = english

func readLanguages() []*catalog {
	files, err := languageFiles.ReadDir("lang")
	if err != nil {
		panic(err)
	}
	var result []*catalog
	for _, entry := range files {
		data, err := languageFiles.ReadFile("lang/" + entry.Name())
		if err != nil {
			panic(err)
		}
		lang := &catalog{Tag: strings.TrimSuffix(entry.Name(), ".json")}
		if err = json.Unmarshal(data, lang); err != nil {
			panic(err)
		}
		result = append(result, lang)
	}
	return result
}

func catalogFor(tag string) *catalog {
	for _, l := range languages {
		if strings.EqualFold(l.Tag, tag) {
			return l
		}
	}
	return nil
}

func languageChoice(choice string) string {
	if l := catalogFor(choice); l != nil {
		return l.Tag
	}
	return "auto"
}

func resolveLanguage(choice, display string) *catalog {
	if l := catalogFor(choice); l != nil {
		return l
	}
	display = strings.ToLower(strings.ReplaceAll(display, "_", "-"))
	best, n := english, 0
	for _, l := range languages {
		for _, alias := range l.Match {
			prefix := strings.ToLower(alias)
			if len(prefix) > n && (display == prefix || strings.HasPrefix(display, prefix+"-")) {
				best, n = l, len(prefix)
			}
		}
	}
	return best
}

func setLanguage(choice, display string) { current = resolveLanguage(choice, display) }

func (l *catalog) text(key string, args ...any) string {
	pattern := l.Messages[key]
	if strings.TrimSpace(pattern) == "" {
		pattern = english.Messages[key]
	}
	if strings.TrimSpace(pattern) == "" {
		return english.Messages["age.unknown"]
	}
	if len(args) == 0 {
		return pattern
	}
	return fmt.Sprintf(pattern, args...)
}

func tr(key string, args ...any) string { return current.text(key, args...) }

func plural(key string, n int, args ...any) string { return current.plural(key, n, args...) }

func (l *catalog) plural(key string, n int, args ...any) string {
	if n == 1 {
		return l.text(key+".one", args...)
	}
	return l.text(key+".other", args...)
}

func sentenceGap() string { return current.SentenceGap }

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	if !unicode.IsLower(r) {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}
