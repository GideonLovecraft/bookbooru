package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"bookbooru/internal/db"
	"bookbooru/internal/gallery"
	"bookbooru/internal/library"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/works"
)

// batchMergeWorks folds the selected books into the work of the first selected
// row. Same-language files become formats/copies; other languages become
// editions. The first selected row is the target work.
func (s *Server) batchMergeWorks(w http.ResponseWriter, r *http.Request) {
	targetWork, _ := strconv.ParseInt(r.FormValue("target_work"), 10, 64)
	s.startScopedJob(w, r, "merge-works", models.JobTypeTag, false, func(ids []int64) {
		s.runMergeWorks(ids, targetWork)
	})
}

func (s *Server) runMergeWorks(ids []int64, targetWork int64) {
	targetID := int64(0)
	seen := map[int64]bool{}
	var sources []int64
	var workIDs []int64
	for _, fileID := range ids {
		wid := s.workIDForFile(fileID)
		if wid == 0 {
			continue
		}
		if seen[wid] {
			continue
		}
		seen[wid] = true
		workIDs = append(workIDs, wid)
	}
	// The preview lets the user pick any selected work as the target; when
	// none is supplied the first selected work wins.
	if targetWork != 0 && seen[targetWork] {
		targetID = targetWork
	}
	for _, wid := range workIDs {
		if targetID == 0 {
			targetID = wid
			continue
		}
		if wid != targetID {
			sources = append(sources, wid)
		}
	}
	if targetID == 0 || len(sources) == 0 {
		s.jobs.Fail("Select at least two different books to merge.")
		return
	}
	res, err := works.Merge(s.db(), targetID, sources)
	if err != nil {
		logx.Warnf("merge works: %v", err)
		s.jobs.Fail(err.Error())
		return
	}
	s.afterWorkChange(targetID)
	s.jobs.Complete(fmt.Sprintf("Merged %d work%s into work #%d: %d file%s moved.",
		res.SourceWorks, plural(res.SourceWorks), targetID, res.MovedFiles, plural(res.MovedFiles)))
}

type mergeCandidate struct {
	WorkID       int64    `json:"work_id"`
	FileID       int64    `json:"file_id"`
	Title        string   `json:"title"`
	Author       string   `json:"author"`
	Formats      []string `json:"formats"`
	Languages    []string `json:"languages"`
	FileCount    int      `json:"file_count"`
	EditionCount int      `json:"edition_count"`
}

type mergeAction struct {
	WorkID   int64  `json:"work_id"`
	Title    string `json:"title"`
	Language string `json:"language"`
	Kind     string `json:"kind"` // format | edition
}

type mergePreviewData struct {
	TargetWorkID int64            `json:"target_work_id"`
	Target       *mergeCandidate  `json:"target"`
	Works        []mergeCandidate `json:"works"`
	Actions      []mergeAction    `json:"actions"`
}

const mergeCandidateSQL = `SELECT w.id, w.primary_file_id, COALESCE(bm.title,''), COALESCE(bm.author,''),
	COALESCE((SELECT group_concat(DISTINCT wf.format) FROM work_files wf WHERE wf.work_id = w.id),''),
	COALESCE((SELECT group_concat(DISTINCT CASE WHEN COALESCE(e.language,'') = '' THEN char(1) ELSE e.language END) FROM editions e WHERE e.work_id = w.id),''),
	(SELECT COUNT(*) FROM work_files wf WHERE wf.work_id = w.id),
	(SELECT COUNT(*) FROM editions e WHERE e.work_id = w.id)
	FROM works w
	JOIN files i ON i.id = w.primary_file_id
	LEFT JOIN book_metadata bm ON bm.file_id = i.id`

func scanMergeCandidate(scan func(...any) error) (*mergeCandidate, error) {
	var c mergeCandidate
	var formats, languages string
	if err := scan(&c.WorkID, &c.FileID, &c.Title, &c.Author, &formats, &languages, &c.FileCount, &c.EditionCount); err != nil {
		return nil, err
	}
	c.Formats = splitCSV(formats)
	c.Languages = splitCSV(languages)
	return &c, nil
}

func splitCSV(raw string) []string {
	out := []string{}
	for _, part := range strings.Split(raw, ",") {
		if strings.Contains(part, "\x01") {
			out = append(out, "")
			continue
		}
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func (s *Server) mergeCandidateForWork(workID int64) *mergeCandidate {
	row := s.db().Read.QueryRow(mergeCandidateSQL+` WHERE w.id = ?`, workID)
	c, err := scanMergeCandidate(row.Scan)
	if err != nil {
		return nil
	}
	return c
}

// mergeCandidates searches the library for works that can be added to the
// current work (title/author contains q, never the current work).
func (s *Server) mergeCandidates(w http.ResponseWriter, r *http.Request) {
	exclude, _ := strconv.ParseInt(r.URL.Query().Get("exclude_work"), 10, 64)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	query := mergeCandidateSQL + ` WHERE w.id <> ? AND i.is_missing = 0`
	args := []any{exclude}
	if q != "" {
		pat := "%" + db.EscapeLike(q) + "%"
		query += ` AND (LOWER(COALESCE(bm.title,'')) LIKE LOWER(?) ESCAPE '\' OR LOWER(COALESCE(bm.author,'')) LIKE LOWER(?) ESCAPE '\')`
		args = append(args, pat, pat)
	}
	if r.URL.Query().Get("same_language") == "1" {
		query += ` AND EXISTS (SELECT 1 FROM editions e WHERE e.work_id = w.id AND e.language = ?)`
		args = append(args, r.URL.Query().Get("language"))
	}
	query += ` ORDER BY bm.title COLLATE NOCASE, w.id LIMIT 20`
	rows, err := s.db().Read.Query(query, args...)
	if err != nil {
		http.Error(w, "Could not search works.", http.StatusInternalServerError)
		return
	}
	defer func() { _ = rows.Close() }()
	out := []mergeCandidate{}
	for rows.Next() {
		if c, err := scanMergeCandidate(rows.Scan); err == nil {
			out = append(out, *c)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"works": out})
}

// mergePreview describes what merging selected file IDs into the target work
// would do before anything is written: same-language files become formats or
// copies, other languages become editions.
func (s *Server) mergePreview(w http.ResponseWriter, r *http.Request) {
	ids := parseIDList([]string{r.URL.Query().Get("ids")})
	targetWork, _ := strconv.ParseInt(r.URL.Query().Get("target_work"), 10, 64)
	seen := map[int64]bool{}
	out := mergePreviewData{Works: []mergeCandidate{}, Actions: []mergeAction{}}
	for _, fileID := range ids {
		wid := s.workIDForFile(fileID)
		if wid == 0 || seen[wid] {
			continue
		}
		seen[wid] = true
		if c := s.mergeCandidateForWork(wid); c != nil {
			out.Works = append(out.Works, *c)
		}
	}
	var target *mergeCandidate
	if targetWork != 0 {
		for i := range out.Works {
			if out.Works[i].WorkID == targetWork {
				target = &out.Works[i]
				break
			}
		}
		if target == nil {
			target = s.mergeCandidateForWork(targetWork)
		}
	}
	if target == nil && len(out.Works) > 0 {
		target = &out.Works[0]
	}
	sourceCount := 0
	if target != nil {
		for _, c := range out.Works {
			if c.WorkID != target.WorkID {
				sourceCount++
			}
		}
	}
	if target == nil || sourceCount == 0 {
		http.Error(w, "Select at least two different books to merge.", http.StatusBadRequest)
		return
	}
	out.Target = target
	out.TargetWorkID = target.WorkID
	// Target first, then the others in selection order.
	ordered := []mergeCandidate{*target}
	for _, c := range out.Works {
		if c.WorkID != target.WorkID {
			ordered = append(ordered, c)
		}
	}
	out.Works = ordered
	targetLangs := map[string]bool{}
	for _, lang := range target.Languages {
		targetLangs[strings.ToLower(lang)] = true
	}
	for _, src := range out.Works {
		if src.WorkID == target.WorkID {
			continue
		}
		for _, lang := range src.Languages {
			kind := "edition"
			if targetLangs[strings.ToLower(lang)] {
				kind = "format"
			}
			out.Actions = append(out.Actions, mergeAction{WorkID: src.WorkID, Title: src.Title, Language: lang, Kind: kind})
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

// addToWork merges one or more existing works into this work. The work page
// uses it for Add format / Add edition; the preview already showed the action.
func (s *Server) addToWork(w http.ResponseWriter, r *http.Request) {
	workID := pathID(r, "id")
	if workID == 0 {
		s.notFoundHandler(w, r)
		return
	}
	if !parseFormOK(w, r) {
		return
	}
	ids := parseIDList(r.Form["ids"])
	if len(ids) == 0 {
		ids = parseIDList([]string{r.FormValue("ids")})
	}
	seen := map[int64]bool{workID: true}
	var sources []int64
	for _, fileID := range ids {
		wid := s.workIDForFile(fileID)
		if wid == 0 || seen[wid] {
			continue
		}
		seen[wid] = true
		sources = append(sources, wid)
	}
	if len(sources) == 0 {
		http.Error(w, "Choose at least one other book to add.", http.StatusBadRequest)
		return
	}
	res, err := works.Merge(s.db(), workID, sources)
	if err != nil {
		logx.Warnf("add to work %d: %v", workID, err)
		http.Error(w, "Could not add the selected books.", http.StatusInternalServerError)
		return
	}
	s.afterWorkChange(workID)
	logx.Infof("added %d file(s) from %d work(s) to work %d", res.MovedFiles, res.SourceWorks, workID)
	http.Redirect(w, r, fmt.Sprintf("/works/%d", workID), http.StatusSeeOther)
}

// setWorkPrimary makes a file the work's default (cover, Continue fallback).
func (s *Server) setWorkPrimary(w http.ResponseWriter, r *http.Request) {
	workID := pathID(r, "id")
	fileID := pathID(r, "fileID")
	if workID == 0 || fileID == 0 || s.workIDForFile(fileID) != workID {
		s.notFoundHandler(w, r)
		return
	}
	if err := works.SetPrimary(s.db(), workID, fileID); err != nil {
		logx.Warnf("set work primary: %v", err)
		http.Error(w, "Could not set the default file.", http.StatusInternalServerError)
		return
	}
	if cx := s.active(); cx != nil {
		cx.InvalidateCaches()
	}
	http.Redirect(w, r, fmt.Sprintf("/works/%d", workID), http.StatusSeeOther)
}

// setWorkFormatMain makes a file the main file for its edition+format. With
// two EPUB copies this picks which one Read opens.
func (s *Server) setWorkFormatMain(w http.ResponseWriter, r *http.Request) {
	workID := pathID(r, "id")
	fileID := pathID(r, "fileID")
	if workID == 0 || fileID == 0 || s.workIDForFile(fileID) != workID {
		s.notFoundHandler(w, r)
		return
	}
	if err := works.SetFormatPrimary(s.db(), workID, fileID); err != nil {
		logx.Warnf("set format main: %v", err)
		http.Error(w, "Could not set the format main file.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/works/%d", workID), http.StatusSeeOther)
}

// deleteWorkFile permanently deletes one file's bytes and row. It is never a
// recoverable trash operation. Other files keep the work alive; when this was
// the last file, the work stays as a metadata-only ghost (Delete book removes
// the work itself).
func (s *Server) deleteWorkFile(w http.ResponseWriter, r *http.Request) {
	workID := pathID(r, "id")
	fileID := pathID(r, "fileID")
	if workID == 0 || fileID == 0 || s.workIDForFile(fileID) != workID {
		s.notFoundHandler(w, r)
		return
	}
	wk, err := works.ByID(s.db(), workID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	last := len(wk.Files) <= 1
	var target int64
	if !last {
		target, err = works.PrepareRemove(s.db(), workID, fileID)
		if err != nil {
			logx.Warnf("prepare remove file %d: %v", fileID, err)
			http.Error(w, "Could not remove the file.", http.StatusInternalServerError)
			return
		}
	}
	if last {
		if err := s.ghostWorkFile(wk, fileID); err != nil {
			logx.Warnf("keep ghost file %d: %v", fileID, err)
			http.Error(w, "Could not keep the book as a ghost.", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/works/%d", workID), http.StatusSeeOther)
		return
	}
	cx := s.active()
	if cx == nil {
		http.Error(w, "No active library.", http.StatusServiceUnavailable)
		return
	}
	res, err := cx.DeleteImages(r.Context(), []int64{fileID}, library.DeleteOptions{}, nil)
	if err != nil || len(res.Deleted) == 0 {
		if err != nil {
			logx.Warnf("remove work file %d: %v", fileID, err)
		}
		http.Error(w, "Could not remove the file.", http.StatusInternalServerError)
		return
	}
	if _, err := s.tagSvc().RecalcCount(); err != nil {
		logx.Warnf("remove file: recalc tags: %v", err)
	}
	_ = target
	if last {
		http.Redirect(w, r, fmt.Sprintf("/works/%d", workID), http.StatusSeeOther)
		return
	}
	if err := s.syncWorkDerivedTags(workID); err != nil {
		logx.Warnf("remove file: derived tags: %v", err)
	}
	http.Redirect(w, r, fmt.Sprintf("/works/%d", workID), http.StatusSeeOther)
}

// removeWorkFile unlinks a file from the work. The file is not deleted: it
// becomes its own single-file work.
func (s *Server) removeWorkFile(w http.ResponseWriter, r *http.Request) {
	workID := pathID(r, "id")
	fileID := pathID(r, "fileID")
	if workID == 0 || fileID == 0 || s.workIDForFile(fileID) != workID {
		s.notFoundHandler(w, r)
		return
	}
	wk, err := works.ByID(s.db(), workID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	oldPrimary := wk.PrimaryFileID
	newID, err := works.DetachFile(s.db(), workID, fileID)
	if err != nil {
		logx.Warnf("detach file %d from work %d: %v", fileID, workID, err)
		http.Error(w, "Could not remove the file from the book.", http.StatusBadRequest)
		return
	}
	s.restoreDetachedMeta(oldPrimary, []int64{fileID})
	s.afterWorkChange(workID, newID)
	http.Redirect(w, r, fmt.Sprintf("/works/%d", newID), http.StatusSeeOther)
}

// removeWorkEdition unlinks a language edition from the work. Its files are
// kept; they become a new single-edition work.
func (s *Server) removeWorkEdition(w http.ResponseWriter, r *http.Request) {
	workID := pathID(r, "id")
	editionID := pathID(r, "editionID")
	if workID == 0 || editionID == 0 {
		s.notFoundHandler(w, r)
		return
	}
	wk, err := works.ByID(s.db(), workID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	oldPrimary := wk.PrimaryFileID
	var editionFiles []int64
	for _, f := range wk.Files {
		if f.EditionID == editionID {
			editionFiles = append(editionFiles, f.FileID)
		}
	}
	newID, err := works.DetachEdition(s.db(), workID, editionID)
	if err != nil {
		logx.Warnf("detach edition %d from work %d: %v", editionID, workID, err)
		http.Error(w, "Could not remove the edition from the book.", http.StatusBadRequest)
		return
	}
	s.restoreDetachedMeta(oldPrimary, editionFiles)
	s.afterWorkChange(workID, newID)
	http.Redirect(w, r, fmt.Sprintf("/works/%d", newID), http.StatusSeeOther)
}

// restoreDetachedMeta repairs a copy whose book_metadata was inherited from
// the old work (its title/author equal the old primary's). It re-reads the
// file's own embedded metadata and regenerates its metadata tags, so the
// restored book page shows its own title instead of the work's.
func (s *Server) restoreDetachedMeta(oldPrimary int64, files []int64) {
	if oldPrimary == 0 {
		return
	}
	old, err := gallery.LoadBookMeta(s.db().Read, oldPrimary)
	if err != nil || strings.TrimSpace(old.Title) == "" {
		return
	}
	cx := s.active()
	for _, fileID := range files {
		if fileID == oldPrimary {
			continue
		}
		cur, err := gallery.LoadBookMeta(s.db().Read, fileID)
		if err != nil || cur.Title == "" || cur.Title != old.Title || cur.Author != old.Author {
			continue
		}
		restored, err := gallery.RestoreEmbeddedBookMeta(s.db(), fileID)
		if err != nil || !restored || cx == nil {
			continue
		}
		// Metadata-owned tags were inherited from the old work (e.g. its
		// series/year). Drop them before regenerating from the file's own
		// metadata.
		if _, ownTags, err := s.tagSvc().GetWorkTags(fileID); err == nil {
			for _, t := range ownTags {
				if gallery.IsMetadataTagCategory(t.Category) {
					_, _ = s.tagSvc().RemoveTagFromImage(fileID, t.TagID)
				}
			}
		}
		if err := gallery.GenerateBookMetadataTags(cx.Handle, fileID); err != nil {
			logx.Warnf("restored meta tags for %d: %v", fileID, err)
		}
	}
}

// afterWorkChange refreshes derived tags, tag counts, sidecars and caches for
// both sides of a detach.
func (s *Server) afterWorkChange(workIDs ...int64) {
	for _, id := range workIDs {
		if id != 0 {
			if err := s.syncWorkDerivedTags(id); err != nil {
				logx.Warnf("derived tags for work %d: %v", id, err)
			}
			if wk, err := works.ByID(s.db(), id); err == nil {
				s.ensureWorkSidecars(wk)
			}
		}
	}
	if _, err := s.tagSvc().RecalcCount(); err != nil {
		logx.Warnf("recalc tags: %v", err)
	}
	if cx := s.active(); cx != nil {
		cx.InvalidateCaches()
	}
}

// ghostWorkFile keeps a work as a metadata-only ghost when its last file is
// removed: the bytes are deleted permanently and the row becomes a placeholder.
func (s *Server) ghostWorkFile(wk *works.Work, fileID int64) error {
	img, err := loadImage(context.Background(), s.db(), fileID)
	if err != nil {
		return err
	}
	if img.CanonicalPath != "" {
		if err := os.Remove(img.CanonicalPath); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	_, err = s.db().Write.Exec(
		`UPDATE files SET sha256 = ?, md5 = '', canonical_path = '', folder_path = '',
		 file_type = ?, file_size = 0, width = NULL, height = NULL, page_count = NULL,
		 is_ghost = 1, is_missing = 0, phash = NULL WHERE id = ?`,
		ghostSHA(), models.FileTypeGhost, fileID)
	if err != nil {
		return err
	}
	if _, err := s.db().Write.Exec(`DELETE FROM file_paths WHERE file_id = ?`, fileID); err != nil {
		return err
	}
	if err := s.syncWorkDerivedTags(wk.ID); err != nil {
		logx.Warnf("ghost file: derived tags: %v", err)
	}
	if cx := s.active(); cx != nil {
		cx.InvalidateCaches()
	}
	return nil
}

// deleteWork permanently deletes a whole work and all its files.
func (s *Server) deleteWork(w http.ResponseWriter, r *http.Request) {
	workID := pathID(r, "id")
	if workID == 0 {
		s.notFoundHandler(w, r)
		return
	}
	wk, err := works.ByID(s.db(), workID)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	ids := make([]int64, 0, len(wk.Files))
	for _, f := range wk.Files {
		ids = append(ids, f.FileID)
	}
	cx := s.active()
	if cx == nil {
		http.Error(w, "No active library.", http.StatusServiceUnavailable)
		return
	}
	if len(ids) > 0 {
		// Work first, so file deletes cannot trip the works.primary_file_id
		// uniqueness when another work shares a successor.
		if _, err := s.db().Write.Exec(`DELETE FROM works WHERE id = ?`, workID); err != nil {
			logx.Warnf("delete work %d: %v", workID, err)
			http.Error(w, "Could not delete the work.", http.StatusInternalServerError)
			return
		}
		res, err := cx.DeleteImages(r.Context(), ids, library.DeleteOptions{ContinuePastFailure: true}, nil)
		if err != nil || len(res.Deleted) == 0 {
			if err != nil {
				logx.Warnf("delete work %d files: %v", workID, err)
			}
			http.Error(w, "Could not delete all files.", http.StatusInternalServerError)
			return
		}
	}
	if _, err := s.tagSvc().RecalcCount(); err != nil {
		logx.Warnf("delete work: recalc tags: %v", err)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func pathID(r *http.Request, name string) int64 {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}
