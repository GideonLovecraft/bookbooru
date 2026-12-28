package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"bookbooru/internal/ao3"
)

func TestLegacyWebStateMovesIntoGalleryDatabase(t *testing.T) {
	root := t.TempDir()
	s, cx := openStateTestServer(t, root)
	dataDir := s.dataPath()
	if err := os.MkdirAll(filepath.Join(dataDir, "ao3"), 0o700); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	write := func(name string, value any) {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dataDir, name), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("ao3/tag-sync.json", ao3TagSyncState{
		InProgress: true,
		Gallery:    "default",
		WorkID:     7,
		Pages:      map[string]*ao3.TagPage{"humor": {Name: "Humor"}},
		History:    map[string]ao3WorkTagHistory{"7": {WorkID: 7, Total: 1, Downloaded: 1, Status: "complete"}},
	})
	write("download-history.json", downloadHistoryState{
		AO3Hidden:    map[string]time.Time{"7": now},
		RanobeHidden: map[string]time.Time{"work": now},
	})
	write("download-failures.json", []downloadFailure{downloadFailureFor(downloadRequest{
		Source: "ao3", AO3ID: 12345, Title: "Failed work",
	}, "AO3 returned 429")})
	log, err := os.OpenFile(filepath.Join(dataDir, "ao3", "download-log.jsonl"), os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := log.WriteString(`{"time":"` + now.Format(time.RFC3339Nano) + `","work_id":7,"title":"Done","status":"completed"}` + "\n"); err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}

	s.migrateLegacyWebState()

	for _, name := range []string{"ao3/tag-sync.json", "download-history.json", "download-failures.json", "ao3/download-log.jsonl"} {
		if _, err := os.Stat(filepath.Join(dataDir, name)); !os.IsNotExist(err) {
			t.Fatalf("legacy file %s still exists (err=%v)", name, err)
		}
	}
	state := s.loadAO3TagStateFor(cx)
	if !state.InProgress || state.History["7"].Downloaded != 1 || state.Pages["humor"] == nil {
		t.Fatalf("tag state = %+v", state)
	}
	history := s.loadDownloadHistoryState(cx)
	if history.AO3Hidden["7"].IsZero() || history.RanobeHidden["work"].IsZero() {
		t.Fatalf("history state = %+v", history)
	}
	entries := s.loadAO3DownloadLog(10)
	if len(entries) != 1 || entries[0].WorkID != 7 || entries[0].Status != "completed" {
		t.Fatalf("download log = %+v", entries)
	}
	failures := s.downloadFailureList()
	if len(failures) != 1 || failures[0].AO3ID != 12345 || failures[0].Error != "AO3 returned 429" {
		t.Fatalf("failures = %+v", failures)
	}
}
