package web

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/shared/logx"
)

// backgroundScan is one "Download all from URL" worker. A scan only queues
// work; the download job reports separately. Keeping its state lets the UI
// show what is running, what it has queued, and why a duplicate click was
// refused.
type backgroundScan struct {
	ID            int64
	BatchID       string
	Source        string
	URL           string
	Format        string
	IncludeSeries bool
	Started       time.Time
	Finished      time.Time
	Running       bool
	Phase         string
	Pages         int
	Queued        int
	Skipped       int
	Error         string
	cancel        context.CancelFunc
}

type backgroundScanView struct {
	ID            int64  `json:"id"`
	Source        string `json:"source"`
	URL           string `json:"url"`
	Format        string `json:"format,omitempty"`
	IncludeSeries bool   `json:"include_series,omitempty"`
	Running       bool   `json:"running"`
	Phase         string `json:"phase"`
	Pages         int    `json:"pages"`
	Queued        int    `json:"queued"`
	Skipped       int    `json:"skipped"`
	Error         string `json:"error,omitempty"`
	StartedAt     string `json:"started_at"`
	FinishedAt    string `json:"finished_at,omitempty"`
}

func scanSourceLabel(source string) string {
	switch source {
	case "ao3":
		return "AO3"
	case "ffn":
		return "FanFiction.net"
	case "wattpad":
		return "Wattpad"
	case "ficbook":
		return "Ficbook"
	default:
		return source
	}
}

func (v backgroundScanView) Label() string { return scanSourceLabel(v.Source) }

func (scan *backgroundScan) view() backgroundScanView {
	out := backgroundScanView{
		ID: scan.ID, Source: scan.Source, URL: scan.URL, Format: scan.Format,
		IncludeSeries: scan.IncludeSeries, Running: scan.Running, Phase: scan.Phase,
		Pages: scan.Pages, Queued: scan.Queued, Skipped: scan.Skipped, Error: scan.Error,
		StartedAt: scan.Started.UTC().Format(time.RFC3339Nano),
	}
	if !scan.Finished.IsZero() {
		out.FinishedAt = scan.Finished.UTC().Format(time.RFC3339Nano)
	}
	return out
}

func backgroundScanKey(source, target, format string) string {
	return source + "\x00" + target + "\x00" + format
}

const backgroundScanRetention = 15 * time.Minute

func (s *Server) pruneBackgroundScansLocked(now time.Time) {
	for key, scan := range s.crawls {
		if !scan.Running && !scan.Finished.IsZero() && now.Sub(scan.Finished) > backgroundScanRetention {
			delete(s.crawls, key)
		}
	}
}

// beginBackgroundScan reserves the source+URL+format lane. It returns the
// existing running scan when the lane is already busy.
func (s *Server) beginBackgroundScan(spec downloadAllSpec) (scan *backgroundScan, ctx context.Context, started bool) {
	key := backgroundScanKey(spec.source, spec.url, spec.format)
	now := time.Now()
	s.crawlsMu.Lock()
	defer s.crawlsMu.Unlock()
	if s.crawls == nil {
		s.crawls = map[string]*backgroundScan{}
	}
	s.pruneBackgroundScansLocked(now)
	if existing := s.crawls[key]; existing != nil && existing.Running {
		return existing, nil, false
	}
	s.crawlSeq++
	ctx, cancel := context.WithCancel(context.Background())
	scan = &backgroundScan{
		ID: s.crawlSeq, BatchID: newDownloadBatchID(), Source: spec.source, URL: spec.url, Format: spec.format,
		IncludeSeries: spec.includeSeries, Started: now, Running: true, Phase: "starting", cancel: cancel,
	}
	s.crawls[key] = scan
	return scan, ctx, true
}

func (s *Server) updateBackgroundScan(scan *backgroundScan, fn func(*backgroundScan)) {
	if scan == nil {
		return
	}
	s.crawlsMu.Lock()
	cancelling := scan.Phase == "cancelling"
	fn(scan)
	if cancelling && scan.Running {
		scan.Phase = "cancelling"
	}
	s.crawlsMu.Unlock()
}

func (s *Server) finishBackgroundScan(scan *backgroundScan, ctx context.Context, err error) {
	if scan == nil {
		return
	}
	s.crawlsMu.Lock()
	scan.Finished = time.Now()
	scan.Running = false
	cancel := scan.cancel
	scan.cancel = nil
	if ctx != nil && ctx.Err() != nil {
		scan.Phase = "cancelled"
		scan.Error = ""
	} else if err != nil {
		scan.Phase = "failed"
		scan.Error = err.Error()
	} else {
		scan.Phase = "done"
		scan.Error = ""
	}
	source, target := scan.Source, scan.URL
	phase, pages, queued, skipped := scan.Phase, scan.Pages, scan.Queued, scan.Skipped
	s.crawlsMu.Unlock()
	if cancel != nil {
		cancel()
	}
	switch {
	case phase == "cancelled":
		logx.Infof("background download scan %s cancelled after %d pages, %d queued, %d skipped", source, pages, queued, skipped)
	case err != nil:
		logx.Warnf("background download scan %s %s: %v", source, target, err)
	default:
		logx.Infof("background download scan %s: %d pages, %d queued, %d skipped", source, pages, queued, skipped)
	}
}

// runBackgroundScan runs one reserved scan and always publishes a final state.
func (s *Server) runBackgroundScan(ctx context.Context, spec downloadAllSpec, scan *backgroundScan) {
	defer func() {
		if recovered := recover(); recovered != nil {
			s.finishBackgroundScan(scan, ctx, fmt.Errorf("background scan panic: %v", recovered))
		}
	}()
	err := s.runDownloadAll(ctx, spec, scan)
	s.finishBackgroundScan(scan, ctx, err)
}

func (s *Server) cancelBackgroundScan(id int64) bool {
	var cancel context.CancelFunc
	s.crawlsMu.Lock()
	for _, scan := range s.crawls {
		if scan.ID == id && scan.Running {
			scan.Phase = "cancelling"
			cancel = scan.cancel
			break
		}
	}
	s.crawlsMu.Unlock()
	if cancel == nil {
		return false
	}
	cancel()
	return true
}

func (s *Server) backgroundScanViews() []backgroundScanView {
	now := time.Now()
	s.crawlsMu.Lock()
	s.pruneBackgroundScansLocked(now)
	out := make([]backgroundScanView, 0, len(s.crawls))
	for _, scan := range s.crawls {
		out = append(out, scan.view())
	}
	s.crawlsMu.Unlock()
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Running != out[j].Running {
			return out[i].Running
		}
		if out[i].StartedAt != out[j].StartedAt {
			return out[i].StartedAt > out[j].StartedAt
		}
		return out[i].ID > out[j].ID
	})
	return out
}

func (s *Server) activeBackgroundScans() []backgroundScanView {
	all := s.backgroundScanViews()
	out := all[:0]
	for _, scan := range all {
		if scan.Running {
			out = append(out, scan)
		}
	}
	return out
}

func (s *Server) backgroundScanSnapshot(scan *backgroundScan) backgroundScanView {
	if scan == nil {
		return backgroundScanView{}
	}
	s.crawlsMu.Lock()
	defer s.crawlsMu.Unlock()
	return scan.view()
}

func (s *Server) downloadsScansStatus(w http.ResponseWriter, r *http.Request) {
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true, "scans": s.backgroundScanViews()})
}

func (s *Server) downloadsScanCancel(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "bad form data"})
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("id")), 10, 64)
	if err != nil || id <= 0 {
		writeDownloadJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid scan id"})
		return
	}
	if !s.cancelBackgroundScan(id) {
		writeDownloadJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "that scan is not running"})
		return
	}
	writeDownloadJSON(w, http.StatusOK, map[string]any{"ok": true})
}
