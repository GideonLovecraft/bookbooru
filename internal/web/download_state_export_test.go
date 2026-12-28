package web

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"bookbooru/internal/db"
	"bookbooru/internal/galleryio"
)

// The Settings "export DB" download is a gallery database snapshot. Download
// and tag-sync state must be inside that snapshot, not beside it on disk.
func TestDownloaderStateSurvivesGalleryDBExport(t *testing.T) {
	s, cx := newStateTestServer(t)
	s.appendAO3DownloadLog(downloadRequest{
		Source: "ao3", AO3ID: 77, Title: "Exported work", Gallery: "default",
	}, "completed", "Saved", "")
	s.recordDownloadFailure(downloadRequest{
		Source: "ao3", AO3ID: 88, Title: "Failed work", Gallery: "default",
	}, "AO3 returned 429")
	if err := s.saveDownloadHistoryState(cx, downloadHistoryState{
		AO3Hidden: map[string]time.Time{"77": time.Now().UTC()},
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.saveAO3TagStateFor(cx, ao3TagSyncState{
		Gallery: "default",
		History: map[string]ao3WorkTagHistory{"77": {WorkID: 77, Total: 2, Downloaded: 2, Status: "complete"}},
	}); err != nil {
		t.Fatal(err)
	}
	var export bytes.Buffer
	if err := galleryio.ExportGalleryDB(cx.Handle, &export); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "exported.db")
	if err := os.WriteFile(path, export.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	exported, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer exported.Close()
	for table, want := range map[string]int{
		"ao3_download_log":       1,
		"download_failures":      1,
		"download_history_state": 1,
		"ao3_tag_sync_state":     1,
	} {
		var count int
		if err := exported.Read.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&count); err != nil {
			t.Fatalf("%s: %v", table, err)
		}
		if count != want {
			t.Fatalf("%s rows = %d, want %d", table, count, want)
		}
	}
}
