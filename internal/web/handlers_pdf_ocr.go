package web

import (
	"encoding/json"
	"net/http"
	"strings"
)

type pdfOCRPage struct {
	Page      int    `json:"page"`
	Lang      string `json:"lang"`
	Text      string `json:"text"`
	Boxes     string `json:"boxes"`
	Blocks    string `json:"blocks"`
	UpdatedAt string `json:"updated_at"`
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
		Boxes  json.RawMessage `json:"boxes"`
		Blocks json.RawMessage `json:"blocks"`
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
	if len(body.Blocks) == 0 {
		body.Blocks = json.RawMessage("[]")
	}
	lang := strings.TrimSpace(body.Lang)
	if len(lang) > 32 {
		lang = lang[:32]
	}
	_, err := s.db().Write.Exec(
		`INSERT INTO pdf_ocr_pages (image_id, page, lang, text, boxes, blocks, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, datetime('now'))
		 ON CONFLICT(image_id, page) DO UPDATE SET
		   lang = excluded.lang, text = excluded.text, boxes = excluded.boxes,
		   blocks = excluded.blocks, updated_at = excluded.updated_at`,
		img.ID, body.Page, lang, body.Text, string(body.Boxes), string(body.Blocks))
	if err != nil {
		http.Error(w, "Could not save OCR.", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) pdfOCRPages(imageID int64) ([]pdfOCRPage, error) {
	rows, err := s.db().Read.Query(
		`SELECT page, lang, text, boxes, blocks, updated_at FROM pdf_ocr_pages WHERE image_id = ? ORDER BY page`, imageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []pdfOCRPage{}
	for rows.Next() {
		var p pdfOCRPage
		if err := rows.Scan(&p.Page, &p.Lang, &p.Text, &p.Boxes, &p.Blocks, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
