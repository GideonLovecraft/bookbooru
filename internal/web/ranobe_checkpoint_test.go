package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"bookbooru/internal/config"
	"bookbooru/internal/jobs"
	"bookbooru/internal/models"
	"bookbooru/internal/ranobelib"
)

func TestRanobeChapterCacheResumes(t *testing.T) {
	const novelID = int64(987)
	const slug = "987--cache-test"
	chapterRequests := []string{}
	var mu sync.Mutex
	failSecondChapter := true

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/manga/" + slug:
			fmt.Fprint(w, `{"data":{"id":987,"name":"Cache Test","rus_name":"Тест кэша","slug":"987--cache-test","slug_url":"987--cache-test","summary":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Summary"}]}]},"authors":[{"id":1,"name":"Author","rus_name":"Автор"}],"status":{"id":1,"label":"Продолжается"},"releaseDateString":"2024","genres":[{"id":1,"name":"Фэнтези"}]}}`)
		case "/api/manga/" + slug + "/chapters":
			fmt.Fprint(w, `{"data":[
				{"id":101,"index":1,"volume":"1","number":"1","name":"First","branches":[{"branch_id":55,"teams":[{"id":1,"name":"Team"}]}]},
				{"id":102,"index":2,"volume":"1","number":"2","name":"Second","branches":[{"branch_id":55,"teams":[{"id":1,"name":"Team"}]}]}
			]}`)
		case "/api/manga/" + slug + "/chapter":
			number := r.URL.Query().Get("number")
			mu.Lock()
			chapterRequests = append(chapterRequests, number)
			fail := failSecondChapter && number == "2"
			mu.Unlock()
			if fail {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"message":"test failure"}`)
				return
			}
			chapterID := 101
			if number == "2" {
				chapterID = 102
			}
			fmt.Fprintf(w, `{"data":{"id":%d,"volume":"1","number":%q,"name":"Chapter","branch_id":55,"content":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Chapter %s body"}]}]},"attachments":[]}}`, chapterID, number, number)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	dataDir := t.TempDir()
	galleryDir := filepath.Join(t.TempDir(), "gallery")
	if err := os.MkdirAll(galleryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	req := downloadRequest{
		Source: "ranobelib", Slug: slug, Lang: "ru",
		Chapters: []ranobelib.ChapterKey{{Volume: "1", Number: "1"}, {Volume: "1", Number: "2"}},
		Gallery:  "test", GalleryDir: galleryDir,
	}
	newServer := func() *Server {
		client := ranobelib.NewClient()
		client.BaseURL = server.URL + "/api"
		client.SiteURL = server.URL
		client.Limits = nil
		return &Server{
			cfg:                  &config.Config{Paths: config.PathsConfig{DataPath: dataDir}},
			jobs:                 jobs.NewManager(),
			ranobeClientOverride: client,
		}
	}

	s1 := newServer()
	if err := s1.jobs.Start(models.JobTypeDownload, "test"); err != nil {
		t.Fatal(err)
	}
	err := s1.runRanobeDownload(context.Background(), req)
	if err == nil || !strings.Contains(err.Error(), "HTTP 400") {
		t.Fatalf("first run err=%v", err)
	}
	volumeDir := ranobeCheckpointVolumeDir(dataDir, novelID, "1")
	branchDir := ranobeCheckpointBranchDir(volumeDir, 55)
	if html, err := readChapterCheckpoint(branchDir, 101); err != nil || !strings.Contains(html, "Chapter 1 body") {
		t.Fatalf("chapter 1 checkpoint=%q err=%v", html, err)
	}
	if _, err := readChapterCheckpoint(branchDir, 102); !isChapterCheckpointMissing(err) {
		t.Fatalf("chapter 2 should not be cached: %v", err)
	}

	mu.Lock()
	failSecondChapter = false
	chapterRequests = nil
	mu.Unlock()
	s2 := newServer()
	if err := s2.jobs.Start(models.JobTypeDownload, "test"); err != nil {
		t.Fatal(err)
	}
	if err := s2.runRanobeDownload(context.Background(), req); err != nil {
		t.Fatalf("retry: %v", err)
	}
	mu.Lock()
	gotRequests := append([]string(nil), chapterRequests...)
	mu.Unlock()
	if len(gotRequests) != 1 || gotRequests[0] != "2" {
		t.Fatalf("retry chapter requests=%v, want only chapter 2", gotRequests)
	}
	if _, err := os.Stat(volumeDir); !os.IsNotExist(err) {
		t.Fatalf("checkpoint dir still exists after success: %v", err)
	}
	epubs, err := filepath.Glob(filepath.Join(downloadDestinationDir(req), "*.epub"))
	if err != nil || len(epubs) != 1 {
		t.Fatalf("epub files=%v err=%v", epubs, err)
	}
}
