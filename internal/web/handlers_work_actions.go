package web

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"bookbooru/internal/library"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/works"
)

// batchMergeWorks folds the selected books into the work of the first selected
// row. Same-language files become formats/copies; other languages become
// editions. The first selected row is the target work.
func (s *Server) batchMergeWorks(w http.ResponseWriter, r *http.Request) {
	s.startScopedJob(w, r, "merge-works", models.JobTypeTag, false, func(ids []int64) {
		s.runMergeWorks(ids)
	})
}

func (s *Server) runMergeWorks(ids []int64) {
	targetID := int64(0)
	seen := map[int64]bool{}
	var sources []int64
	for _, fileID := range ids {
		wid := s.workIDForFile(fileID)
		if wid == 0 {
			continue
		}
		if targetID == 0 {
			targetID = wid
			seen[wid] = true
			continue
		}
		if !seen[wid] {
			seen[wid] = true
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
	newID, err := works.DetachFile(s.db(), workID, fileID)
	if err != nil {
		logx.Warnf("detach file %d from work %d: %v", fileID, workID, err)
		http.Error(w, "Could not remove the file from the book.", http.StatusBadRequest)
		return
	}
	s.afterWorkChange(workID, newID)
	http.Redirect(w, r, fmt.Sprintf("/works/%d", workID), http.StatusSeeOther)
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
	newID, err := works.DetachEdition(s.db(), workID, editionID)
	if err != nil {
		logx.Warnf("detach edition %d from work %d: %v", editionID, workID, err)
		http.Error(w, "Could not remove the edition from the book.", http.StatusBadRequest)
		return
	}
	s.afterWorkChange(workID, newID)
	http.Redirect(w, r, fmt.Sprintf("/works/%d", workID), http.StatusSeeOther)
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
		`UPDATE images SET sha256 = ?, md5 = '', canonical_path = '', folder_path = '',
		 file_type = ?, file_size = 0, width = NULL, height = NULL, page_count = NULL,
		 is_ghost = 1, is_missing = 0, phash = NULL WHERE id = ?`,
		ghostSHA(), models.FileTypeGhost, fileID)
	if err != nil {
		return err
	}
	if _, err := s.db().Write.Exec(`DELETE FROM image_paths WHERE image_id = ?`, fileID); err != nil {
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
