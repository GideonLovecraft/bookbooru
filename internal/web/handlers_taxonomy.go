package web

import (
	"database/sql"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"bookbooru/internal/db"
	"bookbooru/internal/models"
)

type taxonomyEntry struct {
	Name      string
	URL       string
	Count     int
	TagID     int64
	Series    []taxonomyEntry
	HasAuthor bool
}

type taxonomyPageData struct {
	baseData
	Heading string
	Kind    string
	Entries []taxonomyEntry
}

type bookListPageData struct {
	baseData
	Name          string
	Heading       string
	Kind          string
	ActiveGallery string
	Count         int
	Books         []models.File
	TagID         int64
	TagForm       string
}

func (s *Server) taxonomyPage(field, kind, heading, active string) (taxonomyPageData, bool) {
	cx := s.active()
	if cx == nil {
		return taxonomyPageData{}, false
	}
	query := `SELECT bm.` + field + `, COUNT(*)
	          FROM book_metadata bm JOIN files i ON i.id = bm.file_id
	          WHERE TRIM(bm.` + field + `) <> '' AND i.is_missing = 0
	            AND EXISTS (SELECT 1 FROM works w WHERE w.primary_file_id = i.id)
	          GROUP BY bm.` + field + ` COLLATE NOCASE
	          ORDER BY COUNT(*) DESC, bm.` + field + ` COLLATE NOCASE
	          LIMIT 1000`
	rows, err := cx.DB.Read.Query(query)
	if err != nil {
		return taxonomyPageData{}, false
	}
	defer func() { _ = rows.Close() }()
	data := taxonomyPageData{Heading: heading, Kind: kind}
	// Group by the canonical tag when one exists, so aliases and merged
	// translations appear once under the canonical author/series.
	type aggregate struct {
		entry *taxonomyEntry
		best  int
	}
	agg := map[string]*aggregate{}
	for rows.Next() {
		var name string
		var count int
		if err := rows.Scan(&name, &count); err != nil {
			break
		}
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		// The list shows the human spelling (most common raw metadata value)
		// while the URL targets the canonical tag, so aliases still merge.
		key, urlName := "raw:"+strings.ToLower(name), name
		var tagID int64
		if tag, ok := s.canonicalMetadataTag(field, name); ok {
			key, urlName = "tag:"+tag.Name, tag.Name
			tagID = tag.ID
		}
		if a := agg[key]; a != nil {
			a.entry.Count += count
			if count > a.best {
				a.best = count
				a.entry.Name = name
			}
			continue
		}
		agg[key] = &aggregate{
			entry: &taxonomyEntry{
				Name:  name,
				URL:   "/?q=" + url.QueryEscape(field+":"+urlName),
				Count: count,
				TagID: tagID,
			},
			best: count,
		}
	}
	for _, a := range agg {
		data.Entries = append(data.Entries, *a.entry)
	}
	if field == "author" {
		for i := range data.Entries {
			entry := &data.Entries[i]
			if entry.TagID == 0 {
				continue
			}
			implied, err := s.tagSvc().ImpliedBy(entry.TagID)
			if err != nil {
				continue
			}
			for _, im := range implied {
				if im.Stale || !strings.EqualFold(im.ParentCategoryName, "series") {
					continue
				}
				entry.Series = append(entry.Series, taxonomyEntry{
					Name: im.ParentName,
					URL:  "/?q=" + url.QueryEscape("series:"+im.ParentName),
				})
			}
		}
	}
	if field == "series" {
		for i := range data.Entries {
			entry := &data.Entries[i]
			if entry.TagID == 0 {
				continue
			}
			implied, err := s.tagSvc().ListImplications(entry.TagID)
			if err != nil {
				continue
			}
			for _, im := range implied {
				if !im.Stale && strings.EqualFold(im.ImpliedCategoryName, "author") {
					entry.HasAuthor = true
					break
				}
			}
		}
	}
	sort.Slice(data.Entries, func(i, j int) bool {
		if data.Entries[i].Count != data.Entries[j].Count {
			return data.Entries[i].Count > data.Entries[j].Count
		}
		return strings.ToLower(data.Entries[i].Name) < strings.ToLower(data.Entries[j].Name)
	})
	if len(data.Entries) > 1000 {
		data.Entries = data.Entries[:1000]
	}
	return data, true
}

func (s *Server) authorsHandler(w http.ResponseWriter, r *http.Request) {
	data, ok := s.taxonomyPage("author", "authors", "Authors", "authors")
	if !ok {
		s.notFoundHandler(w, r)
		return
	}
	data.baseData = s.base(r, "authors", "Authors - "+s.booruName())
	s.renderTemplate(w, "taxonomy.html", data)
}

func (s *Server) seriesListHandler(w http.ResponseWriter, r *http.Request) {
	data, ok := s.taxonomyPage("series", "series", "Series", "series")
	if !ok {
		s.notFoundHandler(w, r)
		return
	}
	data.baseData = s.base(r, "series", "Series - "+s.booruName())
	s.renderTemplate(w, "taxonomy.html", data)
}

func (s *Server) taxonomyBooks(w http.ResponseWriter, r *http.Request, field, kind, active string) {
	name := strings.TrimSpace(r.PathValue("name"))
	cx := s.active()
	if name == "" || cx == nil {
		s.notFoundHandler(w, r)
		return
	}
	order := "bm.series COLLATE NOCASE, CAST(NULLIF(bm.series_index, '') AS INTEGER), bm.title COLLATE NOCASE"
	if field == "series" {
		order = "CAST(NULLIF(bm.series_index, '') AS INTEGER), bm.title COLLATE NOCASE"
	}
	var (
		books   []models.File
		err     error
		tagID   int64
		tagName string
	)
	if tag, ok := s.canonicalMetadataTag(field, name); ok {
		tagID, tagName = tag.ID, tag.Name
		query := `SELECT ` + models.FileRowColumns + `
		          FROM work_tags it
		          JOIN works w ON w.primary_file_id = it.file_id
		          JOIN files i ON i.id = w.primary_file_id
		          JOIN book_metadata bm ON bm.file_id = i.id
		          WHERE it.tag_id = ? AND it.stale = 0 AND i.is_missing = 0
		          ORDER BY ` + order + ` LIMIT 1000`
		books, err = db.QueryAll(cx.DB.Read, func(rows *sql.Rows) (models.File, error) {
			return models.ScanFileRow(rows)
		}, query, tagID)
	} else {
		query := `SELECT ` + models.FileRowColumns + `
		          FROM book_metadata bm JOIN files i ON i.id = bm.file_id
		          WHERE bm.` + field + ` = ? COLLATE NOCASE AND i.is_missing = 0
		            AND EXISTS (SELECT 1 FROM works w WHERE w.primary_file_id = i.id)
		          ORDER BY ` + order + ` LIMIT 1000`
		books, err = db.QueryAll(cx.DB.Read, func(rows *sql.Rows) (models.File, error) {
			return models.ScanFileRow(rows)
		}, query, name)
	}
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	s.decorateBookRows(cx, books)
	s.renderTemplate(w, "book_list.html", bookListPageData{
		baseData:      s.base(r, active, name+" - "+s.booruName()),
		Name:          name,
		Heading:       name,
		Kind:          kind,
		ActiveGallery: cx.Name,
		Count:         len(books),
		Books:         books,
		TagID:         tagID,
		TagForm:       metadataTagForm(field, tagName),
	})
}

func (s *Server) authorBooksHandler(w http.ResponseWriter, r *http.Request) {
	s.taxonomyBooks(w, r, "author", "author", "authors")
}

func (s *Server) seriesBooksHandler(w http.ResponseWriter, r *http.Request) {
	s.taxonomyBooks(w, r, "series", "series", "series")
}
