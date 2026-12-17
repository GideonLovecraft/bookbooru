package web

import (
	"context"
	"errors"
	"sort"
	"strings"

	"bookbooru/internal/ao3"
	"bookbooru/internal/library"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/tags"
)

type ao3ApplyStats struct {
	Tags         int
	Aliases      int
	Implications int
	Adopted      int
	Errors       int
}

// ao3CachedTagPages returns the dependency closure that is already present in
// the tag-page cache. missing reports whether any requested tag or parent page
// is not cached yet, meaning the fetch phase will make network requests.
func ao3CachedTagPages(used []string, state ao3TagSyncState) (pages map[string]*ao3.TagPage, missing bool) {
	queue := append([]string(nil), used...)
	scheduled := make(map[string]bool, len(queue))
	for _, name := range queue {
		if key := ao3TagKey(name); key != "" {
			scheduled[key] = true
		}
	}
	seen := map[string]bool{}
	pages = map[string]*ao3.TagPage{}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		key := ao3TagKey(name)
		if key == "" || seen[key] {
			continue
		}
		page := state.Pages[key]
		if page == nil {
			missing = true
			continue
		}
		seen[key] = true
		pages[ao3TagKey(page.Name)] = page
		for _, parent := range append(append([]string(nil), page.Parents...), page.MetaTags...) {
			if pk := ao3TagKey(parent); pk != "" && !scheduled[pk] {
				scheduled[pk] = true
				queue = append(queue, parent)
			}
		}
		if page.Merger != "" {
			if mk := ao3TagKey(page.Merger); mk != "" && !scheduled[mk] {
				scheduled[mk] = true
				queue = append(queue, page.Merger)
			}
		}
	}
	return pages, missing
}

// applyAO3TagPages writes cached or freshly fetched AO3 tag pages into the
// library. Cache-first callers can invoke it before a slow fetch phase; a
// final call over the complete closure makes relationships to newly fetched
// parents converge too.
func (s *Server) applyAO3TagPages(ctx context.Context, cx *library.Gallery, pages map[string]*ao3.TagPage) (ao3ApplyStats, error) {
	var stats ao3ApplyStats
	if len(pages) == 0 {
		return stats, nil
	}
	if err := ctx.Err(); err != nil {
		return stats, err
	}
	sorted := make([]*ao3.TagPage, 0, len(pages))
	for _, page := range pages {
		sorted = append(sorted, page)
	}
	sort.Slice(sorted, func(i, j int) bool { return strings.ToLower(sorted[i].Name) < strings.ToLower(sorted[j].Name) })

	categoryIDs := map[string]int64{}
	for _, page := range sorted {
		if err := ctx.Err(); err != nil {
			return stats, err
		}
		cat := ao3BookCategory(page.Category)
		if cat == "" || cat == "rating" {
			continue
		}
		if _, ok := categoryIDs[cat]; ok {
			continue
		}
		id, err := s.ao3EnsureCategory(cx, cat)
		if err != nil {
			logx.Warnf("AO3 tag sync: category %q: %v", cat, err)
			continue
		}
		categoryIDs[cat] = id
	}

	tagByKey := map[string]*models.Tag{}
	for _, page := range sorted {
		if err := ctx.Err(); err != nil {
			return stats, err
		}
		if page.Merger != "" {
			continue
		}
		cat := ao3BookCategory(page.Category)
		catID := categoryIDs[cat]
		if cat == "" || cat == "rating" || catID == 0 {
			continue
		}
		tag, err := cx.TagSvc.GetOrCreateTagFrom(page.Name, catID, "ao3")
		if err != nil {
			stats.Errors++
			logx.Warnf("AO3 tag sync: create tag %q: %v", page.Name, err)
			continue
		}
		if tag.Origin != "ao3" {
			if err := cx.TagSvc.AdoptOrigin(tag.ID, "ao3"); err != nil {
				logx.Warnf("AO3 tag sync: adopt tag %q: %v", page.Name, err)
			} else {
				stats.Adopted++
			}
		}
		tagByKey[ao3TagKey(page.Name)] = tag
		stats.Tags++
	}
	// A merger target normally was queued and fetched, but keep the alias
	// useful even if its page was skipped.
	for _, page := range sorted {
		if err := ctx.Err(); err != nil {
			return stats, err
		}
		if page.Merger == "" {
			continue
		}
		key := ao3TagKey(page.Merger)
		if tagByKey[key] != nil {
			continue
		}
		cat := ao3BookCategory(page.Category)
		catID := categoryIDs[cat]
		if cat == "" || cat == "rating" || catID == 0 {
			continue
		}
		tag, err := cx.TagSvc.GetOrCreateTagFrom(page.Merger, catID, "ao3")
		if err != nil {
			stats.Errors++
			logx.Warnf("AO3 tag sync: create canonical tag %q: %v", page.Merger, err)
			continue
		}
		if tag.Origin != "ao3" {
			if err := cx.TagSvc.AdoptOrigin(tag.ID, "ao3"); err != nil {
				logx.Warnf("AO3 tag sync: adopt tag %q: %v", page.Merger, err)
			} else {
				stats.Adopted++
			}
		}
		tagByKey[key] = tag
		stats.Tags++
	}
	for _, page := range sorted {
		if err := ctx.Err(); err != nil {
			return stats, err
		}
		cat := ao3BookCategory(page.Category)
		catID := categoryIDs[cat]
		if cat == "" || cat == "rating" || catID == 0 {
			continue
		}
		if page.Merger != "" {
			canonical := tagByKey[ao3TagKey(page.Merger)]
			if canonical == nil {
				continue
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
			continue
		}
		canonical := tagByKey[ao3TagKey(page.Name)]
		if canonical == nil {
			continue
		}
		for _, synonym := range page.Synonyms {
			if ao3TagKey(synonym) == ao3TagKey(page.Name) {
				continue
			}
			if alias, err := s.ao3AliasOrMerge(cx, synonym, catID, canonical.ID); err == nil {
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
	}
	for _, page := range sorted {
		if err := ctx.Err(); err != nil {
			return stats, err
		}
		if page.Merger != "" {
			continue
		}
		child := tagByKey[ao3TagKey(page.Name)]
		if child == nil {
			continue
		}
		parents := append(append([]string(nil), page.Parents...), page.MetaTags...)
		for _, parentName := range parents {
			key := ao3TagKey(parentName)
			if pp := pages[key]; pp != nil && pp.Merger != "" {
				key = ao3TagKey(pp.Merger)
			}
			parent := tagByKey[key]
			if parent == nil || parent.ID == child.ID {
				continue
			}
			isNew, err := cx.TagSvc.AddImplicationFrom(child.ID, parent.ID, "ao3")
			if err != nil {
				if !errors.Is(err, tags.ErrImplicationSelf) {
					stats.Errors++
				}
				continue
			}
			if isNew {
				stats.Implications++
			}
		}
	}
	return stats, nil
}
