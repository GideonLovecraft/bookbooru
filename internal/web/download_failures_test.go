package web

import "testing"

func TestDownloadFailuresPersistAndClear(t *testing.T) {
	root := t.TempDir()
	s, cx := openStateTestServer(t, root)
	req := downloadRequest{
		Source: "ao3", AO3ID: 12345, Format: "html", Title: "Test Work",
		AO3URL: "https://archiveofourown.org/works/12345", AO3Chapters: "2/2",
		BatchID: "dl-test", BatchURL: "https://archiveofourown.org/works?work_search%5Bquery%5D=test",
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
	if failures[0].BatchID != req.BatchID || failures[0].BatchURL != req.BatchURL {
		t.Fatalf("failure batch = %q %q", failures[0].BatchID, failures[0].BatchURL)
	}
	if retried := s.downloadRequestFromFailure(failures[0], cx); retried.BatchID != req.BatchID || retried.BatchURL != req.BatchURL {
		t.Fatalf("retried batch = %q %q", retried.BatchID, retried.BatchURL)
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

func TestFanficFareFailureRetryPreservesRequest(t *testing.T) {
	root := t.TempDir()
	s, cx := openStateTestServer(t, root)
	first := downloadRequest{
		Source: "fanficfare", Slug: "https://example.test/works/1", Title: "example.test",
		Format: "epub", FanFicFareURL: "https://example.test/works/1",
		FanFicFareUpdate: true, FanFicFareDebug: true,
		FanFicFareBegin: "2", FanFicFareEnd: "4", FanFicFareCookies: "cookies.txt",
		FanFicFareProgress: true, ExistingFileID: 42,
		BatchID: "dl-test", BatchURL: "https://example.test/works/1",
	}
	second := first
	second.FanFicFareURL = "https://example.test/works/2"
	second.Slug = second.FanFicFareURL
	s.recordDownloadFailure(first, "first failed")
	s.recordDownloadFailure(second, "second failed")
	failures := s.downloadFailureList()
	if len(failures) != 2 {
		t.Fatalf("failures = %+v, want two distinct works", failures)
	}
	var found *downloadFailure
	for i := range failures {
		if failures[i].URL == first.FanFicFareURL {
			found = &failures[i]
		}
	}
	if found == nil {
		t.Fatalf("failure for first URL missing: %+v", failures)
	}
	got := s.downloadRequestFromFailure(*found, cx)
	if got.FanFicFareURL != first.FanFicFareURL || !got.FanFicFareUpdate || !got.FanFicFareDebug ||
		got.FanFicFareBegin != first.FanFicFareBegin || got.FanFicFareEnd != first.FanFicFareEnd ||
		got.FanFicFareCookies != first.FanFicFareCookies || !got.FanFicFareProgress ||
		got.ExistingFileID != first.ExistingFileID || got.BatchID != first.BatchID ||
		got.BatchURL != first.BatchURL {
		t.Fatalf("reconstructed request = %+v", got)
	}
}
