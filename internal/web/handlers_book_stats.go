package web

import (
	"bookbooru/internal/book"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
)

// ensureBookStats fills word and character counts for books ingested before
// the stats columns existed. It is a no-op once both counts are present.
func (s *Server) ensureBookStats(img *models.Image, bm *models.BookMetadata) {
	if img == nil || bm == nil || img.IsGhost || img.CanonicalPath == "" {
		return
	}
	if bm.Words > 0 && bm.Characters > 0 {
		return
	}
	words, chars := book.FileStats(img.CanonicalPath, img.FileType)
	if words == 0 && chars == 0 {
		return
	}
	if bm.Words == 0 {
		bm.Words = int64(words)
	}
	if bm.Characters == 0 {
		bm.Characters = int64(chars)
	}
	if _, err := s.db().Write.Exec(
		`UPDATE book_metadata SET words = ?, characters = ? WHERE image_id = ?`,
		bm.Words, bm.Characters, img.ID,
	); err != nil {
		logx.Warnf("book stats %d: %v", img.ID, err)
	}
}
