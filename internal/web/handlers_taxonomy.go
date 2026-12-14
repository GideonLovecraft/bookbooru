package web

import (
	"database/sql"
	"net/http"
	"net/url"
	"strings"

	"bookbooru/internal/db"
	"bookbooru/internal/models"
)

type taxonomyEntry struct {
	Name  string
	URL   string
	Count int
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
	Books         []models.Image
}

func (s *Server) taxonomyPage(field, kind, heading, active string) (taxonomyPageData, bool) {
	cx := s.active()
	if cx == nil {
		return taxonomyPageData{}, false
	}
	query := `SELECT bm.` + field + `, COUNT(*)
	          FROM book_metadata bm JOIN images i ON i.id = bm.image_id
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
		data.Entries = append(data.Entries, taxonomyEntry{
			Name:  name,
			URL:   "/" + kind + "/" + url.PathEscape(name),
			Count: count,
		})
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
	query := `SELECT ` + models.ImageRowColumns + `
	          FROM book_metadata bm JOIN images i ON i.id = bm.image_id
	          WHERE bm.` + field + ` = ? COLLATE NOCASE AND i.is_missing = 0
	            AND EXISTS (SELECT 1 FROM works w WHERE w.primary_file_id = i.id)
	          ORDER BY ` + order + ` LIMIT 1000`
	books, err := db.QueryAll(cx.DB.Read, func(rows *sql.Rows) (models.Image, error) {
		return models.ScanImageRow(rows)
	}, query, name)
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
	})
}

func (s *Server) authorBooksHandler(w http.ResponseWriter, r *http.Request) {
	s.taxonomyBooks(w, r, "author", "author", "authors")
}

func (s *Server) seriesBooksHandler(w http.ResponseWriter, r *http.Request) {
	s.taxonomyBooks(w, r, "series", "series", "series")
}
