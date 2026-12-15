package web

import (
	"database/sql"
	"errors"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"bookbooru/internal/book"
	"bookbooru/internal/gallery"
	"bookbooru/internal/works"
)

// Work page views. The Work is the book object; its editions are languages
// and its files are formats/copies.
type workPageView struct {
	ID               int64
	OriginalLanguage string
	FileCount        int
	Editions         []workEditionView
}

type workEditionView struct {
	ID         int64
	Language   string
	Label      string
	IsOriginal bool
	IsSelected bool
	Translator string
	Publisher  string
	Year       string
	ISBN       string
	Progress   int
	Files      []workFileView
}

type workFileView struct {
	FileID          int64
	Format          string
	IsPrimary       bool
	IsFormatPrimary bool
	IsGhost         bool
	IsMissing       bool
	Words           int64
	Characters      int64
	FileSize        int64
	Progress        int
	IsCurrent       bool
	FolderPath      string
	FileStem        string
	Filename        string
}

func (s *Server) workHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	wk, err := works.ByID(s.db(), id)
	if errors.Is(err, works.ErrNotFound) {
		s.notFoundHandler(w, r)
		return
	}
	if err != nil {
		s.notFoundHandler(w, r)
		return
	}
	pf := wk.PrimaryFile()
	if pf == nil || pf.FileID == 0 {
		s.notFoundHandler(w, r)
		return
	}
	_, workTags, _ := s.tagSvc().GetWorkTags(pf.FileID)
	collections, _ := gallery.CollectionsForImage(s.db(), pf.FileID)
	s.ensureWorkSidecars(wk)
	s.renderBookPage(w, r, &pf.Image, workTags, collections, wk)
}

// ensureWorkSidecars writes the work/edition UIDs and normalized tags to each
// file's sidecar when it is missing or stale. It is a cheap no-op once the
// sidecar already names the current work/edition.
func (s *Server) ensureWorkSidecars(wk *works.Work) {
	if wk == nil {
		return
	}
	for i := range wk.Files {
		f := &wk.Files[i]
		if f.Image.IsGhost || f.Image.IsMissing || f.Image.CanonicalPath == "" {
			continue
		}
		e := wk.EditionForFile(f.FileID)
		side, _ := book.ReadSidecar(f.Image.CanonicalPath)
		if e != nil && side.WorkUID == wk.UID && side.EditionUID == e.UID {
			continue
		}
		bm, err := gallery.LoadBookMeta(s.db().Read, f.FileID)
		if err != nil {
			continue
		}
		s.writeBookSidecar(&f.Image, *bm)
	}
}

func (s *Server) buildWorkPageView(wk *works.Work) *workPageView {
	if wk == nil {
		return nil
	}
	v := &workPageView{ID: wk.ID, OriginalLanguage: wk.OriginalLanguage}
	v.FileCount = len(wk.Files)
	progress := map[int64]int{}
	rows, err := s.db().Read.Query(`SELECT edition_id, percent FROM edition_progress`)
	if err == nil {
		for rows.Next() {
			var id int64
			var pct float64
			if rows.Scan(&id, &pct) == nil {
				progress[id] = int(pct*100 + 0.5)
			}
		}
		_ = rows.Close()
	}
	fileProgress := map[int64]int{}
	frows, err := s.db().Read.Query(`SELECT file_id, percent FROM book_progress`)
	if err == nil {
		for frows.Next() {
			var id int64
			var pct float64
			if frows.Scan(&id, &pct) == nil {
				fileProgress[id] = int(pct*100 + 0.5)
			}
		}
		_ = frows.Close()
	}
	primaryEdition := int64(0)
	if pf := wk.PrimaryFile(); pf != nil {
		primaryEdition = pf.EditionID
	}
	for _, e := range wk.Editions {
		ev := workEditionView{
			ID: e.ID, Language: e.Language, IsOriginal: e.IsOriginal,
			IsSelected: e.ID == primaryEdition,
			Translator: e.Translator, Publisher: e.Publisher, Year: e.Year, ISBN: e.ISBN,
			Progress: progress[e.ID],
		}
		for _, f := range wk.Files {
			if f.EditionID != e.ID {
				continue
			}
			ev.Files = append(ev.Files, workFileView{
				FileID: f.FileID, Format: f.Format, IsPrimary: f.IsPrimary,
				IsFormatPrimary: f.IsFormatPrimary, IsGhost: f.Image.IsGhost,
				IsMissing: f.Image.IsMissing, Words: f.Words, Characters: f.Characters,
				FileSize: f.Image.FileSize,
				Progress: fileProgress[f.FileID], IsCurrent: f.FileID == wk.PrimaryFileID,
				FolderPath: f.Image.FolderPath,
				Filename:   filepath.Base(f.Image.CanonicalPath),
				FileStem:   strings.TrimSuffix(filepath.Base(f.Image.CanonicalPath), filepath.Ext(f.Image.CanonicalPath)),
			})
		}
		v.Editions = append(v.Editions, ev)
	}
	return v
}

// workIDForFile maps a book file to its work ID; 0 means no work row (legacy).
func (s *Server) workIDForFile(fileID int64) int64 {
	var id int64
	err := s.db().Read.QueryRow(`SELECT work_id FROM work_files WHERE file_id = ?`, fileID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) || err != nil {
		return 0
	}
	return id
}

// continueRead picks the file "Continue" opens: the last-read non-ghost file
// of the work, then the work default, then the fallback file.
func (s *Server) continueRead(wk *works.Work, fallback int64) (fileID int64, percent int, label string) {
	if wk == nil {
		return fallback, 0, ""
	}
	var format, lang string
	var pct float64
	err := s.db().Read.QueryRow(
		`SELECT wf.file_id, wf.format, e.language, COALESCE(bp.percent, 0)
		 FROM work_files wf
		 JOIN files i ON i.id = wf.file_id AND i.is_ghost = 0
		 JOIN editions e ON e.id = wf.edition_id
		 LEFT JOIN book_history bh ON bh.file_id = wf.file_id
		 LEFT JOIN book_progress bp ON bp.file_id = wf.file_id
		 WHERE wf.work_id = ?
		 ORDER BY bh.opened_at IS NULL, bh.opened_at DESC, wf.is_primary DESC, wf.file_id
		 LIMIT 1`, wk.ID,
	).Scan(&fileID, &format, &lang, &pct)
	if err != nil || fileID == 0 {
		return fallback, 0, ""
	}
	parts := make([]string, 0, 2)
	if lang != "" {
		parts = append(parts, bookLanguageLabel(lang))
	}
	if format != "" {
		parts = append(parts, strings.ToUpper(format))
	}
	return fileID, int(pct*100 + 0.5), strings.Join(parts, " · ")
}
