package web

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"bookbooru/internal/book"
	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/works"
)

// ao3HTMLConversionExtra finds the AO3 origin data for an HTML book, either
// from its current metadata or from a sidecar that has not been imported yet.
func (s *Server) ao3HTMLConversionExtra(img *models.File, bm *models.BookMetadata) (map[string]any, bool) {
	if img == nil || bm == nil || img.IsGhost || !strings.EqualFold(img.FileType, "html") {
		return nil, false
	}
	var extra map[string]any
	if json.Unmarshal([]byte(bm.Extra), &extra) == nil && downloadSourceLabelMap(extra) == "AO3" {
		return extra, true
	}
	if img.CanonicalPath == "" {
		return nil, false
	}
	side, ok := book.ReadSidecar(img.CanonicalPath)
	if !ok || downloadSourceLabelMap(side.Extra) != "AO3" {
		return nil, false
	}
	return side.Extra, true
}

func ao3ConvertedTagsFromWorkTags(workTags []models.WorkTag) []book.Tag {
	formats := make(map[string]bool, len(bookFormatTags))
	for _, f := range bookFormatTags {
		formats[strings.ToLower(f)] = true
	}
	seen := make(map[string]bool, len(workTags)+1)
	out := make([]book.Tag, 0, len(workTags)+1)
	for _, t := range workTags {
		if gallery.IsMetadataTagCategory(t.Category) {
			continue
		}
		name := strings.TrimSpace(t.TagName)
		key := strings.ToLower(name)
		if name == "" || seen[key] || formats[key] {
			continue
		}
		seen[key] = true
		out = append(out, book.Tag{Name: name, Category: t.Category})
	}
	if !seen["epub"] {
		out = append(out, book.Tag{Name: "epub", Category: "general"})
	}
	return out
}

func (s *Server) ao3HTMLConvertTags(fileID int64) ([]book.Tag, error) {
	_, workTags, err := s.tagSvc().GetWorkTags(fileID)
	if err != nil {
		return nil, err
	}
	return ao3ConvertedTagsFromWorkTags(workTags), nil
}

func (s *Server) buildAO3HTMLEpub(ctx context.Context, img *models.File, bm *models.BookMetadata, extra map[string]any) ([]byte, error) {
	raw, err := os.ReadFile(img.CanonicalPath)
	if err != nil {
		return nil, err
	}
	content, err := parseAO3HTMLDocument(raw)
	if err != nil {
		return nil, err
	}
	chapters := make([]ranobelib.EbookChapter, 0, len(content.Chapters)+2)
	if content.Preface != nil {
		chapters = append(chapters, *content.Preface)
	}
	chapters = append(chapters, content.Chapters...)
	if content.Afterword != nil {
		chapters = append(chapters, *content.Afterword)
	}
	tags, err := s.ao3HTMLConvertTags(img.ID)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(tags))
	for _, t := range tags {
		names = append(names, t.Name)
	}
	title := strings.TrimSpace(bm.Title)
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(img.CanonicalPath), filepath.Ext(img.CanonicalPath))
	}
	language := strings.TrimSpace(bm.Language)
	if language == "" {
		if raw, ok := extra["ao3_language"].(string); ok {
			language = ao3LanguageCode(raw)
		}
	}
	if language == "" {
		language = "en"
	}
	source := strings.TrimSpace(bm.Source)
	if source == "" {
		if raw, ok := extra["ao3_url"].(string); ok {
			source = strings.TrimSpace(raw)
		}
	}
	ebook := ranobelib.Ebook{
		Title: title, Author: bm.Author, Series: bm.Series, SeriesIndex: bm.SeriesIndex,
		Language: language, Description: bm.Summary, SourceURL: source, Year: bm.Year,
		Tags: names, Chapters: chapters,
	}
	if wk, err := works.ByFile(s.db(), img.ID); err == nil && wk != nil {
		if e := wk.EditionForFile(img.ID); e != nil {
			ebook.Publisher = e.Publisher
			ebook.Translator = e.Translator
		}
	}
	var buf bytes.Buffer
	if err := ranobelib.BuildEPUB(ctx, noDownloadImages{}, ebook, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func ao3HTMLConversionExtraJSON(extra map[string]any, source string) (string, error) {
	out := make(map[string]any, len(extra)+1)
	for k, v := range extra {
		out[k] = v
	}
	out["ao3_format"] = "epub"
	if _, ok := out["ao3_url"]; !ok && strings.TrimSpace(source) != "" {
		out["ao3_url"] = strings.TrimSpace(source)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// finalizeAO3HTMLConversion follows the FB2 conversion flow: the staged EPUB
// replaces the HTML row and the original HTML is moved to the trash.
func (s *Server) finalizeAO3HTMLConversion(img *models.File, bm *models.BookMetadata, extra map[string]any, stage string) (bool, error) {
	extraJSON, err := ao3HTMLConversionExtraJSON(extra, bm.Source)
	if err != nil {
		return false, err
	}
	updated := *bm
	updated.Extra = extraJSON
	removed, err := s.finalizeConversion(img, &updated, stage)
	if err != nil {
		return removed, err
	}
	if _, err := s.db().Write.Exec(`UPDATE book_metadata SET extra = ? WHERE file_id = ?`, extraJSON, img.ID); err != nil {
		logx.Warnf("convert AO3 HTML %d: save EPUB metadata: %v", img.ID, err)
	}
	return removed, nil
}
