package web

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

type pdfOCRPage struct {
	Page      int    `json:"page"`
	Lang      string `json:"lang"`
	Text      string `json:"text"`
	Boxes     string `json:"boxes"`
	UpdatedAt string `json:"updated_at"`
}

type pdfOCRFilePage struct {
	Page      int             `json:"page"`
	Lang      string          `json:"lang"`
	Text      string          `json:"text"`
	Boxes     json.RawMessage `json:"boxes"`
	UpdatedAt string          `json:"updated_at"`
}

type pdfOCRFile struct {
	Version   int              `json:"version"`
	Generator string           `json:"generator"`
	ImageID   int64            `json:"image_id"`
	Source    string           `json:"source"`
	Pages     []pdfOCRFilePage `json:"pages"`
}

func (s *Server) pdfOCRGet(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	if img.FileType != "pdf" {
		http.NotFound(w, r)
		return
	}
	pages, err := s.pdfOCRPages(img.ID)
	if err != nil {
		http.Error(w, "Could not load OCR.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(pages)
}

func (s *Server) pdfOCRPost(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	if img.FileType != "pdf" {
		http.NotFound(w, r)
		return
	}
	var body struct {
		Page  int             `json:"page"`
		Lang  string          `json:"lang"`
		Text  string          `json:"text"`
		Boxes json.RawMessage `json:"boxes"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&body); err != nil {
		http.Error(w, "Bad request.", http.StatusBadRequest)
		return
	}
	if body.Page < 1 || len(body.Text) > 4<<20 {
		http.Error(w, "Bad page or text.", http.StatusBadRequest)
		return
	}
	if len(body.Boxes) == 0 {
		body.Boxes = json.RawMessage("[]")
	}
	lang := strings.TrimSpace(body.Lang)
	if len(lang) > 32 {
		lang = lang[:32]
	}
	_, err := s.db().Write.Exec(
		`INSERT INTO pdf_ocr_pages (image_id, page, lang, text, boxes, updated_at)
		 VALUES (?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(image_id, page) DO UPDATE SET
		   lang = excluded.lang, text = excluded.text, boxes = excluded.boxes, updated_at = excluded.updated_at`,
		img.ID, body.Page, lang, body.Text, string(body.Boxes))
	if err != nil {
		http.Error(w, "Could not save OCR.", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pdfOCRSave writes a sidecar JSON file next to the PDF. This is the
// file-level export of the OCR cache, not a modification of the PDF bytes.
func (s *Server) pdfOCRSave(w http.ResponseWriter, r *http.Request) {
	img, ok := s.loadBookImage(w, r)
	if !ok {
		return
	}
	if img.FileType != "pdf" {
		http.NotFound(w, r)
		return
	}
	pages, err := s.pdfOCRPages(img.ID)
	if err != nil {
		http.Error(w, "Could not load OCR.", http.StatusInternalServerError)
		return
	}
	if len(pages) == 0 {
		http.Error(w, "No OCR text to save.", http.StatusConflict)
		return
	}
	exported := make([]pdfOCRFilePage, 0, len(pages))
	for _, p := range pages {
		boxes := json.RawMessage(p.Boxes)
		if len(boxes) == 0 {
			boxes = json.RawMessage("[]")
		}
		exported = append(exported, pdfOCRFilePage{
			Page: p.Page, Lang: p.Lang, Text: p.Text, Boxes: boxes, UpdatedAt: p.UpdatedAt,
		})
	}
	out := pdfOCRFile{
		Version:   1,
		Generator: "bookbooru / PaddleOCR",
		ImageID:   img.ID,
		Source:    img.CanonicalPath,
		Pages:     exported,
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		http.Error(w, "Could not encode OCR.", http.StatusInternalServerError)
		return
	}
	path := img.CanonicalPath + ".ocr.json"
	if err := os.WriteFile(path, data, 0o644); err != nil {
		http.Error(w, "Could not write "+path+": "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"path": path})
}

func (s *Server) pdfOCRPages(imageID int64) ([]pdfOCRPage, error) {
	rows, err := s.db().Read.Query(
		`SELECT page, lang, text, boxes, updated_at FROM pdf_ocr_pages WHERE image_id = ? ORDER BY page`, imageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []pdfOCRPage{}
	for rows.Next() {
		var p pdfOCRPage
		if err := rows.Scan(&p.Page, &p.Lang, &p.Text, &p.Boxes, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
