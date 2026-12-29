package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bookbooru/internal/book"
)

func TestDownloadBatchMetaRoundTrip(t *testing.T) {
	extra := map[string]any{}
	req := downloadRequest{
		Source: "ao3", AO3URL: "https://archiveofourown.org/works",
		BatchID: "dl-test-1", BatchURL: "https://archiveofourown.org/works?work_search%5Bquery%5D=x",
	}
	setDownloadBatchMeta(extra, req)
	id, batchURL := downloadBatchFromExtra(extra, "ao3")
	if id != "dl-test-1" || batchURL != req.BatchURL {
		t.Fatalf("batch = %q %q, extra = %v", id, batchURL, extra)
	}
	if got, _ := downloadBatchFromExtra(map[string]any{}, "ffn"); got != "legacy-ffn" {
		t.Fatalf("legacy batch = %q", got)
	}
	// A request without an explicit batch URL falls back to the work URL.
	extra = map[string]any{}
	setDownloadBatchMeta(extra, downloadRequest{
		Source: "ao3", BatchID: "dl-test-2", AO3URL: "https://archiveofourown.org/works/42",
	})
	if got := extra["download_batch_url"]; got != "https://archiveofourown.org/works/42" {
		t.Fatalf("fallback batch url = %v", got)
	}
	for _, bad := range []string{"", "has space", "../escape", strings.Repeat("a", 97)} {
		if safeDownloadBatchID(bad) != "" {
			t.Fatalf("unsafe batch id accepted: %q", bad)
		}
	}
}

func TestAO3HistoryGroupsFollowDownloadBatch(t *testing.T) {
	s, cx := newStateTestServer(t)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	const batchURL = "https://archiveofourown.org/works?work_search%5Bquery%5D=test"
	for i, batch := range []string{"batch-a", "batch-a", "batch-b"} {
		id := int64(100 + i)
		workURL := fmt.Sprintf("https://archiveofourown.org/works/%d", id)
		meta := book.Metadata{
			WorkUID: fmt.Sprintf("work-%d", id), EditionUID: fmt.Sprintf("edition-%d", id),
			Title: fmt.Sprintf("Work %d", id), Author: "Author", Type: book.TypeFanfiction,
			Source: workURL,
			Extra: map[string]any{
				"ao3_id": id, "ao3_format": "html", "ao3_url": workURL, "downloaded_at": now,
			},
		}
		req := downloadRequest{
			Source: "ao3", BatchID: batch, BatchURL: batchURL,
			Gallery: "default", GalleryDir: cx.GalleryPath,
		}
		setDownloadBatchMeta(meta.Extra, req)
		path := filepath.Join(cx.GalleryPath, "AO3", fmt.Sprintf("work-%d.html", id))
		if err := commitDownloadedBookInGallery(cx, path, []byte(fmt.Sprintf("<html>Story %d</html>", id)), meta); err != nil {
			t.Fatal(err)
		}
	}
	countBatches := func() map[string]int {
		counts := map[string]int{}
		for _, row := range s.ao3HistoryRows(cx) {
			counts[row.BatchID]++
		}
		return counts
	}
	counts := countBatches()
	if counts["batch-a"] != 2 || counts["batch-b"] != 1 {
		t.Fatalf("history batches = %v", counts)
	}

	form := url.Values{"source": {"ao3"}, "batch": {"batch-a"}}
	req := httptest.NewRequest(http.MethodPost, "/downloads/history/delete-group", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.downloadsHistoryDeleteGroup(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete group status = %d body = %s", rec.Code, rec.Body.String())
	}
	counts = countBatches()
	if counts["batch-a"] != 0 || counts["batch-b"] != 1 {
		t.Fatalf("history batches after group delete = %v", counts)
	}
	if st := s.loadDownloadHistoryState(cx); !historyBatchHidden(st, "ao3", "batch-a") || historyBatchHidden(st, "ao3", "batch-b") {
		t.Fatalf("hidden batches = %v", st.BatchHidden)
	}
	// Deleting history must not delete the books themselves.
	files, err := filepath.Glob(filepath.Join(cx.GalleryPath, "AO3", "*.html"))
	if err != nil || len(files) != 3 {
		t.Fatalf("book files after history delete = %v, err = %v", files, err)
	}
}
