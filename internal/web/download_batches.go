package web

import (
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

// A download batch is one user request: a search download, a selection, or a
// single work. The ID and request URL travel on each download so history can
// group works back into that request. Older downloads without the fields
// group under a legacy bucket.
var downloadBatchSeq atomic.Int64

func newDownloadBatchID() string {
	return fmt.Sprintf("dl-%d-%d", time.Now().UTC().UnixNano(), downloadBatchSeq.Add(1))
}

// batchFromForm returns a shared batch ID for all works queued by one request.
// A page-wide action can pass the same batch_id with every page it queues.
func batchFromForm(r *http.Request) (id, url string) {
	id = safeDownloadBatchID(r.FormValue("batch_id"))
	if id == "" {
		id = newDownloadBatchID()
	}
	url = strings.TrimSpace(r.FormValue("batch_url"))
	if len(url) > 2048 {
		url = url[:2048]
	}
	return id, url
}

func safeDownloadBatchID(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 96 {
		return ""
	}
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			continue
		}
		return ""
	}
	return raw
}

func downloadBatchURLForRequest(req downloadRequest) string {
	switch req.Source {
	case "ao3":
		return strings.TrimSpace(req.AO3URL)
	case "ffn":
		return strings.TrimSpace(req.FFNURL)
	case "fanficfare":
		return strings.TrimSpace(req.FanFicFareURL)
	case "wattpad":
		if req.Slug != "" {
			return "https://www.wattpad.com/story/" + req.Slug
		}
	case "ficbook":
		if req.Slug != "" {
			return "https://ficbook.net/readfic/" + req.Slug
		}
	case "ranobelib":
		if req.Slug != "" {
			return "https://ranobelib.me/ru/book/" + req.Slug
		}
	}
	return ""
}

func setDownloadBatchMeta(extra map[string]any, req downloadRequest) {
	if extra == nil {
		return
	}
	id := safeDownloadBatchID(req.BatchID)
	if id == "" {
		return
	}
	extra["download_batch_id"] = id
	url := strings.TrimSpace(req.BatchURL)
	if url == "" {
		url = downloadBatchURLForRequest(req)
	}
	if url != "" {
		extra["download_batch_url"] = url
	}
}

// downloadBatchFromExtra falls back to a per-source legacy bucket so older
// downloads still sit in a collapsible group instead of scattering flat.
func downloadBatchFromExtra(extra map[string]any, source string) (id, url string) {
	id = safeDownloadBatchID(extraStringValue(extra, "download_batch_id"))
	if id == "" {
		id = "legacy-" + source
	}
	return id, extraStringValue(extra, "download_batch_url")
}
