package web

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"bookbooru/internal/gallery"
)

// obsidianYAML returns a JSON string literal, which is also valid YAML.
func obsidianYAML(value string) string {
	b, _ := json.Marshal(value)
	return string(b)
}

// obsidianTagList returns a YAML sequence of JSON-quoted strings.
func obsidianTagList(tags []string) string {
	seen := make(map[string]bool)
	valid := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = obsidianTagName(tag)
		if tag == "" || seen[strings.ToLower(tag)] {
			continue
		}
		seen[strings.ToLower(tag)] = true
		valid = append(valid, tag)
	}
	if len(valid) == 0 {
		return "[]\n"
	}
	var b strings.Builder
	b.WriteByte('\n')
	for _, tag := range valid {
		b.WriteString("  - ")
		b.WriteString(obsidianYAML(tag))
		b.WriteByte('\n')
	}
	return b.String()
}

// obsidianStringList renders ordinary YAML strings without treating them as
// Obsidian tags or changing their punctuation.
func obsidianStringList(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	var b strings.Builder
	b.WriteByte('\n')
	for _, value := range values {
		b.WriteString("  - ")
		b.WriteString(obsidianYAML(value))
		b.WriteByte('\n')
	}
	return b.String()
}

// obsidianTagName makes a Bookbooru tag into a flat, valid Obsidian tag.
// Bookbooru uses "/" inside tags (AO3 pairings), but Obsidian reads "/" as a
// nested-tag path, so flatten it rather than growing a tag folder tree.
func obsidianTagName(raw string) string {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, "&", "_and_"))
	raw = strings.ReplaceAll(raw, "/", "_")
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	tag := b.String()
	for strings.Contains(tag, "__") {
		tag = strings.ReplaceAll(tag, "__", "_")
	}
	hasLetter := false
	tag = strings.Trim(tag, "_-")
	for _, r := range tag {
		if unicode.IsLetter(r) {
			hasLetter = true
			break
		}
	}
	if !hasLetter {
		return ""
	}
	return tag
}

// bookExportObsidian returns a review note for one book as a Markdown download.
func (s *Server) bookExportObsidian(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookRecord(w, r)
	if !ok {
		return
	}
	cfg := s.cfgSnapshot()
	bm, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		http.Error(w, "This book has no metadata.", http.StatusNotFound)
		return
	}
	title := strings.TrimSpace(bm.Title)
	if title == "" {
		title = "Untitled"
	}
	var createdAt string
	var workID int64
	if err := s.db().Read.QueryRow(`SELECT id, created_at FROM works WHERE primary_file_id = ?`, img.ID).Scan(&workID, &createdAt); err != nil {
		http.Error(w, "This book has no work record.", http.StatusNotFound)
		return
	}
	var fileURL, fileSource, ingestedAt string
	_ = s.db().Read.QueryRow(`SELECT url, source, ingested_at FROM files WHERE id = ?`, img.ID).Scan(&fileURL, &fileSource, &ingestedAt)
	var rating int
	var bodies []string
	rows, err := s.db().Read.Query(`SELECT rating, body FROM work_reviews WHERE file_id = ? ORDER BY id`, img.ID)
	if err == nil {
		for rows.Next() {
			var rr int
			var body string
			if rows.Scan(&rr, &body) == nil {
				if rr > rating {
					rating = rr
				}
				if b := strings.TrimSpace(body); b != "" {
					bodies = append(bodies, b)
				}
			}
		}
		_ = rows.Close()
	}
	var publisher, isbn string
	_ = s.db().Read.QueryRow(`SELECT e.publisher, e.isbn FROM work_files wf JOIN editions e ON e.id = wf.edition_id WHERE wf.file_id = ? LIMIT 1`, img.ID).Scan(&publisher, &isbn)
	var tags []string
	tagGroups := map[string][]string{}
	if _, workTags, err := s.tagSvc().GetWorkTags(img.ID); err == nil {
		for _, t := range workTags {
			if t.Category == "general" {
				tags = append(tags, t.TagName)
			} else if !gallery.IsMetadataTagCategory(t.Category) {
				tagGroups[t.Category] = append(tagGroups[t.Category], t.TagName)
			}
		}
	}
	review := strings.Join(bodies, "\n\n---\n\n")
	body := strings.TrimSpace(review)
	if body == "" {
		body = "# " + title
	} else if !strings.HasPrefix(body, "# ") {
		body = "# " + title + "\n\n" + body
	}
	var fm strings.Builder
	fm.WriteString("---\n")
	fm.WriteString("bookbooru_id: " + strconv.FormatInt(workID, 10) + "\n")
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.Server.BaseURL), "/")
	if baseURL == "" {
		baseURL = "http://" + cfg.Server.BindAddress
	}
	fm.WriteString("bookbooru_url: " + obsidianYAML(fmt.Sprintf("%s/works/%d", baseURL, workID)) + "\n")
	source := strings.TrimSpace(bm.Source)
	if source == "" {
		source = strings.TrimSpace(fileURL)
	}
	if source == "" {
		source = strings.TrimSpace(fileSource)
	}
	if source != "" {
		fm.WriteString("source: " + obsidianYAML(source) + "\n")
	}
	if createdAt == "" {
		createdAt = ingestedAt
	}
	if createdAt != "" {
		fm.WriteString("created: " + obsidianYAML(createdAt) + "\n")
	}
	fm.WriteString("Название: " + obsidianYAML(title) + "\n")
	if len(bm.Author) > 0 {
		fm.WriteString("Автор: " + obsidianYAML(strings.TrimSpace(bm.Author)) + "\n")
	}
	if rating > 0 {
		fm.WriteString("Оценка: " + strconv.Itoa(rating*2) + "\n")
	}
	if bm.BookType != "" {
		fm.WriteString("Категория: " + obsidianYAML(bm.BookType) + "\n")
	}
	if publisher != "" {
		fm.WriteString("Издатель: " + obsidianYAML(publisher) + "\n")
	}
	if isbn != "" {
		fm.WriteString("ISNB: " + obsidianYAML(isbn) + "\n")
	}
	if bm.Year != "" {
		fm.WriteString("Дата издания: " + obsidianYAML(bm.Year) + "\n")
	}
	if bm.Status != "" {
		fm.WriteString("Статус: " + obsidianYAML(bm.Status) + "\n")
	}
	if bm.Rating != "" {
		fm.WriteString("Рейтинг: " + obsidianYAML(bm.Rating) + "\n")
	}
	if bm.Series != "" {
		fm.WriteString("Серия: " + obsidianYAML(bm.Series) + "\n")
	}
	categoryLabels := map[string]string{
		"relationship": "Отношения",
		"character":    "Персонажи",
		"fandom":       "Фандомы",
		"warning":      "Предупреждения",
		"ao3_category": "Категории AO3",
		"media":        "Медиа",
		"meta":         "Мета",
		"genre":        "Жанры",
		"language":     "Язык",
	}
	categories := make([]string, 0, len(tagGroups))
	for category := range tagGroups {
		categories = append(categories, category)
	}
	sort.Strings(categories)
	for _, category := range categories {
		label := categoryLabels[category]
		if label == "" {
			label = category
		}
		fm.WriteString(label + ": " + obsidianStringList(tagGroups[category]))
	}
	fm.WriteString("tags: " + obsidianTagList(tags))
	fm.WriteString("---\n\n")
	note := fm.String() + body + "\n"

	name := title
	if bm.Author != "" {
		name = strings.TrimSpace(strings.Split(bm.Author, ",")[0]) + " - " + title
	}
	replacer := strings.NewReplacer("<", "_", ">", "_", ":", "_", "\"", "_", "/", "_", "\\", "_", "|", "_", "?", "_", "*", "_")
	name = strings.TrimSpace(replacer.Replace(name))
	if name == "" {
		name = "Untitled"
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if cd := mime.FormatMediaType("attachment", map[string]string{"filename": name + ".md"}); cd != "" {
		w.Header().Set("Content-Disposition", cd)
	}
	_, _ = w.Write([]byte(note))
}
