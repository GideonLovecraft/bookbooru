package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/library"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/tags"
)

type ao3TagSyncState struct {
	InProgress bool                         `json:"in_progress"`
	Gallery    string                       `json:"gallery,omitempty"`
	WorkID     int64                        `json:"work_id,omitempty"`
	WorkIDs    []int64                      `json:"work_ids,omitempty"`
	StartedAt  time.Time                    `json:"started_at,omitempty"`
	Pages      map[string]*ao3.TagPage      `json:"pages,omitempty"`
	History    map[string]ao3WorkTagHistory `json:"history,omitempty"`
	Force      bool                         `json:"force,omitempty"`
	// BeforeReady is the per-work readiness snapshot for the active pass. It
	// lets the history page show newly synced tags while the pass is running.
	BeforeReady map[string]map[string]bool `json:"before_ready,omitempty"`
}

func (s *Server) loadAO3TagState() ao3TagSyncState {
	return s.loadAO3TagStateFor(s.active())
}

func (s *Server) loadAO3TagStateFor(cx *library.Gallery) ao3TagSyncState {
	s.ao3TagMu.Lock()
	defer s.ao3TagMu.Unlock()
	return s.loadAO3TagStateLockedFor(cx)
}

func (s *Server) loadAO3TagStateLocked() ao3TagSyncState {
	return s.loadAO3TagStateLockedFor(s.active())
}

func (s *Server) loadAO3TagStateLockedFor(cx *library.Gallery) ao3TagSyncState {
	st := ao3TagSyncState{Pages: map[string]*ao3.TagPage{}}
	if cx == nil || cx.DB == nil {
		return st
	}
	var raw string
	if err := cx.DB.Read.QueryRow(`SELECT state FROM ao3_tag_sync_state WHERE id = 1`).Scan(&raw); err != nil {
		return st
	}
	if json.Unmarshal([]byte(raw), &st) != nil {
		return ao3TagSyncState{Pages: map[string]*ao3.TagPage{}}
	}
	if st.Pages == nil {
		st.Pages = map[string]*ao3.TagPage{}
	}
	if st.History == nil {
		st.History = map[string]ao3WorkTagHistory{}
	}
	for _, page := range st.Pages {
		if page != nil && page.Name != "" {
			st.Pages[ao3TagKey(page.Name)] = page
		}
	}
	return st
}

func (s *Server) saveAO3TagState(st ao3TagSyncState) error {
	return s.saveAO3TagStateFor(s.active(), st)
}

func (s *Server) saveAO3TagStateFor(cx *library.Gallery, st ao3TagSyncState) error {
	s.ao3TagMu.Lock()
	defer s.ao3TagMu.Unlock()
	return s.saveAO3TagStateLockedFor(cx, st)
}

func (s *Server) saveAO3TagStateLocked(st ao3TagSyncState) error {
	return s.saveAO3TagStateLockedFor(s.active(), st)
}

func (s *Server) saveAO3TagStateLockedFor(cx *library.Gallery, st ao3TagSyncState) error {
	if cx == nil || cx.DB == nil {
		return errors.New("no active library")
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	_, err = cx.DB.Write.Exec(`INSERT INTO ao3_tag_sync_state (id, state) VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET state = excluded.state`, string(raw))
	return err
}

func (s *Server) beginAO3TagSync(cx *library.Gallery, workID int64, force bool) error {
	var ids []int64
	if workID != 0 {
		ids = []int64{workID}
	}
	return s.beginAO3TagSyncIDs(cx, ids, force)
}

func (s *Server) beginAO3TagSyncIDs(cx *library.Gallery, workIDs []int64, force bool) error {
	return s.startAO3TagSyncJob(cx, workIDs, force, false)
}

func (s *Server) resumeAO3TagSync(cx *library.Gallery) error {
	st := s.loadAO3TagStateFor(cx)
	if !st.InProgress {
		return errors.New("no paused AO3 tag sync")
	}
	ids := st.WorkIDs
	if len(ids) == 0 && st.WorkID != 0 {
		ids = []int64{st.WorkID}
	}
	return s.startAO3TagSyncJob(cx, ids, st.Force, true)
}

func (s *Server) startAO3TagSyncJob(cx *library.Gallery, workIDs []int64, force, resume bool) error {
	if err := s.jobs.Start(models.JobTypeAO3Tags, cx.Name); err != nil {
		return err
	}
	s.ao3TagMu.Lock()
	st := s.loadAO3TagStateLockedFor(cx)
	st.InProgress = true
	st.Gallery = cx.Name
	st.WorkID = 0
	if len(workIDs) == 1 {
		st.WorkID = workIDs[0]
	}
	st.WorkIDs = append([]int64(nil), workIDs...)
	st.StartedAt = time.Now().UTC()
	st.Force = force
	if !resume {
		st.BeforeReady = nil
	}
	if err := s.saveAO3TagStateLockedFor(cx, st); err != nil {
		logx.Warnf("AO3 tag sync: save resume state: %v", err)
	}
	s.ao3TagMu.Unlock()
	ctx := s.jobs.Context()
	go s.runAO3TagSyncJob(ctx, cx, workIDs, force)
	return nil
}

func (s *Server) runAO3TagSyncJob(ctx context.Context, cx *library.Gallery, workIDs []int64, force bool) {
	defer func() {
		if v := recover(); v != nil {
			logx.Errorf("AO3 tag sync panic: %v", v)
			s.recordAO3TagFailure(cx, workIDs, "AO3 tag sync failed unexpectedly")
			s.jobs.Fail("AO3 tag sync failed unexpectedly")
		}
	}()
	if err := s.runAO3TagSyncIDs(ctx, cx, workIDs, force); err != nil {
		if ctx.Err() != nil {
			stopping := false
			select {
			case <-s.done:
				stopping = true
			default:
			}
			if !stopping {
				s.ao3TagMu.Lock()
				st := s.loadAO3TagStateLockedFor(cx)
				st.InProgress = false
				st.BeforeReady = nil
				_ = s.saveAO3TagStateLockedFor(cx, st)
				s.ao3TagMu.Unlock()
			}
			s.jobs.Complete("AO3 tag sync cancelled")
			return
		}
		s.recordAO3TagFailure(cx, workIDs, err.Error())
		s.jobs.Fail(err.Error())
	}
}

func (s *Server) recordAO3TagFailure(cx *library.Gallery, workIDs []int64, message string) {
	s.ao3TagMu.Lock()
	defer s.ao3TagMu.Unlock()
	state := s.loadAO3TagStateLockedFor(cx)
	works, _ := ao3DownloadedWorksDB(cx.DB)
	if state.History == nil {
		state.History = map[string]ao3WorkTagHistory{}
	}
	now := time.Now().UTC()
	want := map[int64]bool{}
	for _, id := range workIDs {
		want[id] = true
	}
	for _, work := range works {
		if len(want) > 0 && !want[work.ID] {
			continue
		}
		key := ao3WorkHistoryKey(work.ID)
		h := state.History[key]
		h.WorkID, h.Title, h.Author, h.Format = work.ID, work.Title, work.Author, work.Format
		h.Error, h.Status, h.UpdatedAt = message, "error", now
		h.AddedTags = nil
		state.History[key] = h
	}
	state.InProgress = false
	state.BeforeReady = nil
	if err := s.saveAO3TagStateLockedFor(cx, state); err != nil {
		logx.Warnf("AO3 tag sync: save failure state: %v", err)
	}
}

func (s *Server) downloadsAO3TagsStart(w http.ResponseWriter, r *http.Request) {
	s.startAO3TagSync(w, r, nil)
}

func (s *Server) downloadsAO3TagsResume(w http.ResponseWriter, r *http.Request) {
	if s.ao3Auth == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "AO3 session unavailable"})
		return
	}
	if connected, _ := s.ao3Auth.Status(); !connected {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Connect the AO3 browser session first"})
		return
	}
	state := s.loadAO3TagState()
	if !state.InProgress {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "no paused AO3 tag sync"})
		return
	}
	cx := s.active()
	if state.Gallery != "" {
		if saved := s.get(state.Gallery); saved != nil {
			cx = saved
		}
	}
	if cx == nil || cx.TagSvc == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	if err := s.resumeAO3TagSync(cx); err != nil {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "another job is already running"})
		return
	}
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true})
}

func (s *Server) startAO3TagSync(w http.ResponseWriter, r *http.Request, workIDs []int64) {
	if s.ao3Auth == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "AO3 session unavailable"})
		return
	}
	if connected, _ := s.ao3Auth.Status(); !connected {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Connect the AO3 browser session first"})
		return
	}
	cx := s.active()
	if cx == nil || cx.TagSvc == nil {
		writeDownloadJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "no active library"})
		return
	}
	if len(workIDs) > 0 {
		works, err := ao3DownloadedWorksDB(cx.DB)
		if err != nil {
			writeDownloadJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		known := map[int64]bool{}
		for _, work := range works {
			known[work.ID] = true
		}
		for _, workID := range workIDs {
			if !known[workID] {
				writeDownloadJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "AO3 work not found in downloaded sidecars"})
				return
			}
		}
	}
	force := strings.TrimSpace(r.FormValue("force")) == "1"
	if err := s.beginAO3TagSyncIDs(cx, workIDs, force); err != nil {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "another job is already running"})
		return
	}
	writeDownloadJSON(w, http.StatusAccepted, map[string]any{"ok": true})
}

func (s *Server) downloadsAO3TagsStatus(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"ok": true, "running": false}
	if state := s.loadAO3TagState(); state.InProgress {
		out["resumable"] = true
		out["cached_pages"] = len(state.Pages)
		if state.WorkID != 0 {
			out["work_id"] = state.WorkID
		}
		if len(state.WorkIDs) > 1 {
			out["work_ids"] = state.WorkIDs
		}
	} else {
		out["resumable"] = false
	}
	if st := s.jobs.Get(); st != nil && st.JobType == models.JobTypeAO3Tags {
		out["running"] = st.Running
		out["processed"] = st.Processed
		out["total"] = st.Total
		out["message"] = st.Message
		out["summary"] = st.Summary
		out["error"] = st.Error
	}
	if s.ao3 != nil {
		if wait := s.ao3.WaitInfo(); !wait.Until.IsZero() {
			out["wait_until"] = wait.Until.UnixMilli()
			out["wait_kind"] = wait.Kind
			out["wait_reason"] = wait.Reason
		}
		if used, limit := s.ao3.HourUsage(); limit > 0 {
			out["hour_requests"] = used
			out["hour_limit"] = limit
		}
	}
	writeDownloadJSON(w, http.StatusOK, out)
}

func (s *Server) downloadsAO3TagsCancel(w http.ResponseWriter, r *http.Request) {
	st := s.jobs.Get()
	s.ao3TagMu.Lock()
	state := s.loadAO3TagStateLocked()
	if state.InProgress {
		state.InProgress = false
		state.BeforeReady = nil
		if err := s.saveAO3TagStateLocked(state); err != nil {
			logx.Warnf("AO3 tag sync: save cancelled state: %v", err)
		}
	}
	s.ao3TagMu.Unlock()
	if st != nil && st.JobType == models.JobTypeAO3Tags && st.Running {
		s.jobs.Cancel()
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) dropAO3TagCachePost(w http.ResponseWriter, r *http.Request) {
	if st := s.jobs.Get(); st != nil && st.JobType == models.JobTypeAO3Tags && st.Running {
		writeInlineFlash(w, "err", "Stop the AO3 tag sync before dropping cached AO3 tag pages.")
		return
	}
	dropped, err := s.dropAO3TagCache()
	if err != nil {
		writeInlineFlash(w, "err", "Could not drop AO3 tag cache: "+err.Error())
		return
	}
	writeInlineFlash(w, "ok", fmt.Sprintf("Dropped %d cached AO3 tag page%s.", dropped, plural(dropped)))
}

func (s *Server) clearAO3TagHistoryPost(w http.ResponseWriter, r *http.Request) {
	if st := s.jobs.Get(); st != nil && st.JobType == models.JobTypeAO3Tags && st.Running {
		writeInlineFlash(w, "err", "Stop the AO3 tag sync before deleting AO3 tag history.")
		return
	}
	removed, err := s.clearAO3TagHistoryData()
	if err != nil {
		writeInlineFlash(w, "err", "Could not delete AO3 tag history: "+err.Error())
		return
	}
	writeInlineFlash(w, "ok", fmt.Sprintf("Deleted AO3 tag history for %d work%s.", removed, plural(removed)))
}

func (s *Server) dropAO3TagCache() (int, error) {
	s.ao3TagMu.Lock()
	defer s.ao3TagMu.Unlock()
	if s.jobs != nil {
		if st := s.jobs.Get(); st != nil && st.JobType == models.JobTypeAO3Tags && st.Running {
			return 0, errors.New("AO3 tag sync is running")
		}
	}
	state := s.loadAO3TagStateLocked()
	n := len(state.Pages)
	state.Pages = map[string]*ao3.TagPage{}
	state.BeforeReady = nil
	return n, s.saveAO3TagStateLocked(state)
}

func (s *Server) clearAO3TagHistoryData() (int, error) {
	s.ao3TagMu.Lock()
	defer s.ao3TagMu.Unlock()
	if s.jobs != nil {
		if st := s.jobs.Get(); st != nil && st.JobType == models.JobTypeAO3Tags && st.Running {
			return 0, errors.New("AO3 tag sync is running")
		}
	}
	state := s.loadAO3TagStateLocked()
	n := len(state.History)
	state.History = map[string]ao3WorkTagHistory{}
	return n, s.saveAO3TagStateLocked(state)
}

func ao3BookCategory(raw string) string {
	switch strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), " ", "")) {
	case "fandom":
		return "fandom"
	case "character":
		return "character"
	case "relationship":
		return "relationship"
	case "freeform", "additionaltags":
		return "general"
	case "archivewarning":
		return "warning"
	case "category":
		return "ao3_category"
	case "media":
		return "media"
	case "rating":
		return "rating"
	}
	return ""
}

func ao3TagKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func (s *Server) ao3EnsureCategory(cx *library.Gallery, name string) (int64, error) {
	if name == "" || name == "rating" {
		return 0, nil
	}
	if id, ok, err := tags.CategoryIDByName(cx.DB, name); err == nil && ok {
		return id, nil
	} else if err != nil {
		return 0, err
	}
	if c, err := cx.TagSvc.CreateCategory(name, "#888888"); err == nil {
		return c.ID, nil
	} else {
		if id, ok, lookupErr := tags.CategoryIDByName(cx.DB, name); lookupErr == nil && ok {
			return id, nil
		}
		return 0, err
	}
}

// ao3AliasOrMerge makes a site synonym/merger the alias target. A book-created
// tag already used by works cannot simply become an alias, so merge it instead
// of leaving those works attached to the old row.
func (s *Server) ao3AliasOrMerge(cx *library.Gallery, name string, catID, canonicalID int64) (*models.Tag, error) {
	name = tags.NormalizeName(name)
	if name == "" {
		return nil, tags.ErrInvalidTagName
	}
	alias, err := cx.TagSvc.CreateAliasFrom(name, catID, canonicalID, "ao3")
	if err == nil {
		return alias, nil
	}
	if !errors.Is(err, tags.ErrAliasNameInUse) {
		return nil, err
	}
	existing, findErr := cx.TagSvc.FindTag(name, catID)
	if findErr != nil || existing == nil {
		return nil, err
	}
	if existing.ID == canonicalID {
		return existing, nil
	}
	if mergeErr := cx.TagSvc.MergeTags(existing.ID, canonicalID); mergeErr != nil {
		return nil, mergeErr
	}
	alias, err = cx.TagSvc.GetTag(existing.ID)
	if err != nil {
		return nil, err
	}
	return alias, nil
}

func (s *Server) runAO3TagSync(ctx context.Context, cx *library.Gallery, workID int64, force bool) error {
	var ids []int64
	if workID != 0 {
		ids = []int64{workID}
	}
	return s.runAO3TagSyncIDs(ctx, cx, ids, force)
}

func (s *Server) runAO3TagSyncIDs(ctx context.Context, cx *library.Gallery, workIDs []int64, force bool) error {
	works, err := ao3DownloadedWorksDB(cx.DB)
	if err != nil {
		return err
	}
	if len(workIDs) > 0 {
		want := map[int64]bool{}
		for _, id := range workIDs {
			want[id] = true
		}
		target := works[:0]
		for _, work := range works {
			if want[work.ID] {
				target = append(target, work)
			}
		}
		works = target
		if len(works) == 0 {
			if len(workIDs) == 1 {
				return fmt.Errorf("AO3 work %d was not found in downloaded sidecars", workIDs[0])
			}
			return fmt.Errorf("the selected AO3 works were not found in downloaded sidecars")
		}
	}
	used := ao3UniqueWorkTags(works)
	if len(used) == 0 {
		st := s.loadAO3TagStateFor(cx)
		st.InProgress = false
		st.BeforeReady = nil
		_ = s.saveAO3TagStateFor(cx, st)
		s.jobs.Complete("No AO3 tags were found on downloaded works.")
		return nil
	}
	progressMessage := "Reading AO3 tag pages…"
	if force {
		progressMessage = "Force-refreshing AO3 tag pages…"
	}
	s.jobs.Update(0, len(used), progressMessage)

	state := s.loadAO3TagStateFor(cx)
	if state.Pages == nil {
		state.Pages = map[string]*ao3.TagPage{}
	}
	if len(state.BeforeReady) == 0 {
		beforeReadiness := newAO3TagReadiness(cx)
		state.BeforeReady = map[string]map[string]bool{}
		for _, work := range works {
			ready := make(map[string]bool, len(work.Tags))
			for _, name := range work.Tags {
				key := ao3TagKey(name)
				page := state.Pages[key]
				ready[key] = page != nil && beforeReadiness.pageReady(page, state.Pages)
			}
			state.BeforeReady[ao3WorkHistoryKey(work.ID)] = ready
		}
		if err := s.saveAO3TagStateFor(cx, state); err != nil {
			logx.Warnf("AO3 tag sync: save readiness snapshot: %v", err)
		}
	}
	if !force {
		s.jobs.Update(0, len(used), "Applying cached AO3 tag pages…")
		if err := s.applyCachedAO3TagPages(ctx, cx, used, &state); err != nil {
			return err
		}
		s.jobs.Update(0, len(used), progressMessage)
	}
	visited := map[string]bool{}
	applied := map[string]bool{}
	processing := map[string]bool{}
	scheduled := map[string]bool{}
	topLevel := map[string]bool{}
	for _, name := range used {
		if key := ao3TagKey(name); key != "" {
			topLevel[key] = true
		}
	}
	fetched := map[string]bool{}
	failed := map[string]bool{}
	processed, networkFetches, cacheHits, skipped := 0, 0, 0, 0
	fetchErrors := map[string]string{}
	stats := ao3ApplyStats{}
	var process func(name string, expand bool) error
	process = func(name string, expand bool) error {
		key := ao3TagKey(name)
		if key == "" || visited[key] || processing[key] {
			return nil
		}
		scheduled[key] = true
		processing[key] = true
		defer delete(processing, key)
		page := state.Pages[key]
		if page == nil || force {
			var fetchedPage *ao3.TagPage
			err := s.ao3Retry(ctx, func() error {
				var e error
				fetchedPage, e = s.ao3.FetchTag(ctx, name)
				return e
			})
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				skipped++
				failed[key] = true
				fetchErrors[key] = err.Error()
				logx.Warnf("AO3 tag sync: %q: %v", name, err)
				visited[key] = true
				return nil
			}
			page = fetchedPage
			if page == nil || page.Name == "" {
				skipped++
				failed[key] = true
				fetchErrors[key] = "AO3 returned an empty tag page"
				visited[key] = true
				return nil
			}
			state.Pages[key] = page
			state.Pages[ao3TagKey(page.Name)] = page
			if err := s.saveAO3TagStateFor(cx, state); err != nil {
				logx.Warnf("AO3 tag sync: save cached page %q: %v", name, err)
			}
			networkFetches++
			fetched[key] = true
		} else {
			cacheHits++
		}
		if page == nil || page.Name == "" {
			skipped++
			visited[key] = true
			return nil
		}
		pageStats, err := s.applyAO3TagPage(ctx, cx, page)
		if err != nil {
			return err
		}
		stats.Tags += pageStats.Tags
		stats.Aliases += pageStats.Aliases
		stats.Adopted += pageStats.Adopted
		stats.Errors += pageStats.Errors
		processed++
		visited[key] = true
		visited[ao3TagKey(page.Name)] = true
		applied[key] = true
		applied[ao3TagKey(page.Name)] = true
		if page.Merger != "" {
			if err := process(page.Merger, false); err != nil {
				return err
			}
		} else if (expand || topLevel[key]) && ao3BookCategory(page.Category) == "relationship" {
			for _, parent := range page.Parents {
				if err := process(parent, false); err != nil {
					return err
				}
			}
			implications, errs := s.addAO3RelationshipImplications(cx, page, &state, applied)
			stats.Implications += implications
			stats.Errors += errs
		}
		s.jobs.Update(processed, len(scheduled), fmt.Sprintf("Reading AO3 tag %s", page.Name))
		return nil
	}
	for _, name := range used {
		if err := process(name, true); err != nil {
			return err
		}
	}
	if processed == 0 {
		return errors.New("no AO3 tag pages could be read")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	summary := fmt.Sprintf("AO3 tags synced: %d pages (%d fetched, %d cached), %d tags, %d aliases, %d implications", processed, networkFetches, cacheHits, stats.Tags, stats.Aliases, stats.Implications)
	if stats.Adopted > 0 {
		summary += fmt.Sprintf(" (%d adopted from book)", stats.Adopted)
	}
	if skipped > 0 {
		summary += fmt.Sprintf(" (%d pages skipped)", skipped)
	}
	if stats.Errors > 0 {
		summary += fmt.Sprintf(" (%d tag steps skipped)", stats.Errors)
	}
	summary += "."
	afterReadiness := newAO3TagReadiness(cx)
	if state.History == nil {
		state.History = map[string]ao3WorkTagHistory{}
	}
	for _, work := range works {
		h := ao3WorkTagHistoryFor(work, state, fetched, failed)
		h.Error = ao3HistoryError(h, fetchErrors)
		before := state.BeforeReady[ao3WorkHistoryKey(work.ID)]
		for _, name := range work.Tags {
			key := ao3TagKey(name)
			if before[key] || failed[key] {
				continue
			}
			page := state.Pages[key]
			if page != nil && afterReadiness.pageReady(page, state.Pages) {
				h.AddedTags = append(h.AddedTags, name)
			}
		}
		state.History[ao3WorkHistoryKey(work.ID)] = h
	}
	state.BeforeReady = nil
	state.InProgress = false
	if err := s.saveAO3TagStateFor(cx, state); err != nil {
		logx.Warnf("AO3 tag sync: clear resume state: %v", err)
	}
	s.jobs.Update(processed, processed, "AO3 tag hierarchy applied.")
	s.jobs.Complete(summary)
	return nil
}
