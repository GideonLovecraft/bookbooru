package web

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/api"
	"bookbooru/internal/book"
	"bookbooru/internal/config"
	"bookbooru/internal/gallery"
	"bookbooru/internal/library"
	"bookbooru/internal/tags"
)

const (
	coverKindGhost   = "ghost"
	coverKindDefault = "default"
	coverKindLoader  = "loader"
	coverKindTag     = "tag"
)

//go:embed cover_defaults/*.jpg
var defaultCoverAssets embed.FS

var coverFileNameRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+\.jpg$`)

type coverAssignmentView struct {
	Index      int
	Kind       string
	Targets    []string
	TargetText string
	Image      string
}

func coverAssignmentTargets(assignment config.CoverAssignment) []string {
	if len(assignment.Targets) > 0 {
		return assignment.Targets
	}
	if assignment.Target != "" {
		return []string{assignment.Target}
	}
	return nil
}

func coverAssignmentViews(assignments []config.CoverAssignment) []coverAssignmentView {
	views := make([]coverAssignmentView, len(assignments))
	for i, assignment := range assignments {
		targets := coverAssignmentTargets(assignment)
		views[i] = coverAssignmentView{
			Index: i, Kind: assignment.Kind, Targets: targets,
			TargetText: strings.Join(targets, ", "), Image: assignment.Image,
		}
	}
	rank := func(kind string) int {
		switch kind {
		case coverKindGhost:
			return 0
		case coverKindDefault:
			return 1
		case coverKindLoader:
			return 2
		case coverKindTag:
			return 3
		}
		return 4
	}
	sort.SliceStable(views, func(i, j int) bool { return rank(views[i].Kind) < rank(views[j].Kind) })
	return views
}

func (s *Server) coversDir() string {
	return filepath.Join(s.dataPath(), "covers")
}

func (s *Server) coverAssetPath(name string) string {
	if name == "" || filepath.Base(name) != name || !coverFileNameRe.MatchString(name) {
		return ""
	}
	return filepath.Join(s.coversDir(), name)
}

func defaultCoverAssignments() []config.CoverAssignment {
	return []config.CoverAssignment{
		{Kind: coverKindGhost, Image: "ghost.jpg"},
		{Kind: coverKindDefault, Image: "default.jpg"},
		{Kind: coverKindLoader, Image: "loaders.jpg"},
		{Kind: coverKindTag, Target: "fandom:harry_potter_-_j._k._rowling", Image: "tag-harry_potter.jpg"},
	}
}

// ensureCoverDefaults writes the bundled starter cover files once. A later
// delete is the user's choice and must not be undone on the next start.
func (s *Server) ensureCoverDefaults() error {
	if err := os.MkdirAll(s.coversDir(), 0o755); err != nil {
		return err
	}
	if s.cfgSnapshot().Covers.Initialized {
		return nil
	}
	entries, err := fs.ReadDir(defaultCoverAssets, "cover_defaults")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := filepath.Join(s.coversDir(), entry.Name())
		if _, err := os.Stat(path); err == nil {
			continue
		}
		data, err := defaultCoverAssets.ReadFile("cover_defaults/" + entry.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	return s.withConfig(func(c *config.Config) error {
		if len(c.Covers.Assignments) == 0 {
			c.Covers.Assignments = defaultCoverAssignments()
		}
		c.Covers.Initialized = true
		return nil
	})
}

func (s *Server) coverFileUnused(name string) bool {
	for _, assignment := range s.cfgSnapshot().Covers.Assignments {
		if assignment.Image == name {
			return false
		}
	}
	return true
}

func (s *Server) removeCoverFileIfUnused(name string) {
	if !s.coverFileUnused(name) {
		return
	}
	if path := s.coverAssetPath(name); path != "" {
		_ = os.Remove(path)
	}
}

func (s *Server) serveCoverAsset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	path := s.coverAssetPath(name)
	if path == "" {
		http.NotFound(w, r)
		return
	}
	if _, err := os.Stat(path); err != nil {
		http.NotFound(w, r)
		return
	}
	api.SetGalleryScopedCache(w, "covers", name, path)
	http.ServeFile(w, r, path)
}

func normalizeCoverTag(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	category, name, ok := strings.Cut(raw, ":")
	category = strings.ToLower(strings.TrimSpace(category))
	name = tags.NormalizeName(strings.TrimSpace(name))
	if !ok || category == "" || name == "" {
		return "", errors.New("enter a tag as category:name")
	}
	return category + ":" + name, nil
}

func normalizeCoverTags(raw string) ([]string, error) {
	var parts []string
	var current []string
	flush := func() {
		if len(current) == 0 {
			return
		}
		parts = append(parts, strings.Join(current, " "))
		current = nil
	}
	for _, segment := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r'
	}) {
		flush()
		for _, token := range strings.Fields(segment) {
			if strings.Contains(token, ":") {
				flush()
			}
			current = append(current, token)
		}
	}
	flush()
	if len(parts) == 0 {
		return nil, errors.New("enter at least one tag as category:name")
	}
	seen := make(map[string]bool, len(parts))
	targets := make([]string, 0, len(parts))
	for _, part := range parts {
		target, err := normalizeCoverTag(part)
		if err != nil {
			return nil, err
		}
		if !seen[target] {
			seen[target] = true
			targets = append(targets, target)
		}
	}
	return targets, nil
}

func (s *Server) settingsCoverAssignPost(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCoverBytes+2<<20)
	if err := r.ParseMultipartForm(maxCoverBytes + 1<<20); err != nil {
		writeInlineFlash(w, "err", "Choose a cover image up to 20 MB.")
		return
	}
	kind := strings.TrimSpace(r.FormValue("kind"))
	var targets []string
	switch kind {
	case coverKindGhost, coverKindDefault, coverKindLoader:
	case coverKindTag:
		var err error
		targets, err = normalizeCoverTags(r.FormValue("tag"))
		if err != nil {
			writeInlineFlash(w, "err", err.Error())
			return
		}
	default:
		writeInlineFlash(w, "err", "Choose what this cover is assigned to.")
		return
	}
	src, _, err := r.FormFile("image")
	if err != nil {
		writeInlineFlash(w, "err", "Choose a cover image.")
		return
	}
	defer func() { _ = src.Close() }()
	if err := os.MkdirAll(s.coversDir(), 0o755); err != nil {
		writeInlineFlash(w, "err", "Could not store the cover.")
		return
	}
	tmp := filepath.Join(s.coversDir(), fmt.Sprintf(".upload-%d.jpg", time.Now().UnixNano()))
	if err := book.WriteCustomCover(src, tmp); err != nil {
		_ = os.Remove(tmp)
		writeInlineFlash(w, "err", "That image could not be decoded.")
		return
	}
	name := fmt.Sprintf("%s-%d.jpg", kind, time.Now().UnixNano())
	dst := filepath.Join(s.coversDir(), name)
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		writeInlineFlash(w, "err", "Could not store the cover.")
		return
	}
	var oldImages []string
	err = s.withConfig(func(c *config.Config) error {
		next := make([]config.CoverAssignment, 0, len(c.Covers.Assignments)+1)
		if kind == coverKindTag {
			wanted := make(map[string]bool, len(targets))
			for _, target := range targets {
				wanted[target] = true
			}
			for _, assignment := range c.Covers.Assignments {
				if assignment.Kind != coverKindTag {
					next = append(next, assignment)
					continue
				}
				existing := coverAssignmentTargets(assignment)
				remaining := make([]string, 0, len(existing))
				for _, target := range existing {
					if !wanted[target] {
						remaining = append(remaining, target)
					}
				}
				if len(remaining) == len(existing) {
					next = append(next, assignment)
					continue
				}
				oldImages = append(oldImages, assignment.Image)
				if len(remaining) > 0 {
					assignment.Target = ""
					assignment.Targets = remaining
					next = append(next, assignment)
				}
			}
			next = append(next, config.CoverAssignment{Kind: coverKindTag, Targets: targets, Image: name})
		} else {
			replaced := false
			for _, assignment := range c.Covers.Assignments {
				if assignment.Kind != kind {
					next = append(next, assignment)
					continue
				}
				oldImages = append(oldImages, assignment.Image)
				if !replaced {
					next = append(next, config.CoverAssignment{Kind: kind, Image: name})
					replaced = true
				}
			}
			if !replaced {
				next = append(next, config.CoverAssignment{Kind: kind, Image: name})
			}
		}
		c.Covers.Assignments = next
		c.Covers.Initialized = true
		return nil
	})
	if err != nil {
		_ = os.Remove(dst)
		writeInlineFlash(w, "err", "Could not save the cover assignment.")
		return
	}
	for _, old := range oldImages {
		if old != "" && old != name {
			s.removeCoverFileIfUnused(old)
		}
	}
	s.writeCoverAssignmentsUpdate(w, "settings.covers.saved")
}

func (s *Server) settingsCoverDeletePost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeInlineFlash(w, "err", "Could not read that assignment.")
		return
	}
	index, err := strconv.Atoi(r.FormValue("index"))
	assignments := s.cfgSnapshot().Covers.Assignments
	if err != nil || index < 0 || index >= len(assignments) {
		writeInlineFlash(w, "err", "That cover assignment no longer exists.")
		return
	}
	removed := assignments[index].Image
	err = s.withConfig(func(c *config.Config) error {
		if index >= len(c.Covers.Assignments) {
			return errors.New("cover assignment no longer exists")
		}
		next := append([]config.CoverAssignment(nil), c.Covers.Assignments[:index]...)
		next = append(next, c.Covers.Assignments[index+1:]...)
		c.Covers.Assignments = next
		c.Covers.Initialized = true
		return nil
	})
	if err != nil {
		writeInlineFlash(w, "err", "Could not save the cover assignment.")
		return
	}
	if removed != "" {
		s.removeCoverFileIfUnused(removed)
	}
	s.writeCoverAssignmentsUpdate(w, "settings.covers.deleted")
}

// Successful changes swap only the assignment rows and their status line.
// The inputs stay on the page, so the upload form can clear itself without a reload.
func (s *Server) writeCoverAssignmentsUpdate(w http.ResponseWriter, message string) {
	w.Header().Set("X-Cover-Saved", "1")
	writeInlineFlash(w, "ok", message)
	s.renderTemplate(w, "settings_covers_list", map[string]any{
		"Assignments": coverAssignmentViews(s.cfgSnapshot().Covers.Assignments),
		"OOB":         true,
	})
}

// bookCoverTagKeys fetches a book's tags once so any number of tag rules can
// be checked in memory without another SQL round trip per target.
func bookCoverTagKeys(cx *library.Gallery, fileID int64) map[string]bool {
	keys := make(map[string]bool)
	rows, err := cx.DB.Read.Query(`SELECT c.name, t.name
		FROM work_tags wt
		JOIN tags t ON t.id = wt.tag_id
		JOIN tag_categories c ON c.id = t.category_id
		WHERE wt.file_id = ?`, fileID)
	if err != nil {
		return keys
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var category, name string
		if rows.Scan(&category, &name) == nil {
			keys[strings.ToLower(category)+":"+name] = true
		}
	}
	return keys
}

func isDownloadedBook(extra string) bool {
	var values map[string]any
	if json.Unmarshal([]byte(extra), &values) != nil {
		return false
	}
	return downloadSourceLabelMap(values) != ""
}

// coverAssignedPath returns the assignment cover for a book. Tag, ghost and
// loader assignments are deliberate overrides of embedded art; default only
// fills a fallback thumbnail with no embedded cover.
func (s *Server) coverAssignedPath(cx *library.Gallery, fileID int64) string {
	assignments := s.cfgSnapshot().Covers.Assignments
	var tags map[string]bool
	for _, assignment := range assignments {
		if assignment.Kind != coverKindTag {
			continue
		}
		if tags == nil {
			tags = bookCoverTagKeys(cx, fileID)
		}
		for _, target := range coverAssignmentTargets(assignment) {
			if tags[target] {
				if path := s.existingCoverPath(assignment.Image); path != "" {
					return path
				}
				break
			}
		}
	}
	var ghost int
	var extra string
	err := cx.DB.Read.QueryRow(`SELECT f.is_ghost, COALESCE(m.extra, '')
		FROM files f LEFT JOIN book_metadata m ON m.file_id = f.id WHERE f.id = ?`, fileID).Scan(&ghost, &extra)
	if err != nil {
		return ""
	}
	kinds := []string{}
	if ghost != 0 {
		kinds = append(kinds, coverKindGhost)
	} else if isDownloadedBook(extra) {
		kinds = append(kinds, coverKindLoader)
	}
	if _, err := os.Stat(gallery.CoverFallbackMarkerPath(cx.ThumbnailsPath, fileID)); err == nil {
		kinds = append(kinds, coverKindDefault)
	}
	for _, kind := range kinds {
		for _, assignment := range assignments {
			if assignment.Kind == kind {
				if path := s.existingCoverPath(assignment.Image); path != "" {
					return path
				}
			}
		}
	}
	return ""
}

func (s *Server) existingCoverPath(name string) string {
	path := s.coverAssetPath(name)
	if path == "" {
		return ""
	}
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

// ensureCoverOwnershipMarkers backfills the own/fallback state for thumbnails
// generated before cover assignments existed. Future rebuilds write it directly.
func (s *Server) ensureCoverOwnershipMarkers(cx *library.Gallery) {
	rows, err := cx.DB.Read.Query(`SELECT id, canonical_path, file_type FROM files
		WHERE is_missing = 0 AND is_ghost = 0
		  AND file_type IN ('epub', 'pdf', 'fb2', 'html', 'mobi', 'azw3')`)
	if err != nil {
		return
	}
	type bookRow struct {
		id       int64
		path     string
		fileType string
	}
	var books []bookRow
	for rows.Next() {
		var book bookRow
		if rows.Scan(&book.id, &book.path, &book.fileType) == nil {
			books = append(books, book)
		}
	}
	_ = rows.Close()
	for _, book := range books {
		if _, err := os.Stat(gallery.CoverFallbackMarkerPath(cx.ThumbnailsPath, book.id)); err == nil {
			continue
		}
		if _, err := os.Stat(gallery.CoverOwnMarkerPath(cx.ThumbnailsPath, book.id)); err == nil {
			continue
		}
		if err := gallery.Rebuild(book.path, cx.ThumbnailsPath, book.id, book.fileType); err != nil {
			continue
		}
	}
}
