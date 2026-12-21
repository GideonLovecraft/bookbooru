package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bookbooru/internal/ao3"
	"bookbooru/internal/config"
	"bookbooru/internal/jobs"
	"bookbooru/internal/library"
	"bookbooru/internal/tags"
)

func TestAO3MetadataHelpers(t *testing.T) {
	if ao3RatingValue("Teen And Up Audiences") != "teen" || ao3RatingValue("Explicit") != "explicit" {
		t.Fatal("rating mapping")
	}
	if ao3LanguageCode("English") != "en" || ao3LanguageCode("Русский") != "ru" {
		t.Fatal("language mapping")
	}
	if ao3Year("2012-06-09") != "2012" || ao3Year("not a date") != "" {
		t.Fatal("year mapping")
	}
	if got := ao3DownloadName(12345, "Author Name", "Work Title"); got != "Author Name - Work Title - ao3_12345" {
		t.Fatalf("filename = %q", got)
	}
	tags := ao3WorkTags(ao3.Work{
		Fandoms: []string{"F"}, Warnings: []string{"W"}, Categories: []string{"Gen"},
		Relationships: []string{"R"}, Characters: []string{"C"}, Tags: []string{"T"},
	})
	if len(tags) != 6 || tags[0].Category != "fandom" || tags[4].Category != "character" || tags[5].Category != "general" {
		t.Fatalf("tags = %+v", tags)
	}
	if got := ao3BookCategory("Additional Tags"); got != "general" {
		t.Fatalf("Additional Tags category = %q", got)
	}
}

func TestAO3UsedTags(t *testing.T) {
	dir := t.TempDir()
	sidecar := `{"extra":{"ao3_id":123},"tags":[
		{"name":"Harry Potter","category":"character"},
		{"name":"Humor","category":"general"},
		{"name":"author:someone","category":"author"}
	]}`
	if err := os.WriteFile(filepath.Join(dir, "work.json"), []byte(sidecar), 0o600); err != nil {
		t.Fatal(err)
	}
	tags, err := ao3UsedTags(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 || tags[0] != "Harry Potter" || tags[1] != "Humor" {
		t.Fatalf("used tags = %v", tags)
	}
	if got := ao3BookCategory("Archive Warning"); got != "warning" {
		t.Fatalf("category = %q", got)
	}
}

func TestAO3TagStateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := &Server{cfg: &config.Config{Paths: config.PathsConfig{DataPath: dir}}}
	page := &ao3.TagPage{Name: "Harry Potter", Category: "Fandom", Parents: []string{"Books"}}
	want := ao3TagSyncState{
		InProgress: true,
		Gallery:    "default",
		WorkID:     7,
		Force:      true,
		Pages:      map[string]*ao3.TagPage{"harry potter": page},
		History: map[string]ao3WorkTagHistory{
			"7": {WorkID: 7, Total: 1, Downloaded: 1, Status: "complete"},
		},
	}
	if err := s.saveAO3TagState(want); err != nil {
		t.Fatal(err)
	}
	got := s.loadAO3TagState()
	if !got.InProgress || got.Gallery != "default" || got.WorkID != 7 || !got.Force || got.Pages["harry potter"] == nil || got.History["7"].Downloaded != 1 {
		t.Fatalf("state = %+v", got)
	}
	got.InProgress = false
	if err := s.saveAO3TagState(got); err != nil {
		t.Fatal(err)
	}
	if again := s.loadAO3TagState(); again.InProgress || again.Pages["harry potter"] == nil {
		t.Fatalf("reloaded state = %+v", again)
	}
	dropped, err := s.dropAO3TagCache()
	if err != nil {
		t.Fatal(err)
	}
	if dropped != 1 {
		t.Fatalf("dropped pages = %d", dropped)
	}
	afterDrop := s.loadAO3TagState()
	if len(afterDrop.Pages) != 0 || len(afterDrop.History) != 1 {
		t.Fatalf("cache drop state = %+v", afterDrop)
	}
	removed, err := s.clearAO3TagHistoryData()
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed history = %d", removed)
	}
	cleared := s.loadAO3TagState()
	if len(cleared.History) != 0 {
		t.Fatalf("history clear state = %+v", cleared)
	}
	if err := s.resumeAO3TagSync(nil); err == nil {
		t.Fatal("resume should require a paused tag sync")
	}
}

func TestAO3CacheOnlyPassAppliesWithoutNetwork(t *testing.T) {
	dir := t.TempDir()
	galleryDir := filepath.Join(dir, "gallery")
	if err := os.MkdirAll(galleryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cx, err := library.Open(config.Gallery{
		Name: "test", GalleryPath: galleryDir, DBPath: filepath.Join(dir, "library.db"), ThumbnailsPath: filepath.Join(dir, "thumbs"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cx.Close()
	s := &Server{cfg: &config.Config{Paths: config.PathsConfig{DataPath: filepath.Join(dir, "data")}}}
	state := ao3TagSyncState{Pages: map[string]*ao3.TagPage{
		"cached relationship": {Name: "Cached Relationship", Category: "Relationship", Parents: []string{"Char One"}},
		"char one":            {Name: "Char One", Category: "Character"},
	}}
	if err := s.applyCachedAO3TagPages(context.Background(), cx, []string{"Cached Relationship"}, &state); err != nil {
		t.Fatal(err)
	}
	rel, err := cx.TagSvc.FindTag("Cached Relationship", testAO3Category(t, cx, "relationship"))
	if err != nil || rel == nil {
		t.Fatalf("relationship = %+v, err = %v", rel, err)
	}
	char, err := cx.TagSvc.FindTag("Char One", testAO3Category(t, cx, "character"))
	if err != nil || char == nil {
		t.Fatalf("character = %+v, err = %v", char, err)
	}
	implied, err := cx.TagSvc.ImpliedBy(char.ID)
	if err != nil || len(implied) != 1 || implied[0].ParentID != rel.ID {
		t.Fatalf("implied = %+v, err = %v", implied, err)
	}
}

func TestAO3DownloadedWorksAndTagHistory(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.json", `{"title":"Work A","author":"Auth","extra":{"ao3_id":7},"tags":[
		{"name":"Fandom F","category":"fandom"},
		{"name":"Character A","category":"character"}]}`)
	write("b.json", `{"title":"Work A","extra":{"ao3_id":7},"tags":[
		{"name":"Character B","category":"character"}]}`)
	write("other.json", `{"title":"Local","tags":[{"name":"Fandom F","category":"fandom"}]}`)
	works, err := ao3DownloadedWorks(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(works) != 1 || works[0].ID != 7 || len(works[0].Tags) != 3 || works[0].Title != "Work A" || works[0].Author != "Auth" {
		t.Fatalf("works = %+v", works)
	}
	used, err := ao3UsedTags(dir)
	if err != nil || len(used) != 3 {
		t.Fatalf("used = %v, err = %v", used, err)
	}
	state := ao3TagSyncState{Pages: map[string]*ao3.TagPage{
		"fandom f":    {Name: "Fandom F"},
		"character b": {Name: "Character B"},
	}}
	h := ao3WorkTagHistoryFor(works[0], state, map[string]bool{"character b": true}, nil)
	if h.Total != 3 || h.Skipped != 1 || h.Downloaded != 1 || h.Failed != 1 || h.Status != "partial" {
		t.Fatalf("history = %+v", h)
	}
	if len(h.SkippedTags) != 1 || h.SkippedTags[0] != "Fandom F" || len(h.DownloadedTags) != 1 || h.DownloadedTags[0] != "Character B" {
		t.Fatalf("history tags = %+v", h)
	}
}

func TestDownloadHistoryPaginationAndHidden(t *testing.T) {
	now := time.Now()
	if _, _, pages, page := historyPage(0, 0); pages != 0 || page != 1 {
		t.Fatalf("empty pagination pages=%d page=%d", pages, page)
	}
	start, end, pages, page := historyPage(51, 9)
	if pages != 3 || page != 3 || start != 50 || end != 51 {
		t.Fatalf("pagination start=%d end=%d pages=%d page=%d", start, end, pages, page)
	}
	if !historyTimeHidden(map[string]time.Time{"a": now}, time.Time{}, "a", now.Add(-time.Second)) {
		t.Fatal("hidden entry should hide an older sidecar")
	}
	if historyTimeHidden(map[string]time.Time{"a": now}, time.Time{}, "a", now.Add(time.Second)) {
		t.Fatal("re-downloaded work should reappear")
	}
	if !historyTimeHidden(nil, now, "b", now.Add(-time.Second)) {
		t.Fatal("cleared history should hide older work")
	}
	if historyTimeHidden(nil, now, "b", now.Add(time.Second)) {
		t.Fatal("new download after clear should appear")
	}
	dir := t.TempDir()
	s := &Server{cfg: &config.Config{Paths: config.PathsConfig{DataPath: dir}}}
	st := downloadHistoryState{
		AO3Hidden:       map[string]time.Time{"7": now},
		AO3ClearedAt:    now,
		RanobeHidden:    map[string]time.Time{"u": now},
		RanobeClearedAt: now,
	}
	if err := s.saveDownloadHistoryState(st); err != nil {
		t.Fatal(err)
	}
	got := s.loadDownloadHistoryState()
	if got.AO3Hidden["7"].IsZero() || got.RanobeHidden["u"].IsZero() || got.AO3ClearedAt.IsZero() || got.RanobeClearedAt.IsZero() {
		t.Fatalf("history state = %+v", got)
	}
}

func TestRanobeDownloadedWorks(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("book.json", `{"title":"Book","author":"Auth","source":"https://ranobelib.me/ru/book/2--book",
		"work_uid":"uid-2","extra":{"ranobelib_id":2,"ranobelib_volume":"3","ranobelib_branch":"Branch"}}`)
	write("other.json", `{"title":"Other","tags":[]}`)
	works, err := ranobeDownloadedWorks(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(works) != 1 || works[0].Title != "Book" || works[0].Volume != "3" || works[0].Branch != "Branch" || works[0].Key != "uid-2" {
		t.Fatalf("works = %+v", works)
	}
}

func testAO3Category(t *testing.T, cx *library.Gallery, name string) int64 {
	t.Helper()
	if id, ok, err := tags.CategoryIDByName(cx.DB, name); err == nil && ok {
		return id
	}
	c, err := cx.TagSvc.CreateCategory(name, "#888888")
	if err != nil {
		t.Fatal(err)
	}
	return c.ID
}

func TestAO3TagSyncUsesSiteDefinitionsAndHistory(t *testing.T) {
	dir := t.TempDir()
	galleryDir := filepath.Join(dir, "gallery")
	dataDir := filepath.Join(dir, "data")
	if err := os.MkdirAll(galleryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sidecar := `{"title":"Work A","source":"https://archiveofourown.org/works/7","extra":{"ao3_id":7},"tags":[
		{"name":"Old Fandom","category":"fandom"},
		{"name":"Character A","category":"character"},
		{"name":"Old Merger","category":"fandom"}]}`
	if err := os.WriteFile(filepath.Join(galleryDir, "work.json"), []byte(sidecar), 0o600); err != nil {
		t.Fatal(err)
	}
	requests := 0
	ao3Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		switch r.URL.Path {
		case "/tags/Old Fandom":
			_, _ = w.Write([]byte(`<div class="tag home profile"><h2 class="heading">Old Fandom</h2>
				<p>This tag belongs to the Fandom Category.</p>
				<div class="synonym listbox group"><ul><li><a href="/tags/Fandom Alias">Fandom Alias</a></li><li><a href="/tags/Quoted">"Quoted" Alias</a></li></ul></div></div>`))
		case "/tags/Character A":
			_, _ = w.Write([]byte(`<div class="tag home profile"><h2 class="heading">Character A</h2>
				<p>This tag belongs to the Character Category.</p>
				<div class="parent listbox group"><ul><li><a href="/tags/Old Fandom">Old Fandom</a></li></ul></div></div>`))
		case "/tags/Old Merger":
			_, _ = w.Write([]byte(`<div class="tag home profile"><h2 class="heading">Old Merger</h2>
				<p>This tag belongs to the Fandom Category.</p>
				<div class="merger module"><a href="/tags/New Fandom">New Fandom</a></div></div>`))
		case "/tags/New Fandom":
			_, _ = w.Write([]byte(`<div class="tag home profile"><h2 class="heading">New Fandom</h2>
				<p>This tag belongs to the Fandom Category.</p></div>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ao3Srv.Close()

	cx, err := library.Open(config.Gallery{
		Name: "test", GalleryPath: galleryDir, DBPath: filepath.Join(dir, "library.db"), ThumbnailsPath: filepath.Join(dir, "thumbs"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cx.Close()
	fandomCat := testAO3Category(t, cx, "fandom")
	characterCat := testAO3Category(t, cx, "character")
	fandom, err := cx.TagSvc.GetOrCreateTagFrom("Old Fandom", fandomCat, "book")
	if err != nil {
		t.Fatal(err)
	}
	character, err := cx.TagSvc.GetOrCreateTagFrom("Character A", characterCat, "book")
	if err != nil {
		t.Fatal(err)
	}
	oldMerger, err := cx.TagSvc.GetOrCreateTagFrom("Old Merger", fandomCat, "book")
	if err != nil {
		t.Fatal(err)
	}
	fileRes, err := cx.DB.Write.Exec(
		`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, origin) VALUES ('sha-ao3', 'test.html', '', 'html', 1, 'test')`)
	if err != nil {
		t.Fatal(err)
	}
	fileID, _ := fileRes.LastInsertId()
	if err := cx.TagSvc.AddTagToImage(fileID, oldMerger.ID, false, nil); err != nil {
		t.Fatal(err)
	}
	for _, tag := range []int64{fandom.ID, character.ID} {
		if err := cx.TagSvc.AddTagToImage(fileID, tag, false, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := cx.DB.Write.Exec(`INSERT INTO book_metadata (file_id, title, source, extra)
		VALUES (?, 'Work A', 'https://archiveofourown.org/works/7',
		'{"ao3_id":7,"ao3_tags":["Old Fandom","Character A","Old Merger"]}')`, fileID); err != nil {
		t.Fatal(err)
	}
	if _, err := cx.TagSvc.SyncSourceTags(fileID, []int64{fandom.ID, character.ID, oldMerger.ID}, "ao3", false); err != nil {
		t.Fatal(err)
	}
	client := ao3.NewClient()
	client.BaseURL = ao3Srv.URL
	client.HTTP = ao3Srv.Client()
	client.Delay = 0
	s := &Server{
		cfg:  &config.Config{Paths: config.PathsConfig{DataPath: dataDir}},
		jobs: jobs.NewManager(),
		ao3:  client,
	}
	if err := s.runAO3TagSync(context.Background(), cx, 0, false); err != nil {
		t.Fatal(err)
	}
	if requests != 4 {
		t.Fatalf("requests = %d", requests)
	}
	fandomAfter, err := cx.TagSvc.GetTag(fandom.ID)
	if err != nil || fandomAfter.Origin != "ao3" || fandomAfter.ID != fandom.ID {
		t.Fatalf("fandom after = %+v, err = %v", fandomAfter, err)
	}
	characterAfter, err := cx.TagSvc.GetTag(character.ID)
	if err != nil || characterAfter.Origin != "ao3" || characterAfter.ID != character.ID {
		t.Fatalf("character after = %+v, err = %v", characterAfter, err)
	}
	var aliasID int64
	if err := cx.DB.Read.QueryRow(`SELECT id FROM tags WHERE name = ? AND category_id = ? AND is_alias = 1`,
		"fandom_alias", fandomCat).Scan(&aliasID); err != nil {
		t.Fatal(err)
	}
	alias, err := cx.TagSvc.GetTag(aliasID)
	if err != nil || !alias.IsAlias || alias.CanonicalTagID == nil || *alias.CanonicalTagID != fandom.ID {
		t.Fatalf("alias = %+v, err = %v", alias, err)
	}
	var quotedAliasID int64
	if err := cx.DB.Read.QueryRow(`SELECT id FROM tags WHERE name = ? AND category_id = ? AND is_alias = 1`,
		"quoted_alias", fandomCat).Scan(&quotedAliasID); err != nil {
		t.Fatal(err)
	}
	quotedAlias, err := cx.TagSvc.GetTag(quotedAliasID)
	if err != nil || !quotedAlias.IsAlias || quotedAlias.CanonicalTagID == nil || *quotedAlias.CanonicalTagID != fandom.ID {
		t.Fatalf("quoted alias = %+v, err = %v", quotedAlias, err)
	}
	implied, err := cx.TagSvc.ImpliedBy(fandom.ID)
	if err != nil || len(implied) != 0 {
		t.Fatalf("general-tag parent should not be crawled: implied = %+v, err = %v", implied, err)
	}
	newFandom, err := cx.TagSvc.FindTag("New Fandom", fandomCat)
	if err != nil || newFandom == nil || newFandom.Origin != "ao3" {
		t.Fatalf("new fandom = %+v, err = %v", newFandom, err)
	}
	oldMergerAfter, err := cx.TagSvc.GetTag(oldMerger.ID)
	if err != nil || !oldMergerAfter.IsAlias || oldMergerAfter.Origin != "ao3" || oldMergerAfter.CanonicalTagID == nil || *oldMergerAfter.CanonicalTagID != newFandom.ID {
		t.Fatalf("merged tag = %+v, err = %v", oldMergerAfter, err)
	}
	var kept int
	if err := cx.DB.Read.QueryRow(`SELECT COUNT(*) FROM work_tags WHERE file_id = ? AND tag_id IN (?, ?, ?)`,
		fileID, fandom.ID, character.ID, newFandom.ID).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if kept != 3 {
		t.Fatalf("work tags kept = %d, want the download tags plus the merged canonical", kept)
	}
	state := s.loadAO3TagState()
	h := state.History["7"]
	if h.Total != 3 || h.Downloaded != 3 || h.Skipped != 0 || h.Failed != 0 {
		t.Fatalf("history = %+v", h)
	}
	if len(h.AddedTags) != 3 {
		t.Fatalf("first-pass additions = %v", h.AddedTags)
	}
	rows := s.ao3HistoryRows(cx)
	if len(rows) != 1 || rows[0].Synced != 3 || rows[0].PendingCached != 0 || rows[0].PendingFetch != 0 {
		t.Fatalf("history readiness = %+v", rows)
	}
	if err := s.runAO3TagSync(context.Background(), cx, 7, false); err != nil {
		t.Fatal(err)
	}
	if requests != 4 {
		t.Fatalf("second pass refetched pages: requests = %d", requests)
	}
	h = s.loadAO3TagState().History["7"]
	if h.Downloaded != 0 || h.Skipped != 3 {
		t.Fatalf("second history = %+v", h)
	}
	if len(h.AddedTags) != 0 {
		t.Fatalf("second-pass additions = %v", h.AddedTags)
	}
	rows = s.ao3HistoryRows(cx)
	if len(rows) != 1 || rows[0].Synced != 0 || rows[0].Skipped != 3 {
		t.Fatalf("second-pass additions readiness = %+v", rows)
	}
	resumed := s.loadAO3TagState()
	resumed.InProgress = true
	resumed.BeforeReady = map[string]map[string]bool{"7": {
		"old fandom": false, "character a": false, "old merger": false,
	}}
	if err := s.saveAO3TagState(resumed); err != nil {
		t.Fatal(err)
	}
	if err := s.runAO3TagSync(context.Background(), cx, 7, false); err != nil {
		t.Fatal(err)
	}
	if requests != 4 {
		t.Fatalf("resumed pass refetched pages: requests = %d", requests)
	}
	h = s.loadAO3TagState().History["7"]
	if len(h.AddedTags) != 3 {
		t.Fatalf("resumed additions = %v", h.AddedTags)
	}
	rows = s.ao3HistoryRows(cx)
	if len(rows) != 1 || rows[0].Synced != 3 || rows[0].Skipped != 0 {
		t.Fatalf("resumed baseline readiness = %+v", rows)
	}
	if err := s.runAO3TagSync(context.Background(), cx, 7, true); err != nil {
		t.Fatal(err)
	}
	if requests != 8 {
		t.Fatalf("force pass refetched pages: requests = %d", requests)
	}
	h = s.loadAO3TagState().History["7"]
	if h.Downloaded != 3 || h.Skipped != 0 || h.Failed != 0 {
		t.Fatalf("forced history = %+v", h)
	}
	rows = s.ao3HistoryRows(cx)
	if len(rows) != 1 || rows[0].Synced != 0 || rows[0].Skipped != 3 || rows[0].PendingCached != 0 || rows[0].PendingFetch != 0 {
		t.Fatalf("forced readiness = %+v", rows)
	}
	if _, err := cx.DB.Write.Exec(`DELETE FROM tags WHERE name = ? AND category_id = ?`, "fandom_alias", fandomCat); err != nil {
		t.Fatal(err)
	}
	rows = s.ao3HistoryRows(cx)
	if len(rows) != 1 || rows[0].Synced != 0 || rows[0].Skipped != 2 || rows[0].PendingCached != 1 || rows[0].PendingFetch != 0 {
		t.Fatalf("missing alias readiness = %+v", rows)
	}
	if !strings.Contains(rows[0].PendingCachedReasons["Old Fandom"], "Fandom Alias") {
		t.Fatalf("missing alias reason = %+v", rows[0].PendingCachedReasons)
	}
	failedState := s.loadAO3TagState()
	failedHistory := failedState.History["7"]
	failedHistory.Failed = 1
	failedHistory.FailedTags = []string{"Old Fandom"}
	failedState.History["7"] = failedHistory
	if err := s.saveAO3TagState(failedState); err != nil {
		t.Fatal(err)
	}
	rows = s.ao3HistoryRows(cx)
	if len(rows) != 1 || rows[0].Skipped != 3 || len(rows[0].SkippedTags) != 2 ||
		len(rows[0].FailedTags) != 1 || rows[0].FailedTags[0] != "Old Fandom" {
		t.Fatalf("failed skip split = %+v", rows)
	}
}

func TestAO3TagSyncScopesDependenciesAndStreams(t *testing.T) {
	dir := t.TempDir()
	galleryDir := filepath.Join(dir, "gallery")
	dataDir := filepath.Join(dir, "data")
	if err := os.MkdirAll(galleryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sidecar := `{"title":"Work R","source":"https://archiveofourown.org/works/8","extra":{"ao3_id":8},"tags":[
		{"name":"A Rel","category":"relationship"},
		{"name":"Z Gen","category":"general"}]}`
	if err := os.WriteFile(filepath.Join(galleryDir, "work.json"), []byte(sidecar), 0o600); err != nil {
		t.Fatal(err)
	}
	tagPage := func(name, category string, parents, metas []string) string {
		var b strings.Builder
		fmt.Fprintf(&b, `<div class="tag home profile"><h2 class="heading">%s</h2><p>This tag belongs to the %s Category.</p>`, name, category)
		if len(parents) > 0 {
			b.WriteString(`<div class="parent listbox group"><ul>`)
			for _, parent := range parents {
				fmt.Fprintf(&b, `<li><a href="/tags/x">%s</a></li>`, parent)
			}
			b.WriteString(`</ul></div>`)
		}
		if len(metas) > 0 {
			b.WriteString(`<div class="meta listbox group"><ul>`)
			for _, meta := range metas {
				fmt.Fprintf(&b, `<li><a href="/tags/x">%s</a></li>`, meta)
			}
			b.WriteString(`</ul></div>`)
		}
		b.WriteString(`</div>`)
		return b.String()
	}
	var order []string
	ao3Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		order = append(order, r.URL.Path)
		switch r.URL.Path {
		case "/tags/A Rel":
			_, _ = w.Write([]byte(tagPage("A Rel", "Relationship", []string{"Char One", "Char Two"}, []string{"Meta M"})))
		case "/tags/Char One":
			_, _ = w.Write([]byte(tagPage("Char One", "Character", []string{"Fandom F"}, []string{"Meta M"})))
		case "/tags/Char Two":
			_, _ = w.Write([]byte(tagPage("Char Two", "Character", []string{"Fandom F"}, nil)))
		case "/tags/Z Gen":
			_, _ = w.Write([]byte(tagPage("Z Gen", "Freeform", []string{"Fandom F"}, []string{"Meta M"})))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ao3Srv.Close()

	cx, err := library.Open(config.Gallery{
		Name: "test", GalleryPath: galleryDir, DBPath: filepath.Join(dir, "library.db"), ThumbnailsPath: filepath.Join(dir, "thumbs"),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cx.Close()
	relCat := testAO3Category(t, cx, "relationship")
	rel, err := cx.TagSvc.GetOrCreateTagFrom("A Rel", relCat, "ao3")
	if err != nil {
		t.Fatal(err)
	}
	gen, err := cx.TagSvc.GetOrCreateTagFrom("Z Gen", cx.GeneralCategoryID, "ao3")
	if err != nil {
		t.Fatal(err)
	}
	fileRes, err := cx.DB.Write.Exec(`INSERT INTO files (sha256, canonical_path, folder_path, file_type, file_size, origin)
		VALUES ('sha-ao3-scope', 'test.html', '', 'html', 1, 'test')`)
	if err != nil {
		t.Fatal(err)
	}
	fileID, _ := fileRes.LastInsertId()
	if _, err := cx.DB.Write.Exec(`INSERT INTO book_metadata (file_id, title, source, extra)
		VALUES (?, 'Work R', 'https://archiveofourown.org/works/8',
		'{"ao3_id":8,"ao3_tags":["A Rel","Z Gen"]}')`, fileID); err != nil {
		t.Fatal(err)
	}
	if _, err := cx.TagSvc.SyncSourceTags(fileID, []int64{rel.ID, gen.ID}, "ao3", false); err != nil {
		t.Fatal(err)
	}
	client := ao3.NewClient()
	client.BaseURL = ao3Srv.URL
	client.HTTP = ao3Srv.Client()
	client.Delay = 0
	s := &Server{
		cfg:  &config.Config{Paths: config.PathsConfig{DataPath: dataDir}},
		jobs: jobs.NewManager(),
		ao3:  client,
	}
	if err := s.runAO3TagSync(context.Background(), cx, 8, false); err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{"/tags/A Rel", "/tags/Char One", "/tags/Char Two", "/tags/Z Gen"}
	if strings.Join(order, "|") != strings.Join(wantOrder, "|") {
		t.Fatalf("fetch order = %v, want %v", order, wantOrder)
	}
	var extra int
	if err := cx.DB.Read.QueryRow(`SELECT COUNT(*) FROM tags WHERE name IN (?, ?)`, "fandom_f", "meta_m").Scan(&extra); err != nil {
		t.Fatal(err)
	}
	if extra != 0 {
		t.Fatalf("general-tag parents were crawled: %d extra tags", extra)
	}
	relCat = testAO3Category(t, cx, "relationship")
	characterCat := testAO3Category(t, cx, "character")
	rel, err = cx.TagSvc.FindTag("A Rel", relCat)
	if err != nil || rel == nil {
		t.Fatalf("relationship tag = %+v, err = %v", rel, err)
	}
	charOne, err := cx.TagSvc.FindTag("Char One", characterCat)
	if err != nil || charOne == nil {
		t.Fatalf("Char One = %+v, err = %v", charOne, err)
	}
	var relEdges int
	if err := cx.DB.Read.QueryRow(`SELECT COUNT(*) FROM tag_implications WHERE parent_tag_id = ?`, rel.ID).Scan(&relEdges); err != nil {
		t.Fatal(err)
	}
	if relEdges != 2 {
		t.Fatalf("relationship implications = %d, want 2", relEdges)
	}
	implied, err := cx.TagSvc.ImpliedBy(charOne.ID)
	if err != nil || len(implied) != 1 || implied[0].ParentID != rel.ID {
		t.Fatalf("Char One implications = %+v, err = %v", implied, err)
	}
	h := s.loadAO3TagState().History["8"]
	if h.Total != 2 || h.Downloaded != 2 || h.Skipped != 0 || h.Failed != 0 {
		t.Fatalf("history = %+v", h)
	}
	if len(h.AddedTags) != 2 {
		t.Fatalf("additions = %v", h.AddedTags)
	}
	rows := s.ao3HistoryRows(cx)
	if len(rows) != 1 || rows[0].Synced != 2 || rows[0].PendingCached != 0 || rows[0].PendingFetch != 0 {
		t.Fatalf("readiness = %+v", rows)
	}

	order = nil
	if err := s.runAO3TagSync(context.Background(), cx, 8, true); err != nil {
		t.Fatal(err)
	}
	if strings.Join(order, "|") != strings.Join(wantOrder, "|") {
		t.Fatalf("force fetch order = %v, want %v", order, wantOrder)
	}
	liveState := s.loadAO3TagState()
	liveState.InProgress = true
	liveState.BeforeReady = map[string]map[string]bool{"8": {"a rel": false, "z gen": false}}
	liveState.History["8"] = ao3WorkTagHistory{WorkID: 8, Title: "Work R", Total: 2}
	if err := s.saveAO3TagState(liveState); err != nil {
		t.Fatal(err)
	}
	rows = s.ao3HistoryRows(cx)
	if len(rows) != 1 || rows[0].Synced != 2 || rows[0].Skipped != 0 {
		t.Fatalf("live additions readiness = %+v", rows)
	}
}

func TestAO3ChapterUpdateCheck(t *testing.T) {
	if ao3ChapterCount("4/6") != 4 || ao3ChapterCount("12/12") != 12 || ao3ChapterCount("?") != 0 {
		t.Fatal("chapter count parsing")
	}
	old := ao3Existing{Chapters: "1/1"}
	if !ao3ShouldSkip([]ao3Existing{old}, "1/1") {
		t.Fatal("same chapter count should skip")
	}
	if ao3ShouldSkip([]ao3Existing{old}, "2/2") {
		t.Fatal("more chapters should queue an update")
	}
	if ao3ShouldSkip(nil, "1/1") {
		t.Fatal("new work should not be skipped")
	}
	// Existing rows with unknown chapters are allowed through so the work page
	// can decide, rather than being treated as up to date.
	if ao3ShouldSkip([]ao3Existing{{Chapters: ""}}, "2/2") {
		t.Fatal("unknown existing chapters should be checked")
	}
}

func TestAO3QueueMatches(t *testing.T) {
	current := downloadRequest{Source: "ao3", AO3ID: 123, Format: "html"}
	cases := []struct {
		name   string
		req    downloadRequest
		id     int64
		format string
		want   bool
	}{
		{"same work and format", current, 123, "html", true},
		{"auto request matches", current, 123, "auto", true},
		{"different format", current, 123, "epub", false},
		{"different work", current, 124, "html", false},
		{"different source", downloadRequest{Source: "ranobelib", AO3ID: 123, Format: "html"}, 123, "html", false},
		{"running auto matches explicit format", downloadRequest{Source: "ao3", AO3ID: 123, Format: "auto"}, 123, "html", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ao3QueueMatches(tc.req, tc.id, tc.format); got != tc.want {
				t.Fatalf("ao3QueueMatches = %v, want %v", got, tc.want)
			}
		})
	}
}
