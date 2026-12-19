package web

import (
	"slices"
	"strings"

	"bookbooru/internal/book"
	"bookbooru/internal/i18n"
)

type bookTypeOption struct {
	Value string
	Label string
}

var bookTypeValues = []string{
	book.TypeAcademicWork, book.TypeArticle, book.TypeCompilation,
	book.TypeFanfiction, book.TypeLightNovel, book.TypeNonfiction,
	book.TypeNovel, book.TypeShortStory, book.TypeTextbook,
}

func bookTypeOptions() []bookTypeOption {
	options := make([]bookTypeOption, 0, len(bookTypeValues))
	for _, value := range bookTypeValues {
		options = append(options, bookTypeOption{Value: value, Label: localizedBookType(value)})
	}
	slices.SortFunc(options, func(a, b bookTypeOption) int {
		return strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label))
	})
	return options
}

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
