package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

var wordRe = regexp.MustCompile(`[a-z0-9']+`)

var stop = map[string]bool{
	"the": true, "a": true, "an": true, "who": true, "is": true,
	"on": true, "this": true, "what": true, "for": true,
}

func tokens(text string) []string {
	raw := wordRe.FindAllString(strings.ToLower(text), -1)
	out := make([]string, 0, len(raw))
	for _, word := range raw {
		if stop[word] {
			continue
		}
		out = append(out, word)
	}
	return out
}

type Page struct {
	Name string
	Body string
}

func LoadDir(dir string) ([]Page, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var pages []Page
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".txt") {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		pages = append(pages, Page{Name: entry.Name(), Body: string(body)})
	}
	return pages, nil
}

type Hit struct {
	Name  string
	Score float64
	Line  string
}

func Rank(question string, pages []Page) Hit {
	wanted := tokens(question)
	var best Hit
	for _, page := range pages {
		have := map[string]bool{}
		for _, word := range tokens(page.Body) {
			have[word] = true
		}
		overlap := 0
		for _, word := range wanted {
			if have[word] {
				overlap++
			}
		}
		score := 0.0
		if len(wanted) > 0 {
			score = float64(overlap) / float64(len(wanted))
		}
		if score > best.Score {
			best = Hit{Name: page.Name, Score: score, Line: firstLine(page.Body)}
		}
	}
	return best
}

func firstLine(body string) string {
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			return strings.TrimRightFunc(trimmed, unicode.IsSpace)
		}
	}
	return ""
}

type Answer struct {
	Reply   string `json:"reply"`
	Source  string `json:"source,omitempty"`
	Refused bool   `json:"refused"`
}

func Ask(question string, pages []Page) Answer {
	hit := Rank(question, pages)
	if hit.Score < 0.34 || hit.Line == "" {
		return Answer{Reply: "I won't guess. That isn't in the on-call pages.", Refused: true}
	}
	return Answer{Reply: hit.Line, Source: hit.Name, Refused: false}
}
