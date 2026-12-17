package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/config"
	"bookbooru/internal/jobs"
)

func TestDownloadsStatusReportsAO3SpacingWait(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>ok</html>"))
	}))
	defer srv.Close()
	c := ao3.NewClient()
	c.BaseURL = srv.URL
	c.Delay = 2 * time.Second
	c.MaxPerHour = 0

	// The first request establishes the pacer's last-request time. The second
	// blocks in the spacing wait while the status endpoint inspects WaitInfo.
	_, _ = c.FetchSearch(context.Background(), srv.URL+"/works/search")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = c.FetchSearch(ctx, srv.URL+"/works/search")
	}()
	deadline := time.Now().Add(2 * time.Second)
	for c.WaitInfo().Until.IsZero() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if c.WaitInfo().Until.IsZero() {
		cancel()
		<-done
		t.Fatal("AO3 pacing wait was not reported")
	}

	s := &Server{
		cfg:           &config.Config{Paths: config.PathsConfig{DataPath: t.TempDir()}},
		jobs:          jobs.NewManager(),
		ao3:           c,
		ranobeCurrent: &downloadRequest{Source: "ao3", AO3ID: 123, Format: "html"},
	}
	rec := httptest.NewRecorder()
	s.downloadsStatus(rec, httptest.NewRequest(http.MethodGet, "/downloads/status", nil))
	cancel()
	<-done

	var status downloadJobStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.WaitUntil == 0 || status.WaitReason != "AO3 request spacing" {
		t.Fatalf("status = %+v", status)
	}
}
