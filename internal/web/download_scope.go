package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"bookbooru/internal/book"
)

// downloadScope is the shared chapter start/end and split size for every
// downloader. Zero means unbounded (or no splitting for SplitEvery).
type downloadScope struct {
	Start      int
	End        int
	SplitEvery int
}

func (r downloadRequest) scope() downloadScope {
	return downloadScope{Start: r.ChapterStart, End: r.ChapterEnd, SplitEvery: r.SplitEvery}
}

func (sc downloadScope) active() bool {
	return sc.Start > 0 || sc.End > 0 || sc.SplitEvery > 0
}

func (sc downloadScope) splits() bool { return sc.SplitEvery > 0 }

// runs returns the inclusive chapter ranges in source reading order. If no
// range is set it covers every chapter; if no split size is set it is one run.
func (sc downloadScope) runs(total int) ([]chapterRun, error) {
	if total <= 0 {
		return nil, fmt.Errorf("no chapters were found")
	}
	start, end := sc.Start, sc.End
	if start <= 0 {
		start = 1
	}
	if end <= 0 || end > total {
		end = total
	}
	if start > total {
		return nil, fmt.Errorf("starting chapter %d is past the last chapter (%d)", start, total)
	}
	if end < start {
		return nil, fmt.Errorf("ending chapter must be at or after the starting chapter")
	}
	every := sc.SplitEvery
	if every <= 0 {
		every = end - start + 1
	}
	var runs []chapterRun
	for from := start; from <= end; from += every {
		to := from + every - 1
		if to > end {
			to = end
		}
		runs = append(runs, chapterRun{Start: from, End: to})
	}
	return runs, nil
}

type chapterRun struct{ Start, End int }

func (r chapterRun) rangeSuffix() string { return fmt.Sprintf("Ch %d-%d", r.Start, r.End) }

func (sc downloadScope) chapterSelected(index int) bool {
	if sc.Start > 0 && index < sc.Start {
		return false
	}
	if sc.End > 0 && index > sc.End {
		return false
	}
	return true
}

// partTitle names a scoped file and its metadata title while retaining the
// original title as Series for split files.
func (sc downloadScope) partTitle(title string, run chapterRun) string {
	if !sc.active() {
		return title
	}
	return fmt.Sprintf("%s - %s", title, run.rangeSuffix())
}

func (sc downloadScope) applySplitSeries(meta *book.Metadata, originalTitle string) {
	if sc.splits() {
		meta.Series = originalTitle
		meta.SeriesIndex = ""
	}
}

func parseDownloadScopeValues(startRaw, endRaw, everyRaw string) (downloadScope, error) {
	parse := func(raw, label string) (int, error) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return 0, nil
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return 0, fmt.Errorf("%s must be a whole number starting at 1", label)
		}
		return n, nil
	}
	start, err := parse(startRaw, "starting chapter")
	if err != nil {
		return downloadScope{}, err
	}
	end, err := parse(endRaw, "ending chapter")
	if err != nil {
		return downloadScope{}, err
	}
	every, err := parse(everyRaw, "chapters per file")
	if err != nil {
		return downloadScope{}, err
	}
	if start > 0 && end > 0 && start > end {
		return downloadScope{}, fmt.Errorf("ending chapter must be at or after the starting chapter")
	}
	return downloadScope{Start: start, End: end, SplitEvery: every}, nil
}

func parseDownloadScopeForm(r *http.Request) (downloadScope, error) {
	return parseDownloadScopeValues(r.FormValue("chapter_start"), r.FormValue("chapter_end"), r.FormValue("split_every"))
}

// chapterCountTotal returns the total from FanFicFare's "selected/total"
// chapter string, or the plain count when no range was applied.
func chapterCountTotal(raw string) int {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, ",", ""))
	if i := strings.IndexByte(raw, '/'); i >= 0 {
		raw = raw[i+1:]
	}
	n, _ := strconv.Atoi(strings.TrimSpace(raw))
	return n
}
