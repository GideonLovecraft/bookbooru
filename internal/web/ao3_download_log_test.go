package web

import (
	"testing"

	"bookbooru/internal/config"
)

func TestAO3DownloadLog(t *testing.T) {
	dir := t.TempDir()
	s := &Server{cfg: &config.Config{Paths: config.PathsConfig{DataPath: dir}}}
	s.appendAO3DownloadLog(downloadRequest{Source: "ao3", AO3ID: 1, Title: "First", Format: "epub", AO3URL: "https://archiveofourown.org/works/1", AO3Chapters: "1/2"}, "completed", "Saved", "")
	s.appendAO3DownloadLog(downloadRequest{Source: "ranobelib", Slug: "other", Title: "Not AO3"}, "completed", "Should not be logged", "")
	s.appendAO3DownloadLog(downloadRequest{Source: "ao3", AO3ID: 2, Title: "Second", AO3Chapters: "2/2"}, "failed", "AO3 returned 429", "rate limited")
	entries := s.loadAO3DownloadLog(10)
	if len(entries) != 2 {
		t.Fatalf("entries=%d", len(entries))
	}
	if entries[0].WorkID != 2 || entries[0].Status != "failed" || entries[0].Error != "rate limited" {
		t.Fatalf("newest entry=%+v", entries[0])
	}
	if entries[1].WorkID != 1 || entries[1].Chapters != "1/2" || entries[1].Summary != "Saved" {
		t.Fatalf("oldest entry=%+v", entries[1])
	}
	limited := s.loadAO3DownloadLog(1)
	if len(limited) != 1 || limited[0].WorkID != 2 {
		t.Fatalf("limited=%+v", limited)
	}
}
