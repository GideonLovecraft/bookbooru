package web

import (
	"os"
	"testing"

	"bookbooru/internal/config"
)

func TestDownloadFailuresPersistAndClear(t *testing.T) {
	dir := t.TempDir()
	s := &Server{cfg: &config.Config{Paths: config.PathsConfig{DataPath: dir}}}
	req := downloadRequest{
		Source: "ao3", AO3ID: 12345, Format: "html", Title: "Test Work",
		AO3URL: "https://archiveofourown.org/works/12345", AO3Chapters: "2/2",
	}
	s.recordDownloadFailure(req, "first error")
	s.recordDownloadFailure(req, "second error")
	failures := s.downloadFailureList()
	if len(failures) != 1 {
		t.Fatalf("failures = %+v", failures)
	}
	if failures[0].Attempts != 2 || failures[0].Error != "second error" {
		t.Fatalf("failure = %+v", failures[0])
	}
	if _, err := os.Stat(s.downloadFailuresPath()); err != nil {
		t.Fatalf("failure file: %v", err)
	}

	reloaded := &Server{cfg: &config.Config{Paths: config.PathsConfig{DataPath: dir}}}
	if got := reloaded.downloadFailureList(); len(got) != 1 || got[0].Key != failures[0].Key {
		t.Fatalf("reloaded failures = %+v", got)
	}
	reloaded.clearDownloadFailure(req)
	if got := reloaded.downloadFailureList(); len(got) != 0 {
		t.Fatalf("cleared failures = %+v", got)
	}
}
