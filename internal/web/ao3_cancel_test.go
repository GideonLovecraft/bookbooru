package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"bookbooru/internal/ao3"
	"bookbooru/internal/config"
	"bookbooru/internal/jobs"
)

func TestAO3TagCancelClearsPausedState(t *testing.T) {
	dir := t.TempDir()
	s := &Server{
		cfg:  &config.Config{Paths: config.PathsConfig{DataPath: dir}},
		jobs: jobs.NewManager(),
	}
	if err := s.saveAO3TagState(ao3TagSyncState{
		InProgress: true,
		Pages:      map[string]*ao3.TagPage{"humor": {Name: "Humor"}},
	}); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/downloads/ao3/tags/cancel", nil)
	s.downloadsAO3TagsCancel(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %s", rec.Code, rec.Body.String())
	}
	state := s.loadAO3TagState()
	if state.InProgress {
		t.Fatal("paused sync state was not cleared")
	}
	if len(state.Pages) != 1 {
		t.Fatalf("cached pages were discarded: %+v", state.Pages)
	}
}
