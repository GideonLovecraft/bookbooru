package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"bookbooru/internal/ao3"
)

func ao3TestSearchFixture(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "ao3", "parse_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile("(?s)const searchFixture = `(.*?)`").FindSubmatch(raw)
	if len(m) != 2 {
		t.Fatal("searchFixture not found")
	}
	return string(m[1])
}

func startTestAO3PageJob(t *testing.T, s *Server, rawURL, mode string, page, total int) ao3PageLoadView {
	t.Helper()
	form := url.Values{"url": {rawURL}, "mode": {mode}}
	if page > 0 {
		form.Set("page", strconv.Itoa(page))
	}
	if total > 0 {
		form.Set("total_pages", strconv.Itoa(total))
	}
	req := httptest.NewRequest(http.MethodPost, "/downloads/ao3/pages/start", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.downloadsAO3PagesStart(rec, req)
	var out struct {
		OK    bool             `json:"ok"`
		Error string           `json:"error"`
		Job   *ao3PageLoadView `json:"job"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("start response: %v: %s", err, rec.Body.String())
	}
	if rec.Code != http.StatusAccepted || !out.OK || out.Job == nil {
		t.Fatalf("start status=%d body=%s", rec.Code, rec.Body.String())
	}
	return *out.Job
}

func waitTestAO3PageJob(t *testing.T, s *Server, id int64, timeout time.Duration) ao3PageLoadView {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		rec := httptest.NewRecorder()
		s.downloadsAO3PagesStatus(rec, httptest.NewRequest(http.MethodGet, "/downloads/ao3/pages/status", nil))
		var out struct {
			OK  bool             `json:"ok"`
			Job *ao3PageLoadView `json:"job"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if out.Job == nil {
			t.Fatalf("job %d disappeared", id)
		}
		if out.Job.ID != id {
			t.Fatalf("job id = %d, want %d", out.Job.ID, id)
		}
		if !out.Job.Running {
			return *out.Job
		}
		if time.Now().After(deadline) {
			t.Fatalf("job did not finish: %+v", *out.Job)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func TestAO3PageLoadRetriesBotPageUntilResult(t *testing.T) {
	fixture := ao3TestSearchFixture(t)
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		n := requests
		mu.Unlock()
		if n <= 2 {
			_, _ = io.WriteString(w, `<html><body>Shields are up!</body></html>`)
			return
		}
		_, _ = io.WriteString(w, fixture)
	}))
	defer srv.Close()

	client := ao3.NewClient()
	client.BaseURL = srv.URL
	client.SetTimers(0, 0, time.Second, 0)
	client.SetBotRetry(0, 1)
	client.SetRetryPolicy(1, 0, 0)
	s := &Server{ao3: client}
	job := startTestAO3PageJob(t, s, srv.URL+"/works/search?page=2", "page", 2, 5)
	if job.CurrentPage != 2 || job.TotalPages != 5 {
		t.Fatalf("start view = %+v", job)
	}
	done := waitTestAO3PageJob(t, s, job.ID, 8*time.Second)
	if done.Phase != "done" || done.Error != "" || done.PagesLoaded != 1 {
		t.Fatalf("job = %+v", done)
	}
	mu.Lock()
	gotRequests := requests
	mu.Unlock()
	if gotRequests <= 2 {
		t.Fatalf("requests = %d, want retries before success", gotRequests)
	}
	rec := httptest.NewRecorder()
	s.downloadsAO3PagesResult(rec, httptest.NewRequest(http.MethodGet, "/downloads/ao3/pages/result", nil))
	var result struct {
		OK    bool             `json:"ok"`
		Pages []ao3.SearchPage `json:"pages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !result.OK || len(result.Pages) != 1 || result.Pages[0].Page != 2 || result.Pages[0].Total != 1269 {
		t.Fatalf("result = %s", rec.Body.String())
	}
}

func TestAO3PageLoadCancelStopsWaitingRequest(t *testing.T) {
	started := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-r.Context().Done()
	}))
	defer srv.Close()
	client := ao3.NewClient()
	client.BaseURL = srv.URL
	client.SetTimers(0, 0, time.Second, 0)
	client.SetRetryPolicy(1, 0, 0)
	s := &Server{ao3: client}
	job := startTestAO3PageJob(t, s, srv.URL+"/works/search?page=2", "page", 2, 5)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not start")
	}
	rec := httptest.NewRecorder()
	s.downloadsAO3PagesCancel(rec, httptest.NewRequest(http.MethodPost, "/downloads/ao3/pages/cancel", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("cancel status = %d: %s", rec.Code, rec.Body.String())
	}
	done := waitTestAO3PageJob(t, s, job.ID, 5*time.Second)
	if done.Phase != "cancelled" || done.Error != "" {
		t.Fatalf("job after cancel = %+v", done)
	}
}

func TestAO3PageLoadRetriesClientTimeout(t *testing.T) {
	fixture := ao3TestSearchFixture(t)
	var mu sync.Mutex
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		n := requests
		mu.Unlock()
		if n == 1 {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(200 * time.Millisecond):
			}
		}
		_, _ = io.WriteString(w, fixture)
	}))
	defer srv.Close()
	client := ao3.NewClient()
	client.BaseURL = srv.URL
	client.HTTP = &http.Client{Timeout: 30 * time.Millisecond}
	client.SetTimers(0, 0, time.Second, 0)
	client.SetRetryPolicy(1, 0, 0)
	s := &Server{ao3: client}
	job := startTestAO3PageJob(t, s, srv.URL+"/works/search?page=2", "page", 2, 5)
	done := waitTestAO3PageJob(t, s, job.ID, 5*time.Second)
	if done.Phase != "done" || done.Error != "" || done.PagesLoaded != 1 {
		t.Fatalf("job after client timeout = %+v", done)
	}
	mu.Lock()
	gotRequests := requests
	mu.Unlock()
	if gotRequests < 2 {
		t.Fatalf("requests = %d, want a retry after the client timeout", gotRequests)
	}
}

func TestAO3PageErrorRetryable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"deleted", ao3.ErrDeleted, false},
		{"hidden", ao3.ErrHidden, false},
		{"login required", ao3.ErrLoginRequired, false},
		{"not found", errors.New("AO3 returned HTTP 404"), false},
		{"forbidden", errors.New("AO3 returned HTTP 403"), false},
		{"bad url", errors.New("only archiveofourown.org URLs are supported"), false},
		{"server error", errors.New("AO3 returned HTTP 503"), true},
		{"rate limit error", errors.New("AO3 returned HTTP 429"), true},
		{"bot page", errors.New("AO3 returned its bot-protection page after retrying; try again shortly or use a browser session"), true},
		{"network", errors.New("dial tcp: connection reset by peer"), true},
		{"wrapped deleted", fmt.Errorf("open work: %w", ao3.ErrDeleted), false},
	}
	for _, tc := range cases {
		if got := ao3PageErrorRetryable(tc.err); got != tc.want {
			t.Errorf("%s: retryable = %v, want %v", tc.name, got, tc.want)
		}
	}
	if ao3PageErrorRetryable(nil) {
		t.Error("nil error should not be retryable")
	}
}
