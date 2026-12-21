package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"bookbooru/internal/config"
	"bookbooru/internal/ficbook"
	"bookbooru/internal/jobs"
	"bookbooru/internal/models"
)

type ficbookTestRoundTrip func(*http.Request) (*http.Response, error)

func (f ficbookTestRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func ficbookTestResponse(r *http.Request, status int, body string, header http.Header) *http.Response {
	if header == nil {
		header = make(http.Header)
	}
	return &http.Response{
		StatusCode: status, Header: header,
		Body: io.NopCloser(strings.NewReader(body)), Request: r,
	}
}

func TestFicbookCheckpointIdentity(t *testing.T) {
	if got, want := ficbookCheckpointDir(`C:\data`, "01991aa9-c7cd-7bc2-9c31-fdb09145fb52"), filepath.Join(`C:\data`, "ficbook", "downloads", "01991aa9-c7cd-7bc2-9c31-fdb09145fb52"); got != want {
		t.Fatalf("dir=%q want=%q", got, want)
	}
	if got := ficbookCheckpointDir(`C:\data`, `..\escape`); strings.Contains(got, "..") {
		t.Fatalf("unsafe checkpoint dir: %q", got)
	}
	if got := ficbookChapterCheckpointKey("https://ficbook.net/readfic/01991aa9-c7cd-7bc2-9c31-fdb09145fb52/42025891#part_content", 1); got != 42025891 {
		t.Fatalf("part key=%d", got)
	}
	if got := ficbookChapterCheckpointKey("https://ficbook.net/readfic/01991aa9-c7cd-7bc2-9c31-fdb09145fb52", 2); got >= 0 {
		t.Fatalf("single-page key should not collide with a numeric part id: %d", got)
	}
}

func TestFicbookQueueMatchesAndSkips(t *testing.T) {
	req := downloadRequest{Source: "ficbook", Slug: "01991aa9-c7cd-7bc2-9c31-fdb09145fb52", Format: "epub"}
	if !ficbookQueueMatches(req, req.Slug) || ficbookQueueMatches(req, "other") || ficbookQueueMatches(downloadRequest{Source: "ffn", Slug: req.Slug}, req.Slug) {
		t.Fatal("Ficbook queue matching is wrong")
	}
	existing := []ficbookExisting{{Chapters: "44"}}
	if ficbookShouldSkip(nil, "44") || !ficbookShouldSkip(existing, "44") || ficbookShouldSkip(existing, "45") || !ficbookShouldSkip(existing, "") {
		t.Fatal("Ficbook existing-work skip rules are wrong")
	}
}

func TestDownloadsStatusReportsFicbookWait(t *testing.T) {
	c := ficbook.NewClient()
	c.HTTP = &http.Client{Transport: ficbookTestRoundTrip(func(r *http.Request) (*http.Response, error) {
		return ficbookTestResponse(r, http.StatusTooManyRequests, "slow down", http.Header{"Retry-After": []string{"60"}}), nil
	})}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, _ = c.FetchChapter(ctx, "https://ficbook.net/readfic/01991aa9-c7cd-7bc2-9c31-fdb09145fb52/42025891")

	s := &Server{
		cfg:           &config.Config{Paths: config.PathsConfig{DataPath: t.TempDir()}},
		jobs:          jobs.NewManager(),
		ficbook:       c,
		ranobeCurrent: &downloadRequest{Source: "ficbook", Slug: "01991aa9-c7cd-7bc2-9c31-fdb09145fb52", Format: "epub"},
	}
	rec := httptest.NewRecorder()
	s.downloadsStatus(rec, httptest.NewRequest(http.MethodGet, "/downloads/status", nil))

	var status downloadJobStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if status.WaitUntil == 0 || status.WaitReason != "Ficbook rate limit" {
		t.Fatalf("status=%+v", status)
	}
}

func TestFicbookRetryResumesFromCheckpoint(t *testing.T) {
	oldPace := ficbookChapterPace
	ficbookChapterPace = time.Millisecond
	defer func() { ficbookChapterPace = oldPace }()

	const storyID = "01991aa9-c7cd-7bc2-9c31-fdb09145fb52"
	parts := []int{42025891, 42025892, 42025893}
	var chapterRequests []int
	var mu sync.Mutex
	failSecondChapter := true

	var story strings.Builder
	story.WriteString(`<html><body><h1>Cache Test</h1><a itemprop="author" href="/authors/test">Author</a><ul class="list-of-fanfic-parts">`)
	for i, part := range parts {
		fmt.Fprintf(&story, `<li class="part"><a href="/readfic/%s/%d#part_content"><h3>Chapter %d</h3></a></li>`, storyID, part, i+1)
	}
	story.WriteString(`</ul></body></html>`)

	transport := ficbookTestRoundTrip(func(r *http.Request) (*http.Response, error) {
		path := r.URL.Path
		if path == "/readfic/"+storyID {
			return ficbookTestResponse(r, http.StatusOK, story.String(), nil), nil
		}
		if strings.HasSuffix(path, "/download") {
			return ficbookTestResponse(r, http.StatusOK, `<html><body></body></html>`, nil), nil
		}
		if strings.HasPrefix(path, "/readfic/"+storyID+"/") {
			part, err := strconv.Atoi(strings.TrimPrefix(path, "/readfic/"+storyID+"/"))
			if err != nil {
				return ficbookTestResponse(r, http.StatusNotFound, "", nil), nil
			}
			mu.Lock()
			chapterRequests = append(chapterRequests, part)
			fail := failSecondChapter && part == parts[1]
			mu.Unlock()
			if fail {
				return ficbookTestResponse(r, http.StatusTooManyRequests, "slow down", http.Header{"Retry-After": []string{"0"}}), nil
			}
			return ficbookTestResponse(r, http.StatusOK, fmt.Sprintf(`<div id="content"><p>Chapter %d</p></div>`, part), nil), nil
		}
		return ficbookTestResponse(r, http.StatusNotFound, "", nil), nil
	})

	dataDir := t.TempDir()
	galleryDir := filepath.Join(t.TempDir(), "gallery")
	if err := os.MkdirAll(galleryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	req := downloadRequest{
		Source: "ficbook", Slug: storyID, Title: "Cache Test", Format: "epub",
		Gallery: "test", GalleryDir: galleryDir,
	}
	newServer := func() *Server {
		client := ficbook.NewClient()
		client.HTTP = &http.Client{Transport: transport}
		return &Server{cfg: &config.Config{Paths: config.PathsConfig{DataPath: dataDir}}, jobs: jobs.NewManager(), ficbook: client}
	}

	s1 := newServer()
	if err := s1.jobs.Start(models.JobTypeDownload, "test"); err != nil {
		t.Fatal(err)
	}
	err := s1.runFicbookDownload(s1.jobs.Context(), req)
	if err == nil || !strings.Contains(err.Error(), "HTTP 429") {
		t.Fatalf("first run err=%v", err)
	}
	checkpointDir := ficbookCheckpointDir(dataDir, storyID)
	cached, err := readChapterCheckpoint(checkpointDir, parts[0])
	if err != nil || cached != fmt.Sprintf("<p>Chapter %d</p>", parts[0]) {
		t.Fatalf("chapter 1 checkpoint=%q err=%v", cached, err)
	}
	if _, err := readChapterCheckpoint(checkpointDir, parts[1]); !isChapterCheckpointMissing(err) {
		t.Fatalf("chapter 2 should not be cached, err=%v", err)
	}

	mu.Lock()
	failSecondChapter = false
	chapterRequests = nil
	mu.Unlock()

	s2 := newServer()
	if err := s2.jobs.Start(models.JobTypeDownload, "test"); err != nil {
		t.Fatal(err)
	}
	if err := s2.runFicbookDownload(context.Background(), req); err != nil {
		t.Fatalf("retry: %v", err)
	}
	mu.Lock()
	gotRequests := append([]int(nil), chapterRequests...)
	mu.Unlock()
	if len(gotRequests) != 2 || gotRequests[0] != parts[1] || gotRequests[1] != parts[2] {
		t.Fatalf("retry chapter requests=%v, want only %v", gotRequests, parts[1:])
	}
	if _, err := os.Stat(checkpointDir); !os.IsNotExist(err) {
		t.Fatalf("checkpoint dir still exists after success: %v", err)
	}
	files, err := filepath.Glob(filepath.Join(downloadDestinationDir(req), "*.epub"))
	if err != nil || len(files) != 1 {
		t.Fatalf("epub files=%v err=%v", files, err)
	}
}
