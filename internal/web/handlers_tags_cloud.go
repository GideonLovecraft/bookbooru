package web

import (
	"context"
	"database/sql"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"bookbooru/internal/db"
	"bookbooru/internal/models"
)

var tagCloudContentCategories = []string{"general", "fandom", "genre", "character", "relationship"}
var tagCloudMetadataCategories = []string{"author", "series", "year", "language", "status", "booktype", "rating"}

const (
	tagCloudMinTags = 1
	tagCloudMaxTags = 1000
)

type tagCloudState struct {
	Selected       map[string]bool
	CategoriesMode string
	Limit          int
	Colour         string
	Placement      string
	Angle          string
	Font           string
	TextSize       int
	Spread         int
	Gap            int
}

type tagCloudLink struct {
	Label  string
	URL    template.URL
	Active bool
	Colour string
	Title  string
}

type tagCloudTag struct {
	ID            int64
	Name          string
	CategoryName  string
	CategoryColor string
	UsageCount    int
	Tier          int
}

type tagsCloudData struct {
	baseData
	Categories     []tagCloudLink
	Presets        []tagCloudLink
	Placements     []tagCloudLink
	Colours        []tagCloudLink
	Angles         []tagCloudLink
	Tags           []tagCloudTag
	CategoriesMode string
	Limit          int
	Colour         string
	Placement      string
	Angle          string
	Font           string
	TextSize       int
	Spread         int
	Gap            int
	MatchingCount  int64
	MatchingUses   int64
	ShownCount     int
}

func tagCloudParams(q url.Values, cats []models.TagCategory) tagCloudState {
	s := tagCloudState{
		Selected:  map[string]bool{},
		Limit:     100,
		Colour:    "category",
		Placement: "popularity",
		Angle:     "random",
		Font:      "random",
		TextSize:  100,
		Spread:    70,
		Gap:       0,
	}

	available := make(map[string]bool, len(cats))
	for _, c := range cats {
		available[c.Name] = true
	}
	raw := q.Get("categories")
	if !q.Has("categories") {
		raw = "content"
	}
	s.CategoriesMode = raw
	switch raw {
	case "content":
		for _, name := range tagCloudContentCategories {
			if available[name] {
				s.Selected[name] = true
			}
		}
	case "all":
		for _, c := range cats {
			s.Selected[c.Name] = true
		}
	case "metadata":
		for _, name := range tagCloudMetadataCategories {
			if available[name] {
				s.Selected[name] = true
			}
		}
	default:
		for _, name := range strings.Split(raw, ",") {
			name = strings.TrimSpace(name)
			if available[name] {
				s.Selected[name] = true
			}
		}
	}

	switch {
	case s.sameSelection(tagCloudContentCategories):
		s.CategoriesMode = "content"
	case s.sameSelection(tagCloudMetadataCategories):
		s.CategoriesMode = "metadata"
	case s.allSelected(cats):
		s.CategoriesMode = "all"
	default:
		s.CategoriesMode = s.explicitCategories(cats)
	}
	if n, err := strconv.Atoi(strings.TrimSpace(q.Get("limit"))); err == nil {
		s.Limit = max(tagCloudMinTags, min(n, tagCloudMaxTags))
	}
	if n, err := strconv.Atoi(strings.TrimSpace(q.Get("spread"))); err == nil {
		s.Spread = max(0, min(n, 100))
	}
	if n, err := strconv.Atoi(strings.TrimSpace(q.Get("size"))); err == nil {
		s.TextSize = max(40, min(n, 140))
	}
	if n, err := strconv.Atoi(strings.TrimSpace(q.Get("gap"))); err == nil {
		s.Gap = max(0, min(n, 32))
	}
	if q.Get("colour") == "mono" {
		s.Colour = "mono"
	}
	if q.Get("placement") == "random" {
		s.Placement = "random"
	}
	switch q.Get("angle") {
	case "horizontal", "hv25", "hv50":
		s.Angle = q.Get("angle")
	case "cross":
		s.Angle = "hv50"
	case "random":
		s.Angle = "random"
	}
	switch f := q.Get("font"); f {
	case "ui", "serif", "quill", "hand", "gothic", "greengoth", "ruslan", "random",
		"marck", "impact", "arialblack", "trebuchet", "verdana", "tahoma", "comic", "courier",
		"palatino", "cambria", "constantia", "segoepr", "segoesc", "gabriola",
		"bahnschrift", "candara", "corbel", "segoeui":
		s.Font = f
	}
	return s
}

func (s tagCloudState) explicitCategories(cats []models.TagCategory) string {
	var names []string
	for _, c := range cats {
		if s.Selected[c.Name] {
			names = append(names, c.Name)
		}
	}
	return strings.Join(names, ",")
}

func (s tagCloudState) href(override ...string) template.URL {
	v := url.Values{}
	v.Set("categories", s.CategoriesMode)
	v.Set("limit", strconv.Itoa(s.Limit))
	v.Set("colour", s.Colour)
	v.Set("placement", s.Placement)
	v.Set("angle", s.Angle)
	v.Set("font", s.Font)
	v.Set("size", strconv.Itoa(s.TextSize))
	v.Set("spread", strconv.Itoa(s.Spread))
	v.Set("gap", strconv.Itoa(s.Gap))
	for i := 0; i+1 < len(override); i += 2 {
		v.Set(override[i], override[i+1])
	}
	return template.URL("/tag-cloud?" + v.Encode())
}

func (s tagCloudState) sameSelection(b []string) bool {
	if len(s.Selected) != len(b) {
		return false
	}
	for _, name := range b {
		if !s.Selected[name] {
			return false
		}
	}
	return true
}

func (s tagCloudState) allSelected(cats []models.TagCategory) bool {
	if len(cats) == 0 {
		return false
	}
	for _, c := range cats {
		if !s.Selected[c.Name] {
			return false
		}
	}
	return true
}

func tagCloudChoices(q url.Values, cats []models.TagCategory) (tagCloudState, tagsCloudData) {
	state := tagCloudParams(q, cats)
	data := tagsCloudData{
		CategoriesMode: state.CategoriesMode,
		Limit:          state.Limit,
		Colour:         state.Colour,
		Placement:      state.Placement,
		Angle:          state.Angle,
		Font:           state.Font,
		TextSize:       state.TextSize,
		Spread:         state.Spread,
		Gap:            state.Gap,
	}
	for _, c := range cats {
		next := state
		next.Selected = make(map[string]bool, len(state.Selected)+1)
		for k, v := range state.Selected {
			next.Selected[k] = v
		}
		next.Selected[c.Name] = !next.Selected[c.Name]
		next.CategoriesMode = next.explicitCategories(cats)
		data.Categories = append(data.Categories, tagCloudLink{
			Label:  c.Name,
			URL:    next.href(),
			Active: state.Selected[c.Name],
			Colour: c.Color,
		})
	}
	presets := []struct{ label, value, title string }{
		{"Content", "content", "General, fandom, genre, character and relationship tags"},
		{"All tags", "all", "Every tag category"},
		{"Book metadata", "metadata", "Author, series, year, language, status, booktype and rating"},
	}
	for _, p := range presets {
		data.Presets = append(data.Presets, tagCloudLink{
			Label: p.label, URL: state.href("categories", p.value), Active: state.CategoriesMode == p.value, Title: p.title,
		})
	}
	for _, v := range []struct{ label, value, title string }{
		{"Popularity", "popularity", "Most popular tags sit in the centre"},
		{"Random", "random", "Shuffle positions regardless of popularity"},
	} {
		data.Placements = append(data.Placements, tagCloudLink{
			Label: v.label, URL: state.href("placement", v.value), Active: state.Placement == v.value, Title: v.title,
		})
	}
	for _, v := range []struct{ label, value string }{{"Category", "category"}, {"Mono", "mono"}} {
		data.Colours = append(data.Colours, tagCloudLink{
			Label: v.label, URL: state.href("colour", v.value), Active: state.Colour == v.value,
		})
	}
	for _, v := range []struct{ label, value, title string }{
		{"H", "horizontal", "Horizontal"},
		{"HV25", "hv25", "Horizontal + vertical 25%"},
		{"HV50", "hv50", "Horizontal + vertical 50%"},
		{"ANGLE", "random", "Any angle"},
	} {
		data.Angles = append(data.Angles, tagCloudLink{
			Label: v.label, URL: state.href("angle", v.value), Active: state.Angle == v.value, Title: v.title,
		})
	}
	return state, data
}

func cloudTier(usage, low, high int) int {
	if high <= low {
		return 4
	}
	// Log usage compresses the long tail; discrete tiers keep the result
	// designed instead of a continuum of accidental font sizes.
	scale := (math.Log1p(float64(usage)) - math.Log1p(float64(low))) /
		(math.Log1p(float64(high)) - math.Log1p(float64(low)))
	tier := 1 + int(math.Round((1-scale)*5))
	if tier < 1 {
		tier = 1
	} else if tier > 6 {
		tier = 6
	}
	return tier
}

func loadTagCloud(ctx context.Context, database *db.DB, cats []models.TagCategory, selected map[string]bool, limit int) ([]tagCloudTag, int64, int64, error) {
	var ids []any
	byID := make(map[int64]models.TagCategory, len(cats))
	for _, c := range cats {
		if selected[c.Name] {
			ids = append(ids, c.ID)
			byID[c.ID] = c
		}
	}
	if len(ids) == 0 {
		return nil, 0, 0, nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	where := "t.usage_count > 0 AND t.is_alias = 0 AND t.rejected = 0 AND t.category_id IN (" + marks + ")"
	var count, uses int64
	if err := database.Read.QueryRowContext(ctx,
		"SELECT COUNT(*), COALESCE(SUM(t.usage_count), 0) FROM tags t WHERE "+where, ids...,
	).Scan(&count, &uses); err != nil {
		return nil, 0, 0, err
	}
	rows, err := db.QueryAllContext(ctx, database.Read, func(rows *sql.Rows) (tagCloudTag, error) {
		var t tagCloudTag
		var catID int64
		err := rows.Scan(&t.ID, &t.Name, &catID, &t.UsageCount)
		if err == nil {
			c := byID[catID]
			t.CategoryName, t.CategoryColor = c.Name, c.Color
		}
		return t, err
	}, `SELECT t.id, t.name, t.category_id, t.usage_count
	    FROM tags t
	    WHERE `+where+`
	    ORDER BY t.usage_count DESC, t.name COLLATE NOCASE ASC, t.id ASC LIMIT ?`,
		append(ids, limit)...)
	if err != nil {
		return nil, 0, 0, err
	}
	low, high := 0, 0
	if len(rows) > 0 {
		low, high = rows[0].UsageCount, rows[0].UsageCount
		for _, t := range rows {
			if t.UsageCount < low {
				low = t.UsageCount
			}
			if t.UsageCount > high {
				high = t.UsageCount
			}
		}
	}
	for i := range rows {
		rows[i].Tier = cloudTier(rows[i].UsageCount, low, high)
	}
	return rows, count, uses, nil
}

func (s *Server) tagCloudHandler(w http.ResponseWriter, r *http.Request) {
	cats, err := s.tagSvc().ListCategories()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	state, data := tagCloudChoices(r.URL.Query(), cats)
	data.baseData = s.base(r, "tag-cloud", "Tag cloud - "+s.booruName())
	tags, count, uses, err := loadTagCloud(r.Context(), s.db(), cats, state.Selected, state.Limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data.Tags, data.MatchingCount, data.MatchingUses, data.ShownCount = tags, count, uses, len(tags)
	s.renderTemplate(w, "tags_cloud.html", data)
}
