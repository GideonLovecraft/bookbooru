package web

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	bookpkg "bookbooru/internal/book"
	"bookbooru/internal/gallery"
	"bookbooru/internal/markup"
	"bookbooru/internal/models"
	"bookbooru/internal/search"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/shared/webui"
	"bookbooru/internal/tagger"
	"bookbooru/internal/works"
)

// The render waits on Back's page; past this it keeps the page in the URL.
var rankPageBudget = 150 * time.Millisecond

type annotationView struct {
	ID    int64
	Body  template.HTML
	Style template.CSS
	doc   markup.Doc
}

type annotationEntry struct {
	models.Annotation
	Text string
}

type sourcePanelView struct {
	models.FileSource
	Annotations       []annotationEntry
	OriginalLines     []originalLine
	CommentaryHTML    template.HTML
	TranslatedHTML    template.HTML
	HasTranslationRow bool
	doc               markup.Doc
	transDoc          markup.Doc
}

type originalLine struct {
	Text  string
	IsURL bool
}

func buildOriginalLines(original string) []originalLine {
	var out []originalLine
	for _, line := range strings.Split(original, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, originalLine{Text: line, IsURL: gallery.ValidExternalURL(line)})
	}
	return out
}

func buildAnnotationViews(img *models.File, anns []models.Annotation, refs markup.Refs) []annotationView {
	if img.Width == nil || img.Height == nil || *img.Width <= 0 || *img.Height <= 0 || len(anns) == 0 {
		return nil
	}
	fw, fh := float64(*img.Width), float64(*img.Height)
	out := make([]annotationView, 0, len(anns))
	for _, a := range anns {
		x := min(max(a.X, 0), *img.Width)
		y := min(max(a.Y, 0), *img.Height)
		w := min(max(a.W, 0), *img.Width-x)
		h := min(max(a.H, 0), *img.Height-y)
		style := fmt.Sprintf("left:%.4f%%;top:%.4f%%;width:%.4f%%;height:%.4f%%",
			float64(x)/fw*100, float64(y)/fh*100, float64(w)/fw*100, float64(h)/fh*100)
		doc := markup.Parse(a.Body)
		doc.Collect(refs)
		out = append(out, annotationView{ID: a.ID, Style: template.CSS(style), doc: doc})
	}
	return out
}

func buildAnnotationEntries(anns []models.Annotation) []annotationEntry {
	if len(anns) == 0 {
		return nil
	}
	out := make([]annotationEntry, 0, len(anns))
	for _, a := range anns {
		out = append(out, annotationEntry{Annotation: a, Text: markup.Parse(a.Body).Text()})
	}
	return out
}

type detailData struct {
	baseData
	Image             models.File
	Filename          string
	WorkTags          []models.WorkTag
	SDMeta            *models.SDMetadata
	ComfyMeta         *models.ComfyUIMetadata
	ComfyNodes        []models.ComfyNode
	GenericMeta       []models.SDParam
	MangaMeta         *models.MangaMetadata
	IsManga           bool
	Silent            bool
	MisnamedExt       string
	ResumePage        int
	MangaHint         string
	Collections       []models.Collection
	Sources           []models.FileSource
	Annotations       []annotationView
	SourcePanels      []sourcePanelView
	ManualAnnotations []annotationEntry
	NoteHTML          template.HTML
	ExtraPaths        int
	PrevID            *int64
	NextID            *int64
	RefURL            string
	Ref               string
	BackQuery         string
	BackSort          string
	BackOrder         string
	BackPage          string
	BackSeed          string
	PrevBackPage      string
	PrevBackIdx       string
	NextBackPage      string
	NextBackIdx       string
	// template.URL, or html/template would escape the & separators.
	BackQS         template.URL
	BackKVQS       template.URL
	EnabledTaggers []tagger.TaggerStatus
	TaggersPresent bool
	TaggerReason   string
	WorkTaggers    []string
	FileSources    []string
	HasUserTags    bool
	HasStaleTags   bool
	TagSidebar     tagSidebar
	Lookup         lookupView
	NoPreview      bool
	PreviewNote    string
	PreviewScaled  bool
	PreviewMaxDim  int
	PluginSlot     pluginSlotView
	RewrittenBy    int64
	// Set for a row marked missing whose file is still there: LeftOut says
	// why the gallery leaves it out, empty when the next sync restores it.
	OnDisk  bool
	LeftOut string
	// The box the image is drawn in, held before its bytes arrive.
	BoxW, BoxH int
	// The thumbnail fills the box meanwhile.
	Placeholder bool
	PlaceFolder webui.FolderPicker
}

// External links go by sha because an image id can be reused after a delete.
func (s *Server) imageByHashHandler(w http.ResponseWriter, r *http.Request) {
	sha := r.PathValue("sha")
	if d := s.db(); d != nil {
		if id, err := gallery.FileIDBySHA(d.Read, sha); err == nil {
			http.Redirect(w, r, "/images/"+strconv.FormatInt(id, 10), http.StatusFound)
			return
		}
	}

	for _, cx := range s.allContexts() {
		if cx.DB == nil {
			continue
		}
		id, err := gallery.FileIDBySHA(cx.DB.Read, sha)
		if err != nil {
			continue
		}
		if err := s.switchGallery(cx.Name); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		http.Redirect(w, r, "/images/"+strconv.FormatInt(id, 10), http.StatusFound)
		return
	}
	s.notFoundHandler(w, r)
}

func (s *Server) detailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	img, err := loadImage(r.Context(), s.db(), id)
	if errors.Is(err, sql.ErrNoRows) {
		s.notFoundHandler(w, r)
		return
	}
	if err != nil {
		if r.Context().Err() != nil {
			return
		}
		logx.Errorf("detail of image %d: %v", id, err)
		http.Error(w, "Could not load this book.", http.StatusInternalServerError)
		return
	}
	if models.MediaKind(img.FileType) != "book" {
		s.notFoundHandler(w, r)
		return
	}
	workID := s.workIDForFile(id)
	if workID == 0 {
		// Legacy rows cannot exist for long in a book-only library; keep the
		// old page usable until the migration has run.
		s.notFoundHandler(w, r)
		return
	}
	target := fmt.Sprintf("/works/%d", workID)
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

type relatedBook struct {
	ID       int64
	Title    string
	Author   string
	Series   string
	BookType string
	Year     string
}

type shelfBooks struct {
	Name  string
	Books []relatedBook
}

type bookBookmark struct {
	ID          int64
	LocatorType string
	Locator     string
	Note        string
	Page        string
	CreatedAt   string
}

type bookPageData struct {
	baseData
	Image             models.File
	Book              models.BookMetadata
	Tags              []models.WorkTag
	Collections       []models.Collection
	ShelfBooks        []shelfBooks
	Reviews           []models.WorkReview
	Bookmarks         []bookBookmark
	SameAuthor        []relatedBook
	SameSeries        []relatedBook
	AuthorTagID       int64
	AuthorTagForm     string
	SeriesTagID       int64
	SeriesTagForm     string
	Filename          string
	FileStem          string
	ProgressPercent   int
	CoverNotice       string
	Notice            string
	SidebarURL        string
	BackURL           string
	EditURL           string
	RedownloadSource  string
	CanConvertAO3HTML bool
	Work              *workPageView
	ReadFileID        int64
	ReadProgress      int
	ReadLabel         string
}

func (s *Server) renderBookPage(w http.ResponseWriter, r *http.Request, img *models.File, workTags []models.WorkTag, collections []models.Collection, current ...*works.Work) {
	book, err := gallery.LoadBookMeta(s.db().Read, img.ID)
	if err != nil {
		book = &models.BookMetadata{
			FileID: img.ID,
			Title:  strings.TrimSuffix(filepath.Base(img.CanonicalPath), filepath.Ext(img.CanonicalPath)),
		}
	}
	s.ensureBookStats(img, book)
	// Details show the default file's own facts. book_metadata carries the
	// work's catalog fields when the default changes; work_files keeps the
	// per-file words/characters/chapters.
	var wfWords, wfChars int64
	var wfChapters string
	if err := s.db().Read.QueryRow(`SELECT words, characters, chapters FROM work_files WHERE file_id = ?`, img.ID).
		Scan(&wfWords, &wfChars, &wfChapters); err == nil {
		book.Words, book.Characters, book.Chapters = wfWords, wfChars, wfChapters
	}
	var progress float64
	_ = s.db().Read.QueryRow(`SELECT percent FROM book_progress WHERE file_id = ?`, img.ID).Scan(&progress)
	filename := filepath.Base(img.CanonicalPath)
	if img.IsGhost {
		filename = ""
	}
	redownloadSource := downloadSourceLabel(book.Extra)
	if redownloadSource == "" && img.CanonicalPath != "" {
		if side, ok := bookpkg.ReadSidecar(img.CanonicalPath); ok {
			redownloadSource = downloadSourceLabelMap(side.Extra)
		}
	}
	coverNotice := ""
	switch r.URL.Query().Get("cover") {
	case "updated":
		coverNotice = "Cover updated."
	case "removed":
		coverNotice = "Custom cover removed."
	case "missing":
		coverNotice = "Choose an image file to upload."
	case "invalid":
		coverNotice = "That file is not a readable image."
	}
	notice := ""
	switch r.URL.Query().Get("converted") {
	case "1":
		notice = "Converted to EPUB 3. Original FB2 removed."
	case "partial":
		notice = "Converted to EPUB 3, but the original FB2 could not be removed."
	case "ao3html":
		notice = "Converted AO3 HTML to EPUB. Original HTML removed to trash."
	case "ao3html-partial":
		notice = "Converted AO3 HTML to EPUB, but the original HTML could not be removed."
	}
	wk := workOrNil(current)
	canConvertAO3HTML := img.FileType == "html" && redownloadSource == "AO3"
	readFileID, readProgress, readLabel := s.continueRead(wk, img.ID)
	var authorTagID, seriesTagID int64
	authorTagForm, seriesTagForm := "", ""
	if t, ok := s.canonicalMetadataTag("author", book.Author); ok {
		authorTagID, authorTagForm = t.ID, metadataTagForm("author", t.Name)
	}
	if t, ok := s.canonicalMetadataTag("series", book.Series); ok {
		seriesTagID, seriesTagForm = t.ID, metadataTagForm("series", t.Name)
	}
	back := parseBackContext(r)
	backURL := back.GalleryURL()
	editValues := back.URLValues()
	editURL := fmt.Sprintf("/books/%d/edit", img.ID)
	if encoded := editValues.Encode(); encoded != "" {
		editURL += "?" + encoded
	}
	pageBase := s.base(r, "gallery", book.Title+" - "+s.booruName())
	pageBase.BooksURL = backURL
	s.renderTemplate(w, "book_detail.html", bookPageData{
		baseData:          pageBase,
		Image:             *img,
		Book:              *book,
		Work:              s.buildWorkPageView(wk),
		ReadFileID:        readFileID,
		ReadProgress:      readProgress,
		ReadLabel:         readLabel,
		Tags:              workTags,
		Collections:       collections,
		ShelfBooks:        s.relatedShelfBooks(collections, img.ID),
		Reviews:           s.workReviews(img.ID),
		Bookmarks:         s.bookBookmarks(img.ID),
		SameAuthor:        s.relatedBooks("author", book.Author, img.ID),
		SameSeries:        s.relatedBooks("series", book.Series, img.ID),
		AuthorTagID:       authorTagID,
		AuthorTagForm:     authorTagForm,
		SeriesTagID:       seriesTagID,
		SeriesTagForm:     seriesTagForm,
		Filename:          filename,
		FileStem:          strings.TrimSuffix(filename, filepath.Ext(filename)),
		ProgressPercent:   int(math.Round(progress * 100)),
		CoverNotice:       coverNotice,
		Notice:            notice,
		SidebarURL:        buildSidebarURL("", []int64{img.ID}) + "&book=1",
		BackURL:           backURL,
		EditURL:           editURL,
		RedownloadSource:  redownloadSource,
		CanConvertAO3HTML: canConvertAO3HTML,
	})
}

func workOrNil(current []*works.Work) *works.Work {
	if len(current) > 0 {
		return current[0]
	}
	return nil
}

func (s *Server) bookBookmarks(id int64) []bookBookmark {
	rows, err := s.db().Read.Query(
		`SELECT id, locator_type, locator, note, created_at FROM book_bookmarks
		 WHERE file_id = ? ORDER BY created_at DESC`, id)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	out := []bookBookmark{}
	for rows.Next() {
		var b bookBookmark
		if err := rows.Scan(&b.ID, &b.LocatorType, &b.Locator, &b.Note, &b.CreatedAt); err != nil {
			break
		}
		if b.LocatorType == "page" {
			b.Page = "p. " + b.Locator
		} else if b.LocatorType == "scroll" {
			if p, err := strconv.ParseFloat(b.Locator, 64); err == nil {
				b.Page = fmt.Sprintf("%.0f%%", p*100)
			}
		} else if i := strings.Index(b.Note, " · "); i > 0 && strings.HasPrefix(b.Note, "p. ") {
			b.Page = b.Note[:i]
		}
		out = append(out, b)
	}
	return out
}

// relatedBooks finds other books sharing one bibliographic field. The field
// is a fixed whitelist, never user input.
func (s *Server) relatedBooks(field, value string, exclude int64) []relatedBook {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	// Prefer the canonical tag, so aliases and merged translations share one
	// author/series relation. Fall back to raw metadata for libraries
	// whose tags have not been generated yet.
	if tag, ok := s.canonicalMetadataTag(field, value); ok {
		if out := s.relatedBooksByTag(tag.ID, exclude, field); len(out) > 0 {
			return out
		}
	}
	var query string
	switch field {
	case "author":
		query = `SELECT bm.file_id, bm.title, bm.author, bm.series, bm.book_type,
		                COALESCE(NULLIF(bm.year,''), substr(bm.published,1,4))
		         FROM book_metadata bm JOIN files i ON i.id = bm.file_id
		         WHERE bm.file_id <> ? AND i.is_missing = 0 AND bm.author = ? COLLATE NOCASE
		           AND EXISTS (SELECT 1 FROM works w WHERE w.primary_file_id = i.id)
		         ORDER BY bm.series_index, bm.title LIMIT 4`
	case "series":
		query = `SELECT bm.file_id, bm.title, bm.author, bm.series, bm.book_type,
		                COALESCE(NULLIF(bm.year,''), substr(bm.published,1,4))
		         FROM book_metadata bm JOIN files i ON i.id = bm.file_id
		         WHERE bm.file_id <> ? AND i.is_missing = 0 AND bm.series = ? COLLATE NOCASE
		           AND EXISTS (SELECT 1 FROM works w WHERE w.primary_file_id = i.id)
		         ORDER BY bm.series_index, bm.title LIMIT 4`
	default:
		return nil
	}
	rows, err := s.db().Read.Query(query, exclude, value)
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

func (s *Server) relatedShelfBooks(collections []models.Collection, exclude int64) []shelfBooks {
	var out []shelfBooks
	for _, collection := range collections {
		rows, err := s.db().Read.Query(`
			SELECT bm.file_id, bm.title, bm.author, bm.series, bm.book_type,
			       COALESCE(NULLIF(bm.year,''), substr(bm.published,1,4))
			FROM work_shelves ws
			JOIN files i ON i.id = ws.file_id
			JOIN works w ON w.primary_file_id = i.id
			JOIN book_metadata bm ON bm.file_id = i.id
			WHERE ws.name = ? AND i.id <> ? AND i.is_missing = 0
			ORDER BY ws.position IS NULL, ws.position, i.id LIMIT 4`,
			collection.Name, exclude)
		if err != nil {
			continue
		}
		var books []relatedBook
		for rows.Next() {
			var b relatedBook
			if rows.Scan(&b.ID, &b.Title, &b.Author, &b.Series, &b.BookType, &b.Year) == nil {
				books = append(books, b)
			}
		}
		_ = rows.Close()
		if len(books) > 0 {
			out = append(out, shelfBooks{Name: collection.Name, Books: books})
		}
	}
	return out
}

func (s *Server) relatedImagesHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !isHTMXRequest(r) {
		dst := "/images/" + idStr
		if r.URL.RawQuery != "" {
			dst += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, dst, http.StatusSeeOther)
		return
	}
	related, _ := s.tagSvc().RelatedImages(id, 6, resolveCeiling(r, s.active()).ExcludedTagIDs())
	back := parseBackContext(r)
	s.renderTemplate(w, "partials/related_images.html", map[string]any{
		"Images":        related,
		"ActiveGallery": s.activeGallery(),
		"SourceID":      id,
		"BackKVQS":      back.QueryString("&"),
	})
}

// A source row's tagger_name is its source label, so auto=false lists sources.
func distinctTaggerNames(tags []models.WorkTag, auto bool) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tags {
		if t.IsAuto != auto || t.TaggerName == "" || seen[t.TaggerName] {
			continue
		}
		seen[t.TaggerName] = true
		out = append(out, t.TaggerName)
	}
	return out
}

// One prev/next step reaches at most a neighbour page, and a page-sized
// read costs the same at any depth, where a rank COUNT grows with it.
func (s *Server) pageHoldingMatch(ctx context.Context, sq search.Query, id int64, arrived, pageSize int) (int, bool) {
	if arrived < 1 || pageSize < 1 {
		return 0, false
	}
	for _, page := range []int{arrived, arrived + 1, arrived - 1} {
		if page < 1 || ctx.Err() != nil {
			continue
		}
		probe := sq
		probe.Page, probe.Limit = page, pageSize
		probe.SkipCount, probe.Cached = true, false
		res, err := search.Execute(ctx, s.source(), probe)
		if err != nil {
			return 0, false
		}
		if slices.ContainsFunc(res.Results, func(img models.File) bool { return img.ID == id }) {
			return page, true
		}
	}
	return 0, false
}

func (s *Server) findAdjacentImages(ctx context.Context, currentID int64, queryStr, sortStr, orderStr, seedStr string, ceiling *Ceiling) (prevID, nextID *int64) {
	sq := adjacentSearchQuery(queryStr, sortStr, orderStr, seedStr, ceiling)
	prevID, nextID, err := search.ExecuteAdjacent(ctx, s.source(), sq, currentID)
	if err != nil {
		logx.Warnf("findAdjacentImages: %v", err)
	}
	return
}

func adjacentSearchQuery(queryStr, sortStr, orderStr, seedStr string, ceiling *Ceiling) search.Query {
	sq := viewQuery(search.Parse(queryStr), queryStr, sortStr, orderStr, ceiling)
	if sortStr == "random" && seedStr != "" {
		if seed, err := strconv.ParseInt(seedStr, 10, 64); err == nil {
			sq.RandomSeed = seed
		}
	}
	return sq
}

// The collection pin is read before the ceiling's terms join the expr.
func viewQuery(expr search.Expr, text, sortStr, orderStr string, ceiling *Ceiling) search.Query {
	sq := search.Query{
		Expr:         ceiling.Apply(expr),
		Sort:         sortStr,
		Order:        orderStr,
		Cached:       true,
		Text:         text,
		CeilingLevel: ceiling.Level(),
	}
	if sortStr == "order" {
		sq.OrderCollection = search.PinnedCollectionName(expr)
	}
	return sq
}

// A file over the ingest cap is left to the backfill: too big to hash per view.
func (s *Server) md5CellGet(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt64(w, r, "id")
	if !ok {
		return
	}
	cx := s.active()
	if cx == nil || cx.DB == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if maxMB := s.maxFileSizeMB(); maxMB > 0 {
		var size int64
		if err := cx.DB.Read.QueryRow(`SELECT file_size FROM files WHERE id = ?`, id).Scan(&size); err == nil &&
			size > int64(maxMB)*1024*1024 {
			s.renderTemplate(w, "partials/md5_cell.html", map[string]any{"Deferred": true})
			return
		}
	}
	sum, err := cx.StoreMD5(r.Context(), id)
	if err != nil {
		logx.Debugf("md5 cell %d: %v", id, err)
	}
	s.renderTemplate(w, "partials/md5_cell.html", map[string]any{"MD5": sum})
}
