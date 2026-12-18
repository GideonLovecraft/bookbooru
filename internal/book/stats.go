package book

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// FileStats counts the readable body of a book. PDF/MOBI/AZW3 have no parser here, so it
// reports zero and its real page count comes from the file itself.
func FileStats(file, fileType string) (words, characters int) {
	switch strings.ToLower(strings.TrimPrefix(fileType, ".")) {
	case "epub":
		return epubStats(file)
	case "fb2", "html", "htm":
		raw, err := os.ReadFile(file)
		if err != nil {
			return 0, 0
		}
		return CountStats(plain(string(raw)))
	}
	return 0, 0
}

func epubStats(file string) (words, characters int) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return 0, 0
	}
	defer func() { _ = z.Close() }()
	for _, f := range z.File {
		name := strings.ToLower(f.Name)
		if !strings.HasSuffix(name, ".xhtml") && !strings.HasSuffix(name, ".html") &&
			!strings.HasSuffix(name, ".htm") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(rc, 8<<20))
		_ = rc.Close()
		w, c := CountStats(plain(string(raw)))
		words += w
		characters += c
	}
	return words, characters
}

// CountStats counts whitespace-separated words and all non-whitespace symbols
// (including punctuation) in already-plain text.
func CountStats(text string) (words, characters int) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, 0
	}
	words = len(strings.Fields(text))
	for _, r := range text {
		if r != utf8.RuneError && r != ' ' && r != '\n' && r != '\r' && r != '\t' {
			characters++
		}
	}
	return words, characters
}

// StatsPath is used by tests and callers that need the on-disk stem.
func StatsPath(file string) string {
	return strings.TrimSuffix(file, filepath.Ext(file))
}
