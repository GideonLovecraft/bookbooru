package tags

import (
	"errors"
	"strings"

	"bookbooru/internal/models"
)

// MetadataTagName turns a metadata value (an author, series, year, …) into the
// tag spelling it generates. The book metadata keeps its display wording; the
// tag uses underscores and the normal tag-name rules.
func MetadataTagName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return NormalizeTagName(strings.ReplaceAll(value, " ", "_"))
}

// FindMetadataTag resolves a metadata value to its existing canonical tag,
// following an alias to the canonical spelling. It never creates a tag.
// ErrTagNotFound means no tag (canonical or alias) holds that name yet.
func (s *Service) FindMetadataTag(category, value string) (*models.Tag, error) {
	name := MetadataTagName(value)
	if name == "" {
		return nil, ErrTagNotFound
	}
	catID, ok, err := CategoryIDByName(s.db, category)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrTagNotFound
	}
	tag, err := s.FindTag(name, catID)
	if err != nil {
		if errors.Is(err, ErrTagNotFound) {
			return nil, ErrTagNotFound
		}
		return nil, err
	}
	return tag, nil
}
