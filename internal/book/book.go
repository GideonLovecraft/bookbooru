// Package book parses book files and sidecars into one normalized metadata
// record. It is deliberately independent of the gallery and database layers.
package book

import (
	"bytes"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Tag is one semantic tag with an optional category supplied by a sidecar.
type Tag struct {
	Name     string `json:"name"`
	Category string `json:"category,omitempty"`
}

// UnmarshalJSON accepts either "tag" or {"name":"tag","category":"genre"}.
func (t *Tag) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		t.Name = s
		return nil
	}
	type plain Tag
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	*t = Tag(p)
	return nil
}

// Metadata is the format-independent book record.
type Metadata struct {
	ID int64 `json:"id,omitempty"`
	// Work/Edition identity for the Work/Edition/File model. A sidecar with
	// UIDs lets export/import and the loader regroup formats and translations.
	WorkUID     string         `json:"work_uid,omitempty"`
	EditionUID  string         `json:"edition_uid,omitempty"`
	IsOriginal  bool           `json:"is_original,omitempty"`
	Translator  string         `json:"translator,omitempty"`
	Publisher   string         `json:"publisher,omitempty"`
	ISBN        string         `json:"isbn,omitempty"`
	Title       string         `json:"title,omitempty"`
	Author      string         `json:"author,omitempty"`
	Type        string         `json:"type,omitempty"`
	Series      string         `json:"series,omitempty"`
	SeriesIndex string         `json:"series_index,omitempty"`
	Language    string         `json:"language,omitempty"`
	Summary     string         `json:"summary,omitempty"`
	Rating      string         `json:"rating,omitempty"`
	Warnings    string         `json:"warnings,omitempty"`
	Category    string         `json:"category,omitempty"`
	Status      string         `json:"status,omitempty"`
	Words       int            `json:"words,omitempty"`
	Characters  int            `json:"characters,omitempty"`
	Chapters    string         `json:"chapters,omitempty"`
	Kudos       int            `json:"kudos,omitempty"`
	Hits        int            `json:"hits,omitempty"`
	Bookmarks   int            `json:"bookmarks,omitempty"`
	Comments    int            `json:"comments,omitempty"`
	Year        string         `json:"year,omitempty"`
	Published   string         `json:"published,omitempty"`
	Updated     string         `json:"updated,omitempty"`
	Source      string         `json:"source,omitempty"`
	Tags        []Tag          `json:"tags,omitempty"`
	Extra       map[string]any `json:"extra,omitempty"`
}

// Result is a parsed file: metadata plus the embedded cover, if any.
type Result struct {
	Meta      Metadata
	Cover     []byte
	CoverMIME string
}

// Read parses an EPUB, FB2, HTML or PDF file. PDF has no metadata parser here;
// MOBI/AZW3 use their PalmDB/EXTH metadata and cover records.
func Read(file, fileType string) (Result, error) {
	switch strings.ToLower(strings.TrimPrefix(fileType, ".")) {
	case "epub":
		return readEPUB(file)
	case "fb2":
		return readFB2(file)
	case "html", "htm":
		return readHTML(file)
	case "pdf":
		return Result{}, nil
	case "mobi", "azw3":
		return readMobiFile(file)
	default:
		return Result{}, fmt.Errorf("book: unsupported format %q", fileType)
	}
}

// ReadWithSidecar parses the file, then overlays <file>.json when present.
func ReadWithSidecar(file, fileType string) (Result, error) {
	res, err := Read(file, fileType)
	if err != nil {
		return res, err
	}
	if sidecar, ok := ReadSidecar(file); ok {
		res.Meta = Merge(res.Meta, sidecar)
	}
	return res, nil
}

// SidecarPath is the JSON file beside a book: /x/y.epub -> /x/y.json.
func SidecarPath(file string) string {
	return strings.TrimSuffix(file, filepath.Ext(file)) + ".json"
}

// ReadSidecar reads and parses the sidecar, if it exists and is valid JSON.
func ReadSidecar(file string) (Metadata, bool) {
	raw, err := os.ReadFile(SidecarPath(file))
	if err != nil {
		return Metadata{}, false
	}
	var m Metadata
	if err := json.Unmarshal(raw, &m); err != nil {
		return Metadata{}, false
	}
	return m, true
}

// Merge overlays non-empty sidecar fields on the embedded metadata. Sidecar
// tags replace same-named embedded tags, so a sidecar can correct a category.
func Merge(base, over Metadata) Metadata {
	out := base
	if over.ID != 0 {
		out.ID = over.ID
	}
	setString := func(dst *string, src string) {
		if src != "" {
			*dst = src
		}
	}
	setString(&out.Title, over.Title)
	setString(&out.WorkUID, over.WorkUID)
	setString(&out.EditionUID, over.EditionUID)
	setString(&out.Translator, over.Translator)
	setString(&out.Publisher, over.Publisher)
	setString(&out.ISBN, over.ISBN)
	if over.IsOriginal {
		out.IsOriginal = true
	}
	setString(&out.Author, over.Author)
	setString(&out.Type, over.Type)
	setString(&out.Series, over.Series)
	setString(&out.SeriesIndex, over.SeriesIndex)
	setString(&out.Language, over.Language)
	setString(&out.Summary, over.Summary)
	setString(&out.Rating, over.Rating)
	setString(&out.Warnings, over.Warnings)
	setString(&out.Category, over.Category)
	setString(&out.Status, over.Status)
	setString(&out.Year, over.Year)
	setString(&out.Chapters, over.Chapters)
	setString(&out.Published, over.Published)
	setString(&out.Updated, over.Updated)
	setString(&out.Source, over.Source)
	if over.Words != 0 {
		out.Words = over.Words
	}
	if over.Kudos != 0 {
		out.Kudos = over.Kudos
	}
	if over.Hits != 0 {
		out.Hits = over.Hits
	}
	if over.Bookmarks != 0 {
		out.Bookmarks = over.Bookmarks
	}
	if over.Comments != 0 {
		out.Comments = over.Comments
	}
	out.Tags = mergeTags(base.Tags, over.Tags)
	if len(over.Extra) > 0 {
		out.Extra = over.Extra
	}
	return out
}

func mergeTags(base, over []Tag) []Tag {
	order := make([]string, 0, len(base)+len(over))
	byKey := make(map[string]Tag, len(base)+len(over))
	add := func(t Tag) {
		name := strings.TrimSpace(t.Name)
		if name == "" {
			return
		}
		key := strings.ToLower(name)
		if _, ok := byKey[key]; !ok {
			order = append(order, key)
		}
		byKey[key] = Tag{Name: name, Category: strings.TrimSpace(t.Category)}
	}
	for _, t := range base {
		add(t)
	}
	for _, t := range over {
		add(t)
	}
	out := make([]Tag, 0, len(order))
	for _, key := range order {
		out = append(out, byKey[key])
	}
	return out
}

// Book types are a fixed vocabulary; genres stay tags.
const (
	TypeShortStory   = "short_story"
	TypeLightNovel   = "light_novel"
	TypeFanfiction   = "fanfiction"
	TypeArticle      = "article"
	TypeTextbook     = "textbook"
	TypeNonfiction   = "non_fiction"
	TypeAcademicWork = "academic_work"
	TypeCompilation  = "compilation"
	TypeNovel        = "novel"
)

// NormalizeType folds free-text sidecar values into the fixed vocabulary.
// An unknown value is empty (unknown), never a new type.
func NormalizeStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		return ""
	case "complete", "completed", "finished":
		return "complete"
	case "in_progress", "in progress", "ongoing", "wip":
		return "in_progress"
	case "hiatus", "on_hold", "on hold", "paused":
		return "hiatus"
	case "abandoned", "dropped", "discontinued":
		return "abandoned"
	default:
		return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), " ", "_")
	}
}

func NormalizeRating(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "none", "unrated", "not rated", "unknown":
		return ""
	case "general", "g":
		return "general"
	case "teen", "teen and up", "t":
		return "teen"
	case "mature", "m":
		return "mature"
	case "explicit", "e":
		return "explicit"
	default:
		return strings.ToLower(strings.TrimSpace(s))
	}
}

func RatingLabel(s string) string {
	switch NormalizeRating(s) {
	case "general":
		return "General"
	case "teen":
		return "Teen"
	case "mature":
		return "Mature"
	case "explicit":
		return "Explicit"
	default:
		return "Not rated"
	}
}

func StatusLabel(s string) string {
	switch NormalizeStatus(s) {
	case "complete":
		return "Complete"
	case "in_progress":
		return "In progress"
	case "hiatus":
		return "On hold"
	case "abandoned":
		return "Abandoned"
	default:
		return s
	}
}

func NormalizeType(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")
	switch s {
	case "short story", "shortstory", "short":
		return TypeShortStory
	case "light novel", "lightnovel", "ln":
		return TypeLightNovel
	case "fanfiction", "fan fiction", "fanfic", "fan fic":
		return TypeFanfiction
	case "article":
		return TypeArticle
	case "textbook", "text book":
		return TypeTextbook
	case "non fiction", "nonfiction":
		return TypeNonfiction
	case "academic work", "academic paper", "scholarly work":
		return TypeAcademicWork
	case "compilation", "compilation of short stories", "short story collection", "anthology", "collection":
		return TypeCompilation
	case "novel", "full length", "book":
		return TypeNovel
	default:
		return ""
	}
}

var filenameRe = regexp.MustCompile(`^\[(\d{3,})\]\s*(.+?)(?:\s+-\s+(.+))?$`)

// ParseFilename reads `[123456] Title - Author` into id, title, author.
func ParseFilename(stem string) (int64, string, string) {
	if m := filenameRe.FindStringSubmatch(stem); m != nil {
		var id int64
		if _, err := fmt.Sscanf(m[1], "%d", &id); err != nil {
			return 0, stem, ""
		}
		return id, strings.TrimSpace(m[2]), strings.TrimSpace(m[3])
	}
	return 0, stem, ""
}

var (
	blockTagRe     = regexp.MustCompile(`(?i)</(?:p|div|li|h[1-6]|tr|section|article)\s*>|<br\s*/?>`)
	placeholderTag = regexp.MustCompile(`(?s)<[^>]*>`)
	spaceRe        = regexp.MustCompile(`\s+`)
)

func plain(s string) string {
	s = blockTagRe.ReplaceAllString(s, " ")
	s = placeholderTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

var coverPalette = []string{"#6d28d9", "#0e7490", "#047857", "#b45309", "#b91c1c", "#be185d", "#4f46e5"}

// PlaceholderSVG renders a deterministic typographic cover for books without
// an embedded image (most AO3 EPUBs, all PDFs and HTML files).
func PlaceholderSVG(m Metadata) []byte {
	title := strings.TrimSpace(m.Title)
	if title == "" {
		title = "Untitled"
	}
	sum := sha1.Sum([]byte(title + "\x00" + m.Author))
	color := coverPalette[int(sum[0])%len(coverPalette)]

	lines := wrap(title, 20)
	if len(lines) > 4 {
		lines = lines[:4]
		if len(lines[3]) > 18 {
			lines[3] = lines[3][:18] + "…"
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="300" height="450" viewBox="0 0 300 450">`)
	fmt.Fprintf(&b, `<rect width="300" height="450" fill="#12141a"/>`)
	fmt.Fprintf(&b, `<rect x="0" y="0" width="300" height="10" fill="%s"/>`, color)
	fmt.Fprintf(&b, `<rect x="28" y="28" width="244" height="394" fill="none" stroke="%s" stroke-opacity="0.45"/>`, color)
	b.WriteString(`<text x="150" y="86" text-anchor="middle" font-family="Georgia, serif" font-size="12" letter-spacing="3" fill="#9ca3af">BOOK</text>`)
	y := 150
	for _, line := range lines {
		fmt.Fprintf(&b, `<text x="150" y="%d" text-anchor="middle" font-family="Georgia, serif" font-size="24" fill="#f3f4f6">%s</text>`, y, html.EscapeString(line))
		y += 34
	}
	if m.Author != "" {
		fmt.Fprintf(&b, `<text x="150" y="%d" text-anchor="middle" font-family="Georgia, serif" font-size="14" fill="#cbd5e1">%s</text>`, y+24, html.EscapeString(truncate(m.Author, 34)))
	}
	fmt.Fprintf(&b, `<rect x="120" y="392" width="60" height="3" fill="%s"/>`, color)
	b.WriteString(`</svg>`)
	return []byte(b.String())
}

func wrap(s string, width int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{"Untitled"}
	}
	var lines []string
	var line string
	for _, w := range words {
		if line == "" {
			line = w
			continue
		}
		if len(line)+1+len(w) <= width {
			line += " " + w
		} else {
			lines = append(lines, line)
			line = w
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
