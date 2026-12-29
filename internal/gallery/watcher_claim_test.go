package gallery

import (
	"path/filepath"
	"testing"
	"time"
)

func TestClaimSelfChangesCancelsAndIgnoresWatcherEvents(t *testing.T) {
	w := &Watcher{
		selfMoved: map[string]time.Time{},
		timers:    map[string]*debounceTimer{},
	}
	path := filepath.Join(t.TempDir(), "converted.epub")
	ran := make(chan string, 1)
	run := func(p string) { ran <- p }

	w.schedule(path, time.Hour, run, true)
	if w.timers[path] == nil {
		t.Fatal("expected a pending watcher event before the claim")
	}
	w.ClaimSelfChanges(path)
	if _, ok := w.timers[path]; ok {
		t.Fatal("claiming the path did not cancel its pending watcher event")
	}
	w.schedule(path, time.Millisecond, run, true)
	if _, ok := w.timers[path]; ok {
		t.Fatal("a self-claimed path was scheduled again")
	}
	select {
	case p := <-ran:
		t.Fatalf("self-claimed path was ingested: %s", p)
	case <-time.After(20 * time.Millisecond):
	}
}
