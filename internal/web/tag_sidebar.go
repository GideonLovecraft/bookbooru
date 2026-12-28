package web

import (
	"cmp"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"

	"bookbooru/internal/gallery"
	"bookbooru/internal/models"
	"bookbooru/internal/shared/logx"
	"bookbooru/internal/shared/session"
	"bookbooru/internal/tags"
)

// Deeper chains render at this level: the column is too narrow for more.
const maxTagDepth = 3

type tagSidebarRow struct {
	models.WorkTag
	Depth      int
	Marker     string
	MarkerKind string
	MarkerHint string
	NameHint   string
	Source     string
	Orphaned   bool
	RemoveURL  string
	// The parents on the image that imply the row, when it is listed in
	// its own category rather than under them.
	ImpliedBy string
}

// sidebarTagState describes how a tag on a single work got there: direct,
// implied by a parent on the same work, or both.
type sidebarTagState struct {
	Direct  bool
	Implied bool
	Parents string
}

// sidebarTagStates finds the parents that imply tags on one work. It reports
// own+implied rows too: work_tags stores those as direct rows, so the stored
// IsImplied flag alone cannot tell the two states apart.
func (s *Server) sidebarTagStates(fileID int64) map[int64]sidebarTagState {
	_, workTags, err := s.tagSvc().GetWorkTags(fileID)
	if err != nil {
		logx.Warnf("sidebar tag states: %v", err)
		return nil
	}
	onImage := make(map[int64]models.WorkTag, len(workTags))
	names := make(map[int64]string, len(workTags))
	ids := make([]int64, 0, len(workTags))
	for _, t := range workTags {
		onImage[t.TagID] = t
		names[t.TagID] = t.TagName
		ids = append(ids, t.TagID)
	}
	edges, err := s.tagSvc().ImplicationsForParents(ids)
	if err != nil {
		logx.Warnf("sidebar tag states: %v", err)
		return nil
	}
	parents := make(map[int64]map[string]bool)
	implied := make(map[int64][]int64)
	for parent, list := range edges {
		if _, ok := onImage[parent]; !ok {
			continue
		}
		for _, im := range list {
			if _, ok := onImage[im.ImpliedID]; !ok {
				continue
			}
			implied[parent] = append(implied[parent], im.ImpliedID)
			if parents[im.ImpliedID] == nil {
				parents[im.ImpliedID] = map[string]bool{}
			}
			parents[im.ImpliedID][names[parent]] = true
		}
	}
	justified := tags.JustifiedImplied(workTags, implied)
	out := make(map[int64]sidebarTagState, len(parents))
	for tagID, set := range parents {
		// An orphaned implied row is removable (same rule as the tag
		// sidebar): only an implication reached from an own row counts.
		if onImage[tagID].IsImplied && !justified[tagID] {
			continue
		}
		ps := make([]string, 0, len(set))
		for name := range set {
			ps = append(ps, name)
		}
		sort.Slice(ps, func(i, j int) bool {
			return gallery.NaturalLess(strings.ToLower(ps[i]), strings.ToLower(ps[j]))
		})
		out[tagID] = sidebarTagState{
			Direct:  !onImage[tagID].IsImplied,
			Implied: true,
			Parents: strings.Join(ps, ", "),
		}
	}
	return out
}

// An implied row goes with its parent, so it gets a button only once orphaned.
func (r tagSidebarRow) Removable() bool { return !r.IsImplied || r.Orphaned }

type tagSidebarSection struct {
	Name         string
	Color        string
	Rows         []tagSidebarRow
	DeleteURL    string
	DeleteCount  int
	DeleteShared int
}

const (
	tagModeCategory = "category"
	tagModeSource   = "source"
)

const tagModeCookieName = "bookbooru_tag_mode"

const (
	impliedNested = "nested"
	impliedOwn    = "own"
)

const impliedModeCookieName = "bookbooru_implied_mode"

type tagSidebar struct {
	FileID     int64
	Sections   []tagSidebarSection
	StaleCount int
	Mode       string
	Implied    string
	HasImplied bool
}

type viewPref struct{ cookie, def, alt string }

var (
	tagModePref     = viewPref{cookie: tagModeCookieName, def: tagModeCategory, alt: tagModeSource}
	impliedModePref = viewPref{cookie: impliedModeCookieName, def: impliedNested, alt: impliedOwn}
)

func (p viewPref) normalize(v string) string {
	if v == p.alt {
		return p.alt
	}
	return p.def
}

func (p viewPref) read(r *http.Request) string { return p.normalize(session.FromCookie(r, p.cookie)) }

func (p viewPref) write(w http.ResponseWriter, r *http.Request, mode string) {
	if mode == p.alt {
		setPrefCookie(w, r, p.cookie, p.alt)
		return
	}
	setPrefCookie(w, r, p.cookie, "")
}

func (p viewPref) resolve(w http.ResponseWriter, r *http.Request, param string) string {
	requested := r.URL.Query().Get(param)
	if requested == "" {
		return p.read(r)
	}
	mode := p.normalize(requested)
	p.write(w, r, mode)
	return mode
}

func (s *Server) buildTagSidebar(fileID int64, mode, impliedMode string, workTags []models.WorkTag) tagSidebar {
	sb := tagSidebar{FileID: fileID, Mode: mode, Implied: impliedMode}
	if len(workTags) == 0 {
		return sb
	}
	ledger, err := s.tagSvc().TagSourcesForImage(fileID)
	if err != nil {
		logx.Warnf("TagSourcesForImage(%d): %v", fileID, err)
	}
	taggerNames := distinctTaggerNames(workTags, true)
	aliases := s.aliasNames(workTags)

	rows := make(map[int64]tagSidebarRow, len(workTags))
	for _, t := range workTags {
		r := tagSidebarRow{
			WorkTag:   t,
			NameHint:  nameHint(t.TagName, aliases[t.TagID]),
			Source:    rowSource(t),
			RemoveURL: fmt.Sprintf("/images/%d/tags/%d", fileID, t.TagID),
		}
		annotateTagRow(&r, ledger[t.TagID], taggerNames)
		if t.Stale {
			sb.StaleCount++
		}
		sb.HasImplied = sb.HasImplied || t.IsImplied
		rows[t.TagID] = r
	}
	implied := s.impliedUnder(workTags)
	if mode == tagModeSource {
		sb.Sections = groupTagRowsBySource(fileID, workTags, rows, implied, ledger, taggerNames)
	} else {
		sb.Sections = groupTagRowsByCategory(fileID, workTags, rows, implied, impliedMode == impliedOwn)
	}
	return sb
}

// A tag several sources vouch for lists under each, so its xN marker goes.
func groupTagRowsBySource(fileID int64, workTags []models.WorkTag,
	rows map[int64]tagSidebarRow, implied map[int64][]int64,
	ledger map[int64][]tags.TagSource, taggerNames []string) []tagSidebarSection {

	byLabel := map[string][]models.WorkTag{}
	shared := map[string]int{}
	for _, t := range workTags {
		if t.IsImplied {
			continue
		}
		labels := ledger[t.TagID]
		if len(labels) == 0 {
			// The ledger backfill's rule, which the withdrawal SQL shares.
			fallback := cmp.Or(t.TaggerName, "user")
			byLabel[fallback] = append(byLabel[fallback], t)
			continue
		}
		for _, src := range labels {
			byLabel[src.Source] = append(byLabel[src.Source], t)
			if len(labels) > 1 {
				shared[src.Source]++
			}
		}
	}

	names := slices.SortedFunc(maps.Keys(byLabel), func(a, b string) int {
		if ra, rb := rankSource(a, taggerNames), rankSource(b, taggerNames); ra != rb {
			return cmp.Compare(ra, rb)
		}
		return strings.Compare(a, b)
	})

	out := make([]tagSidebarSection, 0, len(names))
	for _, name := range names {
		group := byLabel[name]
		sortForDisplay(group)
		section := tagSidebarSection{
			Name:         name,
			DeleteCount:  len(group),
			DeleteShared: shared[name],
		}
		for _, t := range group {
			row := rows[t.TagID]
			if row.MarkerKind == "sources" {
				row.Marker, row.MarkerKind = "", ""
			}
			row.RemoveURL = fmt.Sprintf("/images/%d/source-contribution?source=%s&tag=%d",
				fileID, url.QueryEscape(name), t.TagID)
			section.Rows = append(section.Rows, row)
			section.Rows = append(section.Rows, nestImplied(nil, t.TagID, 1, rows, implied, map[int64]bool{})...)
		}
		if section.DeleteCount > 0 {
			section.DeleteURL = fmt.Sprintf("/images/%d/source-contribution?source=%s", fileID, url.QueryEscape(name))
		}
		out = append(out, section)
	}
	if orphans := orphanedImplied(workTags, implied); len(orphans) > 0 {
		sortForDisplay(orphans)
		section := tagSidebarSection{Name: "implied"}
		for _, t := range orphans {
			row := rows[t.TagID]
			row.Orphaned = true
			section.Rows = append(section.Rows, row)
		}
		out = append(out, section)
	}
	return out
}

func rankSource(name string, taggerNames []string) int {
	switch {
	case name == "user":
		return 0
	case slices.Contains(taggerNames, name):
		return 2
	default:
		return 1
	}
}

func nameHint(name, aliases string) string {
	if aliases == "" {
		return name
	}
	return name + "\naliases: " + aliases
}

func rowSource(t models.WorkTag) string {
	switch {
	case t.IsImplied:
		return "implied"
	case t.IsAuto:
		return "auto"
	case t.TaggerName != "":
		return t.TaggerName
	default:
		return "user"
	}
}

func annotateTagRow(r *tagSidebarRow, sources []tags.TagSource, taggerNames []string) {
	r.MarkerHint = sourceHint(sources, r.TaggerName, r.Confidence)
	switch {
	case r.Stale:
		r.Marker, r.MarkerKind = "stale", "stale"
	case autoOnly(r.WorkTag, sources, taggerNames) && r.Confidence != nil:
		r.Marker, r.MarkerKind = strconv.Itoa(int(*r.Confidence*100))+"%", "conf"
	case len(sources) > 1:
		r.Marker, r.MarkerKind = "x"+strconv.Itoa(len(sources)), "sources"
	}
}

func autoOnly(t models.WorkTag, sources []tags.TagSource, taggerNames []string) bool {
	return t.IsAuto && !slices.ContainsFunc(sources, func(src tags.TagSource) bool { return !slices.Contains(taggerNames, src.Source) })
}

func sourceHint(sources []tags.TagSource, taggerName string, confidence *float64) string {
	lines := make([]string, 0, len(sources))
	for _, src := range sources {
		line := src.Source
		// Ledger dates are ISO, backfilled ones space-separated; keep the date.
		if i := strings.IndexAny(src.CreatedAt, "T "); i > 0 {
			line += "  " + src.CreatedAt[:i]
		}
		if confidence != nil && src.Source == taggerName {
			line += fmt.Sprintf("  %d%%", int(*confidence*100))
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// own lists each implied row in its own category, naming the parents that
// imply it, instead of nesting it under them.
func groupTagRowsByCategory(fileID int64, workTags []models.WorkTag,
	rows map[int64]tagSidebarRow, implied map[int64][]int64, own bool) []tagSidebarSection {

	tops := make([]models.WorkTag, 0, len(workTags))
	for _, t := range workTags {
		if !t.IsImplied {
			tops = append(tops, t)
		}
	}
	// Each parent lists its whole implied set, so a tag two parents imply
	// shows under both.
	subtrees := make(map[int64][]tagSidebarRow, len(tops))
	if own {
		justified := tags.JustifiedImplied(workTags, implied)
		parents := impliedParents(rows, implied)
		for _, t := range workTags {
			if t.IsImplied && justified[t.TagID] {
				r := rows[t.TagID]
				r.ImpliedBy = strings.Join(parents[t.TagID], ", ")
				r.NameHint += "\nimplied by " + r.ImpliedBy
				rows[t.TagID] = r
				tops = append(tops, t)
			}
		}
	} else {
		for _, t := range tops {
			subtrees[t.TagID] = nestImplied(nil, t.TagID, 1, rows, implied, map[int64]bool{})
		}
	}
	orphans := orphanedImplied(workTags, implied)
	orphaned := make(map[int64]bool, len(orphans))
	for _, t := range orphans {
		orphaned[t.TagID] = true
	}
	tops = append(tops, orphans...)
	sortForDisplay(tops)

	var out []tagSidebarSection
	for _, t := range tops {
		if len(out) == 0 || out[len(out)-1].Name != t.Category {
			out = append(out, tagSidebarSection{Name: t.Category, Color: t.Color})
		}
		section := &out[len(out)-1]
		row := rows[t.TagID]
		row.Orphaned = orphaned[t.TagID]
		section.Rows = append(section.Rows, row)
		section.Rows = append(section.Rows, subtrees[t.TagID]...)
		if !t.IsImplied {
			section.DeleteCount++
		}
	}
	for i := range out {
		if out[i].DeleteCount > 0 {
			out[i].DeleteURL = fmt.Sprintf("/images/%d/category-tags?cat=%s", fileID, url.QueryEscape(out[i].Name))
		}
	}
	return out
}

// Each grouping must list these, or the tag is on the image but not the page.
func orphanedImplied(workTags []models.WorkTag, implied map[int64][]int64) []models.WorkTag {
	justified := tags.JustifiedImplied(workTags, implied)
	var out []models.WorkTag
	for _, t := range workTags {
		if t.IsImplied && !justified[t.TagID] {
			out = append(out, t)
		}
	}
	return out
}

func impliedParents(rows map[int64]tagSidebarRow, implied map[int64][]int64) map[int64][]string {
	out := map[int64][]string{}
	for parentID, children := range implied {
		for _, childID := range children {
			out[childID] = append(out[childID], rows[parentID].TagName)
		}
	}
	for _, names := range out {
		sort.Slice(names, func(i, j int) bool { return gallery.NaturalLess(strings.ToLower(names[i]), strings.ToLower(names[j])) })
	}
	return out
}

func nestImplied(out []tagSidebarRow, parentID int64, depth int,
	rows map[int64]tagSidebarRow, implied map[int64][]int64, attached map[int64]bool) []tagSidebarRow {

	for _, childID := range implied[parentID] {
		if attached[childID] {
			continue
		}
		attached[childID] = true
		r := rows[childID]
		r.Depth = min(depth, maxTagDepth)
		r.NameHint += "\nimplied by " + rows[parentID].TagName
		out = append(out, r)
		out = nestImplied(out, childID, depth+1, rows, implied, attached)
	}
	return out
}

func sortForDisplay(list []models.WorkTag) {
	sort.SliceStable(list, func(i, j int) bool {
		if pi, pj := list[i].CategoryPosition, list[j].CategoryPosition; pi != pj {
			return pi < pj
		}
		if list[i].Category != list[j].Category {
			return list[i].Category < list[j].Category
		}
		return gallery.NaturalLess(strings.ToLower(list[i].TagName), strings.ToLower(list[j].TagName))
	})
}

func (s *Server) aliasNames(workTags []models.WorkTag) map[int64]string {
	ids := make([]int64, 0, len(workTags))
	for _, t := range workTags {
		if !t.IsImplied {
			ids = append(ids, t.TagID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	byCanonical, err := s.tagSvc().AliasesForTagIDs(ids)
	if err != nil {
		logx.Warnf("AliasesForTagIDs: %v", err)
		return nil
	}
	out := make(map[int64]string, len(byCanonical))
	for id, list := range byCanonical {
		names := make([]string, len(list))
		for i, a := range list {
			names[i] = a.Name
		}
		sort.Strings(names)
		out[id] = strings.Join(names, ", ")
	}
	return out
}

func (s *Server) impliedUnder(workTags []models.WorkTag) map[int64][]int64 {
	onImage := make(map[int64]bool, len(workTags))
	ids := make([]int64, 0, len(workTags))
	for _, t := range workTags {
		onImage[t.TagID] = t.IsImplied
		ids = append(ids, t.TagID)
	}
	edges, err := s.tagSvc().ImplicationsForParents(ids)
	if err != nil {
		logx.Warnf("ImplicationsForParents: %v", err)
		return nil
	}
	out := make(map[int64][]int64, len(edges))
	for parent, list := range edges {
		for _, im := range list {
			if isImplied, ok := onImage[im.ImpliedID]; ok && isImplied {
				out[parent] = append(out[parent], im.ImpliedID)
			}
		}
	}
	return out
}
