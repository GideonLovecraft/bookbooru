package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"bookbooru/internal/ao3"
)

func scanStatusForTest(t *testing.T, s *Server) []backgroundScanView {
	t.Helper()
	rec := httptest.NewRecorder()
	s.downloadsScansStatus(rec, httptest.NewRequest(http.MethodGet, "/downloads/scans", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status endpoint = %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		OK    bool                 `json:"ok"`
		Scans []backgroundScanView `json:"scans"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK {
		t.Fatalf("status response = %+v", out)
	}
	return out.Scans
}

func TestBackgroundScanStatusDuplicateCancelAndHistory(t *testing.T) {
	s := &Server{}
	spec := downloadAllSpec{source: "ao3", url: "https://archiveofourown.org/works/42", format: "epub"}
	scan, ctx, started := s.beginBackgroundScan(spec)
	if !started || scan == nil || ctx == nil {
		t.Fatalf("first scan did not start: scan=%v ctx=%v started=%v", scan, ctx, started)
	}
	s.updateBackgroundScan(scan, func(st *backgroundScan) {
		st.Phase, st.Pages, st.Queued, st.Skipped = "scanning", 2, 11, 1
	})

	dup, dupCtx, dupStarted := s.beginBackgroundScan(spec)
	if dupStarted || dup != scan || dupCtx != nil {
		t.Fatalf("duplicate did not return the running scan: scan=%v ctx=%v started=%v", dup, dupCtx, dupStarted)
	}
	views := scanStatusForTest(t, s)
	if len(views) != 1 {
		t.Fatalf("status views = %+v, want one scan", views)
	}
	view := views[0]
	if !view.Running || view.Source != "ao3" || view.Phase != "scanning" || view.Pages != 2 || view.Queued != 11 || view.Skipped != 1 {
		t.Fatalf("running view = %+v", view)
	}
	if view.Label() != "AO3" || view.StartedAt == "" {
		t.Fatalf("view metadata = %+v", view)
	}
	if active := s.activeBackgroundScans(); len(active) != 1 {
		t.Fatalf("active scans = %+v, want one", active)
	}

	form := url.Values{"id": {strconv.FormatInt(scan.ID, 10)}}
	req := httptest.NewRequest(http.MethodPost, "/downloads/scans/cancel", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.downloadsScanCancel(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel = %d: %s", rec.Code, rec.Body.String())
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("cancel did not cancel the scan context")
	}
	// Progress updates must not overwrite the visible cancelling state.
	s.updateBackgroundScan(scan, func(st *backgroundScan) { st.Phase = "scanning"; st.Pages = 3 })
	if got := s.backgroundScanViews()[0]; got.Phase != "cancelling" || !got.Running {
		t.Fatalf("view during cancel = %+v", got)
	}

	s.finishBackgroundScan(scan, ctx, ctx.Err())
	views = scanStatusForTest(t, s)
	if len(views) != 1 || views[0].Running || views[0].Phase != "cancelled" || views[0].FinishedAt == "" {
		t.Fatalf("finished views = %+v", views)
	}
	if active := s.activeBackgroundScans(); len(active) != 0 {
		t.Fatalf("active scans after finish = %+v", active)
	}
	if views[0].Pages != 3 {
		t.Fatalf("cancelled scan pages = %d, want 3", views[0].Pages)
	}

	second, ctx2, started2 := s.beginBackgroundScan(spec)
	if !started2 || second == nil || second.ID == scan.ID {
		t.Fatalf("second scan = %+v started=%v id=%d first=%d", second, started2, second.ID, scan.ID)
	}
	s.finishBackgroundScan(second, ctx2, errors.New("boom"))
	views = s.backgroundScanViews()
	if len(views) != 1 || views[0].Phase != "failed" || views[0].Error != "boom" || views[0].Running {
		t.Fatalf("failed scan views = %+v", views)
	}
}

func TestBackgroundScanHistoryPrunesFinishedEntries(t *testing.T) {
	s := &Server{}
	scan, ctx, _ := s.beginBackgroundScan(downloadAllSpec{source: "ffn", url: "https://www.fanfiction.net/book/1", format: "epub"})
	s.finishBackgroundScan(scan, ctx, nil)
	if got := scanStatusForTest(t, s); len(got) != 1 || got[0].Phase != "done" {
		t.Fatalf("finished scan = %+v", got)
	}
	s.crawlsMu.Lock()
	scan.Finished = time.Now().Add(-2 * backgroundScanRetention)
	s.crawlsMu.Unlock()
	if got := scanStatusForTest(t, s); len(got) != 0 {
		t.Fatalf("old finished scan was not pruned: %+v", got)
	}
}

func TestBackgroundScanCancelRejectsUnknownAndFinished(t *testing.T) {
	s := &Server{}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/downloads/scans/cancel", strings.NewReader("id=99"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	s.downloadsScanCancel(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("unknown cancel = %d: %s", rec.Code, rec.Body.String())
	}
	scan, ctx, _ := s.beginBackgroundScan(downloadAllSpec{source: "wattpad", url: "https://www.wattpad.com/story/1", format: "epub"})
	s.finishBackgroundScan(scan, ctx, nil)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/downloads/scans/cancel", strings.NewReader("id="+strconv.FormatInt(scan.ID, 10)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	s.downloadsScanCancel(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("finished cancel = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestBackgroundScanContextIsReleasedWhenFinished(t *testing.T) {
	s := &Server{}
	scan, ctx, _ := s.beginBackgroundScan(downloadAllSpec{source: "ficbook", url: "https://ficbook.net/readfic/1", format: ""})
	s.finishBackgroundScan(scan, ctx, nil)
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("finishing a scan did not release its context")
	}
}

func TestBackgroundScanCompletesOnEmptyAO3Listing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `<html><body><div id="main" class="works-index region"><h2 class="heading">Search Results</h2><h3 class="heading">0 Found</h3></div></body></html>`)
	}))
	defer srv.Close()
	client := ao3.NewClient()
	client.BaseURL = srv.URL
	client.SetTimers(0, 0, time.Second, 0)
	client.SetRetryPolicy(1, 0, 0)
	s := &Server{ao3: client}
	spec := downloadAllSpec{source: "ao3", url: srv.URL + "/works/search?q=none", format: "html", form: url.Values{"format": {"html"}}}
	if err := s.runDownloadAll(context.Background(), spec, nil); err != nil {
		t.Fatalf("runDownloadAll on an empty listing: %v", err)
	}
}
