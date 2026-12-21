package web

import (
	"strings"

	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
)

// canonicalMetadataTag resolves a bibliographic value (author, series, year)
// to its canonical tag, following aliases. It is how metadata-based related
// books and author/series pages pick up merged spellings and translations.
func (s *Server) canonicalMetadataTag(field, value string) (*models.Tag, bool) {
	svc := s.tagSvc()
	if svc == nil || strings.TrimSpace(value) == "" {
		return nil, false
	}
	tag, err := svc.FindMetadataTag(field, value)
	if err != nil || tag == nil {
		return nil, false
	}
	return tag, true
}

// relatedBooksByTag lists other primary works carrying the canonical tag.
func (s *Server) relatedBooksByTag(tagID, exclude int64, field string) []relatedBook {
	order := "bm.series COLLATE NOCASE, CAST(NULLIF(bm.series_index, '') AS INTEGER), bm.title COLLATE NOCASE"
	rows, err := s.db().Read.Query(
		`SELECT bm.file_id, bm.title, bm.author, bm.series, bm.book_type,
		        COALESCE(NULLIF(bm.year,''), substr(bm.published,1,4))
		 FROM work_tags it
		 JOIN works w ON w.primary_file_id = it.file_id
		 JOIN files i ON i.id = w.primary_file_id
		 JOIN book_metadata bm ON bm.file_id = i.id
		 WHERE it.tag_id = ? AND i.id <> ? AND i.is_missing = 0 AND it.stale = 0
		 ORDER BY `+order+` LIMIT 4`, tagID, exclude)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	var out []relatedBook
	for rows.Next() {
		var b relatedBook
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Series, &b.BookType, &b.Year); err != nil {
			break
		}
		out = append(out, b)
	}
	return out
}

// metadataTagForm is the display form ("author:joe_abercrombie") for a tag.
func metadataTagForm(category, name string) string {
	if name == "" {
		return ""
	}
	return category + ":" + name
}

// backfillMetadataTags runs once after startup sync: works that have no
// metadata tag source yet get their author/series/year/type/status/rating
// tags, ghosts get their meta:ghost tag, then missing series → author
// implications are filled in. Existing non-ghost metadata tags are not
// rewritten on every boot.
func (s *Server) backfillMetadataTags() {
	for _, cx := range s.set.All() {
		if cx == nil || cx.Degraded {
			continue
		}
		s.ensureCoverOwnershipMarkers(cx)
		rows, err := cx.DB.Read.Query(`SELECT w.primary_file_id FROM works w
			JOIN files i ON i.id = w.primary_file_id
			WHERE i.is_missing = 0
			  AND (i.is_ghost = 1 OR NOT EXISTS (SELECT 1 FROM work_tag_sources s
			                                    WHERE s.file_id = w.primary_file_id AND s.source = ?))`, models.TagSourceMetadata)
		if err != nil {
			logx.Warnf("metadata tag backfill %q: %v", cx.Name, err)
			continue
		}
		var ids []int64
		for rows.Next() {
			var id int64
			if rows.Scan(&id) == nil {
				ids = append(ids, id)
			}
		}
		_ = rows.Close()
		for _, id := range ids {
			if err := gallery.GenerateBookMetadataTags(cx.Handle, id); err != nil {
				logx.Warnf("metadata tag backfill %q file %d: %v", cx.Name, id, err)
			}
		}
		if err := gallery.BackfillMetadataImplications(cx.Handle); err != nil {
			logx.Warnf("metadata implication backfill %q: %v", cx.Name, err)
		}
		if cx.DB.BookTypesBackfilled {
			if n, err := gallery.RefreshDownloadedBookTypeTags(cx.Handle); err != nil {
				logx.Warnf("downloaded book type tags %q: %v", cx.Name, err)
			} else if n > 0 {
				cx.InvalidateCaches()
				logx.Infof("downloaded book type tags %q: %d work(s)", cx.Name, n)
			}
		}
		if n, err := gallery.BackfillMetaBookTags(cx.Handle); err != nil {
			logx.Warnf("meta book tag backfill %q: %v", cx.Name, err)
		} else if n > 0 {
			logx.Infof("meta book tag backfill %q: %d book(s)", cx.Name, n)
		}
		if len(ids) > 0 {
			cx.InvalidateCaches()
			logx.Infof("metadata tag backfill %q: %d work(s)", cx.Name, len(ids))
		}
		grows, err := cx.DB.Read.Query(`SELECT id FROM files WHERE is_ghost = 1 AND is_missing = 0`)
		if err != nil {
			logx.Warnf("ghost cover backfill %q: %v", cx.Name, err)
			continue
		}
		var ghostIDs []int64
		for grows.Next() {
			var id int64
			if grows.Scan(&id) == nil {
				ghostIDs = append(ghostIDs, id)
			}
		}
		_ = grows.Close()
		for _, id := range ghostIDs {
			if err := gallery.Rebuild("", cx.ThumbnailsPath, id, models.FileTypeGhost); err != nil {
				logx.Warnf("ghost cover backfill %q file %d: %v", cx.Name, id, err)
			}
		}
	}
	s.cleanupDownloaderSidecars()
}
