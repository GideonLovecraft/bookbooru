package web

import (
	"context"
	"errors"

	"bookbooru/internal/ao3"
	"bookbooru/internal/library"
	"bookbooru/internal/shared/logx"
	tagpkg "bookbooru/internal/tags"
)

type ao3ApplyStats struct {
	Tags         int
	Aliases      int
	Implications int
	Adopted      int
	Errors       int
}

// applyCachedAO3TagPages applies every cached page in the selected work scope
// without making an AO3 request. Missing pages are left for the normal network
// pass; this only shortens the window where an already-cached page sits
// unapplied behind a rate-limited request.
func (s *Server) applyCachedAO3TagPages(ctx context.Context, cx *library.Gallery, used []string, state *ao3TagSyncState) error {
	topLevel := make(map[string]bool, len(used))
	for _, name := range used {
		if key := ao3TagKey(name); key != "" {
			topLevel[key] = true
		}
	}
	seen := map[string]bool{}
	applied := map[string]bool{}
	processing := map[string]bool{}
	var process func(name string, expand bool) error
	process = func(name string, expand bool) error {
		key := ao3TagKey(name)
		if key == "" || seen[key] || processing[key] {
			return nil
		}
		page := state.Pages[key]
		if page == nil {
			return nil
		}
		processing[key] = true
		defer delete(processing, key)
		if _, err := s.applyAO3TagPage(ctx, cx, page); err != nil {
			return err
		}
		seen[key] = true
		seen[ao3TagKey(page.Name)] = true
		applied[key] = true
		applied[ao3TagKey(page.Name)] = true
		if page.Merger != "" {
			return process(page.Merger, false)
		}
		if (expand || topLevel[key]) && ao3BookCategory(page.Category) == "relationship" {
			for _, parent := range page.Parents {
				if err := process(parent, false); err != nil {
					return err
				}
			}
			s.addAO3RelationshipImplications(cx, page, state, applied)
		}
		return nil
	}
	for _, name := range used {
		if err := process(name, true); err != nil {
			return err
		}
	}
	return nil
}

// applyAO3TagPage writes one cached/fetched page immediately. It deliberately
// does not follow parents or metatags: the caller scopes dependency expansion.
func (s *Server) applyAO3TagPage(ctx context.Context, cx *library.Gallery, page *ao3.TagPage) (ao3ApplyStats, error) {
	var stats ao3ApplyStats
	if err := ctx.Err(); err != nil {
		return stats, err
	}
	if page == nil {
		return stats, nil
	}
	cat := ao3BookCategory(page.Category)
	if cat == "" || cat == "rating" {
		return stats, nil
	}
	catID, err := s.ao3EnsureCategory(cx, cat)
	if err != nil {
		stats.Errors++
		logx.Warnf("AO3 tag sync: category %q: %v", cat, err)
		return stats, nil
	}
	if catID == 0 {
		return stats, nil
	}
	if page.Merger != "" {
		merger := tagpkg.NormalizeName(page.Merger)
		if merger == "" {
			return stats, nil
		}
		canonical, err := cx.TagSvc.GetOrCreateTagFrom(merger, catID, "ao3")
		if err != nil {
			stats.Errors++
			logx.Warnf("AO3 tag sync: create canonical tag %q: %v", page.Merger, err)
			return stats, nil
		}
		if canonical.Origin != "ao3" {
			if err := cx.TagSvc.AdoptOrigin(canonical.ID, "ao3"); err != nil {
				logx.Warnf("AO3 tag sync: adopt tag %q: %v", page.Merger, err)
			} else {
				stats.Adopted++
			}
		}
		if alias, err := s.ao3AliasOrMerge(cx, page.Name, catID, canonical.ID); err == nil {
			if alias.Origin != "ao3" {
				if err := cx.TagSvc.AdoptOrigin(alias.ID, "ao3"); err != nil {
					logx.Warnf("AO3 tag sync: adopt alias %q: %v", page.Name, err)
				} else {
					stats.Adopted++
				}
			}
			stats.Aliases++
		} else {
			stats.Errors++
		}
		return stats, nil
	}
	name := tagpkg.NormalizeName(page.Name)
	if name == "" {
		return stats, nil
	}
	tag, err := cx.TagSvc.GetOrCreateTagFrom(name, catID, "ao3")
	if err != nil {
		stats.Errors++
		logx.Warnf("AO3 tag sync: create tag %q: %v", page.Name, err)
		return stats, nil
	}
	if tag.Origin != "ao3" {
		if err := cx.TagSvc.AdoptOrigin(tag.ID, "ao3"); err != nil {
			logx.Warnf("AO3 tag sync: adopt tag %q: %v", page.Name, err)
		} else {
			stats.Adopted++
		}
	}
	stats.Tags++
	for _, synonym := range page.Synonyms {
		if ao3TagKey(synonym) == ao3TagKey(page.Name) {
			continue
		}
		if tagpkg.NormalizeName(synonym) == "" {
			continue
		}
		if alias, err := s.ao3AliasOrMerge(cx, synonym, catID, tag.ID); err == nil {
			if alias.Origin != "ao3" {
				if err := cx.TagSvc.AdoptOrigin(alias.ID, "ao3"); err != nil {
					logx.Warnf("AO3 tag sync: adopt alias %q: %v", synonym, err)
				} else {
					stats.Adopted++
				}
			}
			stats.Aliases++
		} else {
			stats.Errors++
		}
	}
	return stats, nil
}

// addAO3RelationshipImplications connects a relationship tag only to the
// direct character pages that were processed for it. It never follows general
// tag parents, metatags or children.
func (s *Server) addAO3RelationshipImplications(cx *library.Gallery, page *ao3.TagPage, state *ao3TagSyncState, applied map[string]bool) (implications, errCount int) {
	if page == nil || page.Merger != "" || ao3BookCategory(page.Category) != "relationship" {
		return 0, 0
	}
	catID, ok, err := tagpkg.CategoryIDByName(cx.DB, "relationship")
	if err != nil || !ok {
		return 0, 1
	}
	child, err := cx.TagSvc.FindTag(tagpkg.NormalizeName(page.Name), catID)
	if err != nil || child == nil {
		return 0, 1
	}
	for _, parentName := range page.Parents {
		key := ao3TagKey(parentName)
		if key == "" || !applied[key] {
			continue
		}
		parentPage := state.Pages[key]
		if parentPage == nil {
			continue
		}
		parentCat := ao3BookCategory(parentPage.Category)
		if parentCat == "" || parentCat == "rating" {
			continue
		}
		parentCatID, err := s.ao3EnsureCategory(cx, parentCat)
		if err != nil || parentCatID == 0 {
			errCount++
			continue
		}
		canonicalName := parentPage.Name
		if parentPage.Merger != "" {
			canonicalName = parentPage.Merger
		}
		parent, err := cx.TagSvc.FindTag(tagpkg.NormalizeName(canonicalName), parentCatID)
		if err != nil || parent == nil || parent.ID == child.ID {
			continue
		}
		isNew, err := cx.TagSvc.AddImplicationFrom(child.ID, parent.ID, "ao3")
		if err != nil {
			if !errors.Is(err, tagpkg.ErrImplicationSelf) {
				errCount++
			}
			continue
		}
		if isNew {
			implications++
		}
	}
	return implications, errCount
}
