package web

import (
	"fmt"
	"strings"

	"bookbooru/internal/ao3"
	"bookbooru/internal/library"
	tagpkg "bookbooru/internal/tags"
)

type ao3DBTag struct {
	ID          int64
	CategoryID  int64
	IsAlias     bool
	CanonicalID int64
	Rejected    bool
}

// ao3TagReadiness answers whether a cached AO3 tag page has actually landed
// in the library database: canonical tag, aliases and, for relationship tags,
// their direct character implications.
type ao3TagReadiness struct {
	categoryIDs  map[string]int64
	tags         map[string]*ao3DBTag
	tagsByID     map[int64]*ao3DBTag
	implications map[int64]map[int64]bool
	usable       bool
}

func ao3DBTagKey(name string, categoryID int64) string {
	return fmt.Sprintf("%d|%s", categoryID, tagpkg.NormalizeName(name))
}

func newAO3TagReadiness(cx *library.Gallery) *ao3TagReadiness {
	r := &ao3TagReadiness{
		categoryIDs:  map[string]int64{},
		tags:         map[string]*ao3DBTag{},
		tagsByID:     map[int64]*ao3DBTag{},
		implications: map[int64]map[int64]bool{},
	}
	if cx == nil || cx.DB == nil {
		return r
	}
	rows, err := cx.DB.Read.Query(`SELECT id, name FROM tag_categories`)
	if err != nil {
		return r
	}
	for rows.Next() {
		var id int64
		var name string
		if rows.Scan(&id, &name) == nil {
			r.categoryIDs[strings.ToLower(strings.TrimSpace(name))] = id
		}
	}
	_ = rows.Close()

	rows, err = cx.DB.Read.Query(`SELECT id, name, category_id, is_alias, COALESCE(canonical_tag_id, 0), rejected FROM tags`)
	if err != nil {
		return r
	}
	for rows.Next() {
		var id, categoryID, canonicalID int64
		var isAlias, rejected int
		var name string
		if rows.Scan(&id, &name, &categoryID, &isAlias, &canonicalID, &rejected) != nil {
			continue
		}
		tag := &ao3DBTag{
			ID: id, CategoryID: categoryID, IsAlias: isAlias == 1,
			CanonicalID: canonicalID, Rejected: rejected == 1,
		}
		r.tags[ao3DBTagKey(name, categoryID)] = tag
		r.tagsByID[id] = tag
	}
	_ = rows.Close()

	rows, err = cx.DB.Read.Query(`SELECT parent_tag_id, implied_tag_id FROM tag_implications`)
	if err != nil {
		return r
	}
	for rows.Next() {
		var parentID, impliedID int64
		if rows.Scan(&parentID, &impliedID) != nil {
			continue
		}
		if r.implications[parentID] == nil {
			r.implications[parentID] = map[int64]bool{}
		}
		r.implications[parentID][impliedID] = true
	}
	_ = rows.Close()
	r.usable = true
	return r
}

func (r *ao3TagReadiness) resolve(name string, categoryID int64) *ao3DBTag {
	tag := r.tags[ao3DBTagKey(name, categoryID)]
	for i := 0; i < 4 && tag != nil && tag.IsAlias && tag.CanonicalID > 0; i++ {
		tag = r.tagsByID[tag.CanonicalID]
	}
	if tag == nil || tag.IsAlias || tag.Rejected {
		return nil
	}
	return tag
}

func (r *ao3TagReadiness) pageReady(page *ao3.TagPage, pages map[string]*ao3.TagPage) bool {
	if page == nil || !r.usable {
		return false
	}
	category := ao3BookCategory(page.Category)
	if category == "rating" {
		return true
	}
	if category == "" {
		return false
	}
	categoryID := r.categoryIDs[category]
	if categoryID == 0 {
		return false
	}
	name := page.Name
	if page.Merger != "" {
		name = page.Merger
	}
	canonical := r.resolve(name, categoryID)
	if canonical == nil {
		return false
	}
	if page.Merger != "" {
		alias := r.resolve(page.Name, categoryID)
		return alias != nil && alias.ID == canonical.ID
	}
	for _, synonym := range page.Synonyms {
		if ao3TagKey(synonym) == ao3TagKey(page.Name) {
			continue
		}
		if tagpkg.NormalizeName(synonym) == "" {
			continue
		}
		alias := r.resolve(synonym, categoryID)
		if alias == nil || alias.ID != canonical.ID {
			return false
		}
	}
	if category != "relationship" {
		return true
	}
	for _, parentName := range page.Parents {
		parentPage := pages[ao3TagKey(parentName)]
		if parentPage == nil {
			return false
		}
		parentCategory := ao3BookCategory(parentPage.Category)
		if parentCategory == "rating" {
			continue
		}
		if parentCategory == "" {
			return false
		}
		parentCategoryID := r.categoryIDs[parentCategory]
		if parentCategoryID == 0 {
			return false
		}
		parentName = parentPage.Name
		if parentPage.Merger != "" {
			parentName = parentPage.Merger
		}
		parent := r.resolve(parentName, parentCategoryID)
		if parent == nil {
			return false
		}
		if parent.ID == canonical.ID {
			continue
		}
		if !r.implications[canonical.ID][parent.ID] {
			return false
		}
	}
	return true
}
