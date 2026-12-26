package web

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"bookbooru/internal/config"
	"bookbooru/internal/library"
	"bookbooru/internal/models"
)

func cloudTestCategories() []models.TagCategory {
	names := []string{
		"general", "character", "author", "meta", "rating", "year", "series",
		"language", "status", "booktype", "genre", "fandom", "relationship",
	}
	cats := make([]models.TagCategory, 0, len(names))
	for i, name := range names {
		cats = append(cats, models.TagCategory{ID: int64(i + 1), Name: name, Color: "#888888"})
	}
	return cats
}

func TestTagCloudParamsDefaultsAndMalformedValues(t *testing.T) {
	cats := cloudTestCategories()
	s := tagCloudParams(url.Values{}, cats)
	if s.CategoriesMode != "content" || s.Limit != 100 || s.Colour != "category" ||
		s.Placement != "popularity" || s.Angle != "random" || s.Font != "random" ||
		s.TextSize != 100 || s.Spread != 70 || s.Gap != 0 {
		t.Fatalf("defaults = %+v", s)
	}
	for _, name := range tagCloudContentCategories {
		if !s.Selected[name] {
			t.Errorf("default does not select %q", name)
		}
	}
	if s.Selected["author"] || s.Selected["meta"] {
		t.Errorf("default selects metadata: %+v", s.Selected)
	}

	q := url.Values{
		"limit": {"lots"}, "size": {"huge"}, "spread": {"wide"}, "gap": {"999"}, "colour": {"bogus"},
		"placement": {"bogus"}, "angle": {"bogus"}, "font": {"bogus"},
	}
	s = tagCloudParams(q, cats)
	if s.Limit != 100 || s.TextSize != 100 || s.Spread != 70 || s.Gap != 32 || s.Colour != "category" ||
		s.Placement != "popularity" || s.Angle != "random" || s.Font != "random" {
		t.Fatalf("bad values were not normalized: %+v", s)
	}
	clamped := tagCloudParams(url.Values{"limit": {"9999"}, "size": {"999"}, "spread": {"-5"}, "gap": {"-3"}}, cats)
	if clamped.Limit != tagCloudMaxTags || clamped.TextSize != 140 || clamped.Spread != 0 || clamped.Gap != 0 {
		t.Fatalf("ranges were not clamped: %+v", clamped)
	}
	if old := tagCloudParams(url.Values{"colour": {"accent"}}, cats); old.Colour != "category" {
		t.Fatalf("old accent mode = %q, want category", old.Colour)
	}
}

func TestTagCloudKeepsExpandedFontChoices(t *testing.T) {
	cats := cloudTestCategories()
	for _, font := range []string{
		"ui", "serif", "quill", "hand", "gothic", "greengoth", "ruslan", "random",
		"marck", "impact", "arialblack", "trebuchet", "verdana", "tahoma", "comic", "courier",
		"palatino", "cambria", "constantia", "segoepr", "segoesc", "gabriola",
		"bahnschrift", "candara", "corbel", "segoeui",
	} {
		if got := tagCloudParams(url.Values{"font": {font}}, cats).Font; got != font {
			t.Fatalf("font %q fell back to %q", font, got)
		}
	}
}

func TestTagCloudParamsCategories(t *testing.T) {
	cats := cloudTestCategories()
	s := tagCloudParams(url.Values{"categories": {"general,author"}}, cats)
	if s.CategoriesMode != "general,author" || len(s.Selected) != 2 || !s.Selected["general"] || !s.Selected["author"] {
		t.Fatalf("explicit categories = %+v mode=%q", s.Selected, s.CategoriesMode)
	}

	all := tagCloudParams(url.Values{"categories": {"all"}}, cats)
	if all.CategoriesMode != "all" || len(all.Selected) != len(cats) {
		t.Fatalf("all = %q selected=%v", all.CategoriesMode, all.Selected)
	}
	meta := tagCloudParams(url.Values{"categories": {"metadata"}}, cats)
	if meta.CategoriesMode != "metadata" || !meta.Selected["author"] || meta.Selected["general"] {
		t.Fatalf("metadata = %+v", meta)
	}
	none := tagCloudParams(url.Values{"categories": {""}}, cats)
	if none.CategoriesMode != "" || len(none.Selected) != 0 {
		t.Fatalf("empty selection = %q %v", none.CategoriesMode, none.Selected)
	}
	// A full explicit list is stored in its canonical preset form.
	explicitContent := strings.Join(tagCloudContentCategories, ",")
	content := tagCloudParams(url.Values{"categories": {explicitContent}}, cats)
	if content.CategoriesMode != "content" {
		t.Fatalf("explicit content mode = %q", content.CategoriesMode)
	}
}

func TestTagCloudChoiceLinksKeepStateAndToggle(t *testing.T) {
	cats := cloudTestCategories()
	q := url.Values{
		"categories": {"general,author"}, "limit": {"237"}, "colour": {"mono"},
		"placement": {"random"}, "angle": {"hv25"}, "font": {"hand"},
		"size": {"135"}, "spread": {"35"}, "gap": {"12"},
	}
	state, data := tagCloudChoices(q, cats)
	if data.Limit != 237 || data.Colour != "mono" || data.Placement != "random" ||
		data.Angle != "hv25" || data.Font != "hand" || data.TextSize != 135 || data.Spread != 35 || data.Gap != 12 {
		t.Fatalf("data state = %+v", data)
	}
	for _, group := range []struct {
		name, active string
		count        int
		links        []tagCloudLink
	}{
		{"placement", "Random", 2, data.Placements},
		{"colour", "Mono", 2, data.Colours},
		{"angles", "HV25", 4, data.Angles},
	} {
		if len(group.links) != group.count || !slices.ContainsFunc(group.links, func(l tagCloudLink) bool {
			return l.Active && l.Label == group.active
		}) {
			t.Fatalf("%s toggles = %+v", group.name, group.links)
		}
	}
	var angleLabels []string
	for _, angle := range data.Angles {
		angleLabels = append(angleLabels, angle.Label)
	}
	if got, want := strings.Join(angleLabels, "|"), "H|HV25|HV50|ANGLE"; got != want {
		t.Fatalf("angle labels = %q, want %q", got, want)
	}
	var general, author tagCloudLink
	for _, c := range data.Categories {
		switch c.Label {
		case "general":
			general = c
		case "author":
			author = c
		}
	}
	if !general.Active || !author.Active {
		t.Fatalf("selected chips not active: general=%v author=%v", general.Active, author.Active)
	}
	if general.Colour == "" || author.Colour == "" {
		t.Fatal("category chip lost its colour")
	}
	u, err := url.Parse(string(general.URL))
	if err != nil {
		t.Fatal(err)
	}
	if u.Path != "/tag-cloud" || u.Query().Has("view") {
		t.Fatalf("cloud link is not standalone: %s", u.String())
	}
	if got := u.Query().Get("categories"); got != "author" {
		t.Fatalf("toggle general categories=%q", got)
	}
	query := u.Query()
	if query.Get("limit") != "237" || query.Get("colour") != "mono" ||
		query.Get("placement") != "random" || query.Get("angle") != "hv25" || query.Get("font") != "hand" ||
		query.Get("size") != "135" || query.Get("spread") != "35" || query.Get("gap") != "12" {
		t.Fatalf("toggle lost state: %s", u.String())
	}
	if query.Has("layout") || query.Has("random_top") {
		t.Fatalf("retired options should be gone: %s", u.String())
	}
	if query.Has("counts") {
		t.Fatalf("counts should be gone: %s", u.String())
	}
	if state.CategoriesMode != "general,author" {
		t.Fatalf("unexpected mode %q", state.CategoriesMode)
	}
}

func TestTagCloudTiersAreDiscreteAndMonotonic(t *testing.T) {
	if got := cloudTier(5, 5, 5); got != 4 {
		t.Fatalf("equal counts tier = %d", got)
	}
	last := 0
	for _, usage := range []int{1000, 500, 100, 20, 5, 1} {
		got := cloudTier(usage, 1, 1000)
		if got < 1 || got > 6 || got < last {
			t.Fatalf("tier(%d)=%d, previous=%d", usage, got, last)
		}
		last = got
	}
	if cloudTier(1000, 1, 1000) != 1 || cloudTier(1, 1, 1000) != 6 {
		t.Fatalf("end tiers: high=%d low=%d", cloudTier(1000, 1, 1000), cloudTier(1, 1, 1000))
	}
}

func TestLoadTagCloudFiltersRanksAndLimits(t *testing.T) {
	dir := t.TempDir()
	galleryDir := filepath.Join(dir, "gallery")
	if err := os.MkdirAll(galleryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cx, err := library.Open(config.Gallery{
		Name: "test", GalleryPath: galleryDir,
		DBPath: filepath.Join(dir, "library.db"), ThumbnailsPath: filepath.Join(dir, "thumbs"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cx.Close()
	cats, err := cx.TagSvc.ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		name, category  string
		usage           int
		alias, rejected bool
	}{
		{"epic", "general", 50, false, false},
		{"aardvark", "general", 20, false, false},
		{"someone", "author", 20, false, false},
		{"rare", "general", 1, false, false},
		{"alias-but-popular", "general", 999, true, false},
		{"rejected-but-popular", "general", 999, false, true},
		{"unused", "general", 0, false, false},
		{"other-category", "meta", 999, false, false},
	} {
		if _, err := cx.DB.Write.Exec(`INSERT INTO tags (name, category_id, usage_count, is_alias, rejected)
			VALUES (?, (SELECT id FROM tag_categories WHERE name = ?), ?, ?, ?)`,
			row.name, row.category, row.usage, row.alias, row.rejected); err != nil {
			t.Fatalf("insert %s: %v", row.name, err)
		}
	}
	selected := map[string]bool{"general": true, "author": true}
	got, count, uses, err := loadTagCloud(context.Background(), cx.DB, cats, selected, 100)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tag := range got {
		names = append(names, tag.Name)
	}
	want := []string{"epic", "aardvark", "someone", "rare"}
	if !slices.Equal(names, want) {
		t.Fatalf("tags = %v, want %v", names, want)
	}
	if count != 4 || uses != 91 {
		t.Fatalf("totals = count %d uses %d, want 4 / 91", count, uses)
	}
	if got[0].CategoryName != "general" || got[2].CategoryName != "author" {
		t.Fatalf("categories not attached: %+v", got)
	}
	if got[0].Tier != 1 || got[len(got)-1].Tier != 6 {
		t.Fatalf("tier endpoints = %+v", got)
	}

	got, count, uses, err = loadTagCloud(context.Background(), cx.DB, cats, selected, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "epic" || got[1].Name != "aardvark" {
		t.Fatalf("limited tags = %+v", got)
	}
	if count != 4 || uses != 91 {
		t.Fatalf("limited totals = %d / %d", count, uses)
	}

	got, count, uses, err = loadTagCloud(context.Background(), cx.DB, cats, map[string]bool{}, 100)
	if err != nil || len(got) != 0 || count != 0 || uses != 0 {
		t.Fatalf("empty selection = %v / %d / %d / %v", got, count, uses, err)
	}
}
