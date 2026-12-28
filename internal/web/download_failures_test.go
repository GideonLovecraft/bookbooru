package web

import "testing"

func TestDownloadFailuresPersistAndClear(t *testing.T) {
	root := t.TempDir()
	s, cx := openStateTestServer(t, root)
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
	var stored int
	if err := cx.DB.Read.QueryRow(`SELECT COUNT(*) FROM download_failures`).Scan(&stored); err != nil || stored != 1 {
		t.Fatalf("stored failures = %d, err = %v", stored, err)
	}

	reloaded, _ := openStateTestServer(t, root)
	if got := reloaded.downloadFailureList(); len(got) != 1 || got[0].Key != failures[0].Key {
		t.Fatalf("reloaded failures = %+v", got)
	}
	reloaded.clearDownloadFailure(req)
	if got := reloaded.downloadFailureList(); len(got) != 0 {
		t.Fatalf("cleared failures = %+v", got)
	}
}
