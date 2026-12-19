package web

import (
	"bookbooru/internal/book"
	"bookbooru/internal/i18n"
)

func localizedBookType(s string) string {
	switch s {
	case "short_story", "light_novel", "fanfiction", "article", "textbook", "non_fiction", "academic_work", "compilation", "novel":
		return i18n.T("book.type." + s)
	default:
		return s
	}
}

func localizedBookStatus(s string) string {
	switch book.NormalizeStatus(s) {
	case "complete", "in_progress", "hiatus", "abandoned":
		return i18n.T("book.status." + book.NormalizeStatus(s))
	default:
		return s
	}
}

func localizedBookRating(s string) string {
	switch book.NormalizeRating(s) {
	case "general", "teen", "mature", "explicit":
		return i18n.T("book.rating." + book.NormalizeRating(s))
	default:
		return i18n.T("book.rating.unrated")
	}
}
