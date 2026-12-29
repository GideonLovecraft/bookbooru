package web

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/db"
	"bookbooru/internal/models"
)

func extraDownloadedAt(extra map[string]any, fallback string) time.Time {
	if raw := extraStringValue(extra, "downloaded_at"); raw != "" {
		if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			return t
		}
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, strings.TrimSpace(fallback)); err == nil {
			return t
		}
	}
	return time.Time{}
}

// ao3DownloadedWorksDB is the SQLite-backed source for AO3 history, tag sync
// and redownload. One row is returned per work, merging its format files.
func ao3DownloadedWorksDB(database *db.DB) ([]ao3DownloadedWork, error) {
	rows, err := database.Read.Query(`SELECT f.id, COALESCE(bm.title, ''), COALESCE(bm.author, ''),
		COALESCE(bm.chapters, ''), f.canonical_path, COALESCE(bm.source, ''),
		COALESCE(bm.extra, ''), COALESCE(w.uid, ''), COALESCE(f.ingested_at, '')
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		LEFT JOIN work_files wf ON wf.file_id = f.id
		LEFT JOIN works w ON w.id = wf.work_id
		WHERE bm.extra LIKE '%ao3_id%'
		ORDER BY f.id`)
	if err != nil {
		return nil, err
	}
	type ao3File struct {
		id                     int64
		title, author          string
		chapters, path, source string
		extraRaw, workUID      string
		ingestedAt             string
		extra                  map[string]any
	}
	var files []ao3File
	for rows.Next() {
		var f ao3File
		if rows.Scan(&f.id, &f.title, &f.author, &f.chapters, &f.path, &f.source,
			&f.extraRaw, &f.workUID, &f.ingestedAt) != nil {
			continue
		}
		if json.Unmarshal([]byte(f.extraRaw), &f.extra) == nil {
			files = append(files, f)
		}
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	tagsByFile := map[int64][]string{}
	tagRows, err := database.Read.Query(`SELECT s.file_id, t.name
		FROM work_tag_sources s
		JOIN tags t ON t.id = s.tag_id
		JOIN tag_categories c ON c.id = t.category_id
		WHERE s.source = ? AND lower(c.name) IN ('fandom', 'warning', 'ao3_category', 'relationship', 'character', 'general')
		ORDER BY s.created_at, t.id`, models.TagSourceAO3)
	if err != nil {
		return nil, err
	}
	for tagRows.Next() {
		var fileID int64
		var name string
		if tagRows.Scan(&fileID, &name) == nil {
			tagsByFile[fileID] = append(tagsByFile[fileID], name)
		}
	}
	_ = tagRows.Close()
	if err := tagRows.Err(); err != nil {
		return nil, err
	}
	byID := map[int64]*ao3DownloadedWork{}
	seen := map[int64]map[string]bool{}
	for _, f := range files {
		id := extraInt64Value(f.extra, "ao3_id")
		if id == 0 {
			id = ao3.WorkIDFromURL(f.source)
		}
		source := strings.ToLower(strings.TrimSpace(f.source))
		if id == 0 {
			continue
		}
		if _, ok := f.extra["ao3_id"]; !ok && !strings.Contains(source, "archiveofourown.org") {
			continue
		}
		format := extraStringValue(f.extra, "ao3_format")
		if format == "" {
			format = strings.TrimPrefix(strings.ToLower(filepath.Ext(f.path)), ".")
		}
		url := extraStringValue(f.extra, "ao3_url")
		if url == "" {
			url = f.source
		}
		if url == "" {
			url = strings.TrimRight(ao3.BaseURL, "/") + "/works/" + strconv.FormatInt(id, 10)
		}
		tags := tagsByFile[f.id]
		if original := extraStringList(f.extra, "ao3_tags"); len(original) > 0 {
			tags = original
		}
		work := ao3DownloadedWork{
			ID: id, Title: f.title, Author: f.author, Format: format, URL: url,
			DownloadedAt: extraDownloadedAt(f.extra, f.ingestedAt), Chapters: f.chapters,
			Tags: tags, WorkUID: f.workUID,
		}
		work.BatchID, work.BatchURL = downloadBatchFromExtra(f.extra, "ao3")
		if existing := byID[id]; existing != nil {
			if existing.Title == "" {
				existing.Title = work.Title
			}
			if existing.Author == "" {
				existing.Author = work.Author
			}
			if existing.Format == "" {
				existing.Format = work.Format
			}
			if existing.URL == "" {
				existing.URL = work.URL
			}
			if existing.WorkUID == "" {
				existing.WorkUID = work.WorkUID
			}
			if strings.HasPrefix(existing.BatchID, "legacy-") || existing.BatchID == "" {
				if work.BatchID != "" && !strings.HasPrefix(work.BatchID, "legacy-") {
					existing.BatchID, existing.BatchURL = work.BatchID, work.BatchURL
				}
			}
			if work.DownloadedAt.After(existing.DownloadedAt) {
				existing.DownloadedAt = work.DownloadedAt
			}
			for _, tag := range work.Tags {
				key := ao3TagKey(tag)
				if seen[id][key] {
					continue
				}
				seen[id][key] = true
				existing.Tags = append(existing.Tags, tag)
			}
			continue
		}
		copyWork := work
		byID[id] = &copyWork
		seen[id] = map[string]bool{}
		for _, tag := range work.Tags {
			seen[id][ao3TagKey(tag)] = true
		}
	}
	out := make([]ao3DownloadedWork, 0, len(byID))
	for _, work := range byID {
		out = append(out, *work)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].DownloadedAt.Equal(out[j].DownloadedAt) {
			return out[i].DownloadedAt.After(out[j].DownloadedAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func extraStringList(extra map[string]any, key string) []string {
	values, _ := extra[key].([]any)
	names := make([]string, 0, len(values))
	for _, value := range values {
		if name, ok := value.(string); ok && strings.TrimSpace(name) != "" {
			names = append(names, name)
		}
	}
	return names
}

func ao3CurrentBookTagsDB(database *db.DB) ([]ao3TagCount, int) {
	works, err := ao3DownloadedWorksDB(database)
	if err != nil {
		return nil, 0
	}
	byKey := map[string]*ao3TagCount{}
	for _, work := range works {
		for _, name := range work.Tags {
			key := ao3TagKey(name)
			if key == "" {
				continue
			}
			if byKey[key] == nil {
				byKey[key] = &ao3TagCount{Name: name}
			}
			byKey[key].Count++
		}
	}
	tags := make([]ao3TagCount, 0, len(byKey))
	for _, tag := range byKey {
		tags = append(tags, *tag)
	}
	sort.Slice(tags, func(i, j int) bool {
		if tags[i].Count != tags[j].Count {
			return tags[i].Count > tags[j].Count
		}
		return strings.ToLower(tags[i].Name) < strings.ToLower(tags[j].Name)
	})
	return tags, len(works)
}

func ranobeDownloadedWorksDB(database *db.DB) ([]ranobeDownloadedWork, error) {
	rows, err := database.Read.Query(`SELECT f.id, COALESCE(bm.title, ''), COALESCE(bm.author, ''),
		COALESCE(bm.chapters, ''), COALESCE(bm.language, ''), COALESCE(bm.source, ''),
		COALESCE(bm.extra, ''), f.canonical_path, COALESCE(w.uid, ''), COALESCE(f.ingested_at, '')
		FROM book_metadata bm
		JOIN files f ON f.id = bm.file_id
		LEFT JOIN work_files wf ON wf.file_id = f.id
		LEFT JOIN works w ON w.id = wf.work_id
		WHERE bm.extra LIKE '%ranobelib_id%'
		ORDER BY f.id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var works []ranobeDownloadedWork
	for rows.Next() {
		var fileID int64
		var title, author, chapters, language, source, rawExtra, path, workUID, ingestedAt string
		if rows.Scan(&fileID, &title, &author, &chapters, &language, &source,
			&rawExtra, &path, &workUID, &ingestedAt) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(rawExtra), &extra) != nil {
			continue
		}
		id := extraInt64Value(extra, "ranobelib_id")
		if id == 0 {
			continue
		}
		slug := extraStringValue(extra, "ranobelib_slug")
		if slug == "" {
			if parsed, _, err := parseRanobeInput(source); err == nil {
				slug = parsed
			}
		}
		key := workUID
		if key == "" {
			key = "file:" + strconv.FormatInt(fileID, 10)
		}
		batchID, batchURL := downloadBatchFromExtra(extra, "ranobelib")
		works = append(works, ranobeDownloadedWork{
			Key: key, WorkUID: workUID, RanobeID: id, Title: title, Author: author,
			Format:    strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), "."),
			SourceURL: source, Slug: slug, Volume: extraStringValue(extra, "ranobelib_volume"),
			Branch:   extraStringValue(extra, "ranobelib_branch"),
			BranchID: extraInt64Value(extra, "ranobelib_branch_id"),
			Chapters: chapters, Language: language, DownloadedAt: extraDownloadedAt(extra, ingestedAt),
			BatchID: batchID, BatchURL: batchURL,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(works, func(i, j int) bool {
		if !works[i].DownloadedAt.Equal(works[j].DownloadedAt) {
			return works[i].DownloadedAt.After(works[j].DownloadedAt)
		}
		return works[i].RanobeID > works[j].RanobeID
	})
	return works, nil
}
