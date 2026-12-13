package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"bookbooru/internal/db"
	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
	"bookbooru/internal/search"
	"bookbooru/internal/shared/logx"
)

type shelfPageData struct {
	baseData
	Name      string
	ShelfPath string
	Count     int
	Books     []models.Image
	Shelves   []shelfNav
	Manage    shelfManageData
}

type shelfNav struct {
	Name   string
	Path   string
	Active bool
}

type shelfManageData struct {
	ShelfName string
	ShelfPath string
	Gallery   string
	Query     string
	Count     int
	Books     []shelfManageBook
	Err       string
}

type shelfManageBook struct {
	ID      int64
	Title   string
	Author  string
	OnShelf bool
}

func shelfPath(name string) string {
	return "/shelves/" + url.PathEscape(strings.TrimSpace(name))
}

func shelfExpr(name string) search.Expr {
	return search.Parse("shelf:" + strconv.Quote(name))
}

func (s *Server) shelfHandler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	if name == "" {
		s.notFoundHandler(w, r)
		return
	}
	ok, err := gallery.ShelfExists(s.db(), name)
	if err != nil || !ok {
		s.notFoundHandler(w, r)
		return
	}

	ceiling := resolveCeiling(r, s.active())
	queryStr := "shelf:" + strconv.Quote(name)
	sq := viewQuery(shelfExpr(name), queryStr, "order", "asc", ceiling)
	sq.Page, sq.Limit, sq.DeferCount = 1, 500, false
	result, err := search.Execute(r.Context(), s.source(), sq)
	if err != nil {
		logx.Errorf("shelf search: %v", err)
		hxRefuse(w, r, http.StatusInternalServerError, "Could not load this shelf.")
		return
	}
	s.decorateBookRows(s.active(), result.Results)

	names, _ := gallery.ListShelfNames(s.db())
	shelves := make([]shelfNav, 0, len(names))
	for _, n := range names {
		shelves = append(shelves, shelfNav{Name: n, Path: shelfPath(n), Active: strings.EqualFold(n, name)})
	}
	manage, _ := s.shelfManageData(r, name, "")
	s.renderTemplate(w, "shelf_page.html", shelfPageData{
		baseData:  s.base(r, "collections", name+" - "+s.booruName()),
		Name:      name,
		ShelfPath: shelfPath(name),
		Count:     result.Total,
		Books:     result.Results,
		Shelves:   shelves,
		Manage:    manage,
	})
}

func (s *Server) shelfManageData(r *http.Request, name, query string) (shelfManageData, error) {
	ceiling := resolveCeiling(r, s.active())
	sq := viewQuery(search.WithBookFallback(search.Parse(query)), strings.TrimSpace(query), "title", "asc", ceiling)
	sq.Page, sq.Limit, sq.DeferCount = 1, 120, false
	result, err := search.Execute(r.Context(), s.source(), sq)
	if err != nil {
		return shelfManageData{}, err
	}
	s.decorateBookRows(s.active(), result.Results)

	members, err := gallery.CollectionMemberIDs(s.db(), name)
	if err != nil {
		return shelfManageData{}, err
	}
	onShelf := make(map[int64]bool, len(members))
	for _, id := range members {
		onShelf[id] = true
	}
	books := make([]shelfManageBook, 0, len(result.Results))
	for _, img := range result.Results {
		books = append(books, shelfManageBook{
			ID:      img.ID,
			Title:   img.BookTitle,
			Author:  img.BookAuthor,
			OnShelf: onShelf[img.ID],
		})
	}
	return shelfManageData{
		ShelfName: name,
		ShelfPath: shelfPath(name),
		Gallery:   s.activeGallery(),
		Query:     query,
		Count:     len(members),
		Books:     books,
	}, nil
}

func (s *Server) shelfManageList(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	if name == "" {
		http.NotFound(w, r)
		return
	}
	data, err := s.shelfManageData(r, name, r.URL.Query().Get("q"))
	if err != nil {
		data = shelfManageData{ShelfName: name, ShelfPath: shelfPath(name), Gallery: s.activeGallery(), Err: "Could not load books."}
	}
	s.renderTemplate(w, "partials/shelf_manage_list.html", data)
}

func (s *Server) consolidateShelfTags(w http.ResponseWriter, r *http.Request) {
	if !parseFormOK(w, r) {
		return
	}
	name := strings.TrimSpace(r.PathValue("name"))
	ids, err := gallery.CollectionMemberIDs(s.db(), name)
	if err != nil {
		flashStatus(w, http.StatusInternalServerError, "Could not read the shelf.")
		return
	}
	if len(ids) < 2 {
		flashStatus(w, http.StatusBadRequest, "A shelf needs at least two books to consolidate tags.")
		return
	}
	setFlashHeader(w, "Consolidating tags…", "ok", nil)
	s.startIDsJob(w, models.JobTypeTag, ids, func(ids []int64) {
		s.runShelfTagConsolidation(ids, name)
	})
}

func (s *Server) runShelfTagConsolidation(ids []int64, name string) {
	placeholders, args := db.InPlaceholders(ids)
	rows, err := s.db().Read.Query(
		`SELECT DISTINCT it.tag_id
		 FROM image_tags it
		 JOIN tags t ON t.id = it.tag_id
		 JOIN tag_categories tc ON tc.id = t.category_id
		 WHERE it.image_id IN (`+placeholders+`) AND LOWER(tc.name) NOT IN ('rating', 'year')`, args...)
	if err != nil {
		s.jobs.Finish(err, false, "", "Could not read shelf tags.")
		return
	}
	defer rows.Close()
	var tagIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			s.jobs.Finish(err, false, "", "Could not read shelf tags.")
			return
		}
		tagIDs = append(tagIDs, id)
	}
	if err := rows.Err(); err != nil {
		s.jobs.Finish(err, false, "", "Could not read shelf tags.")
		return
	}
	if len(tagIDs) == 0 {
		s.jobs.Finish(nil, false, "", "No tags to copy on "+name+".")
		return
	}

	total := len(ids)
	copied := 0
	s.jobs.Update(0, total, "consolidating tags…")
	for i, id := range ids {
		if s.jobs.Context().Err() != nil {
			s.jobs.Finish(nil, true, "consolidation cancelled", "")
			return
		}
		results, err := s.tagSvc().AddTagsToOneImage(id, tagIDs, "shelf consolidation")
		if err != nil {
			s.jobs.Finish(err, false, "", "Could not copy tags onto book "+strconv.FormatInt(id, 10)+".")
			return
		}
		for _, res := range results {
			if res.Added || res.Promoted {
				copied++
			}
		}
		s.jobs.Update(i+1, total, "consolidating tags…")
	}
	s.jobs.Finish(nil, false, "", "Consolidated tags: "+strconv.Itoa(copied)+" tag assignments across "+strconv.Itoa(total)+" books.")
}

func (s *Server) shelfAddBook(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	id, ok := pathInt64(w, r, "id")
	if !ok {
		return
	}
	if err := gallery.AddCollectionMembership(s.db(), id, name, nil); err != nil {
		logx.Errorf("add book to shelf: %v", err)
	}
	s.shelfManageResponse(w, r, name)
}

func (s *Server) shelfRemoveBook(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	id, ok := pathInt64(w, r, "id")
	if !ok {
		return
	}
	if err := gallery.RemoveCollectionMembership(s.db(), id, name); err != nil {
		logx.Errorf("remove book from shelf: %v", err)
	}
	s.shelfManageResponse(w, r, name)
}

func (s *Server) shelfManageResponse(w http.ResponseWriter, r *http.Request, name string) {
	query := strings.TrimSpace(r.FormValue("q"))
	data, err := s.shelfManageData(r, name, query)
	if err != nil {
		data = shelfManageData{ShelfName: name, ShelfPath: shelfPath(name), Gallery: s.activeGallery(), Query: query, Err: "Could not load books."}
	}
	s.renderTemplate(w, "partials/shelf_manage_list.html", data)
}
