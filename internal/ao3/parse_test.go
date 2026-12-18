package ao3

import (
	"strings"
	"testing"
)

const searchFixture = `<!doctype html><html><body><div id="main" class="works-index region">
<h2 class="heading">Search Results</h2>
<h3 class="heading">1,269 Found</h3>
<ol class="index group">
<li id="work_429134" class="work-429134 blurb group work">
  <div class="header module">
    <h4 class="heading"><a href="/works/429134">Difference of Opinion</a> by <a rel="author" href="/users/cywsaphyre/pseuds/cywsaphyre">cywsaphyre</a></h4>
    <h5 class="fandoms heading"><a class="tag" href="/tags/Harry%20Potter%20-%20J*d*K*d*%20Rowling/works">Harry Potter - J.K. Rowling</a></h5>
    <ul class="required-tags">
      <li><a href="#"><span class="rating"><span class="text">Teen And Up Audiences</span></span></a></li>
      <li><a href="#"><span class="warnings"><span class="text">No Archive Warnings Apply</span></span></a></li>
      <li><a href="#"><span class="category"><span class="text">Gen</span></span></a></li>
      <li><a href="#"><span class="iswip"><span class="text">Complete Work</span></span></a></li>
    </ul>
    <p class="datetime">09 Jun 2012</p>
  </div>
  <ul class="tags commas">
    <li class="warnings"><strong><a class="tag" href="#">No Archive Warnings Apply</a></strong></li>
    <li class="relationships"><a class="tag" href="#">Harry Potter/Other</a></li>
    <li class="characters"><a class="tag" href="#">Harry Potter</a></li>
    <li class="freeforms"><a class="tag" href="#">Humor</a></li>
  </ul>
  <blockquote class="userstuff summary"><p>Things get explosive when Harry breaks the bad news.</p></blockquote>
  <ul class="series"><li>Part 3 of <a href="/series/20586">Finding Home</a></li></ul>
  <dl class="stats">
    <dt class="language">Language:</dt><dd class="language">English</dd>
    <dt class="words">Words:</dt><dd class="words">5,019</dd>
    <dt class="chapters">Chapters:</dt><dd class="chapters">1/1</dd>
    <dt class="comments">Comments:</dt><dd class="comments"><a href="#">8</a></dd>
    <dt class="kudos">Kudos:</dt><dd class="kudos"><a href="#">2,238</a></dd>
    <dt class="bookmarks">Bookmarks:</dt><dd class="bookmarks"><a href="#">113</a></dd>
    <dt class="hits">Hits:</dt><dd class="hits">37,945</dd>
  </dl>
</li>
</ol>
<ol class="pagination"><li><a href="?page=2&amp;work_search%5Bfandom_names%5D=Harry+Potter">Next →</a></li></ol>
</div></body></html>`

const workFixture = `<!doctype html><html><body><div id="main" class="works-show region">
<ul class="work navigation actions">
  <li class="download"><button class="hidden">Download</button><ul class="expandable secondary">
    <li><a href="/downloads/429134/Work.epub?updated_at=1">EPUB</a></li>
    <li><a href="/downloads/429134/Work.html?updated_at=1">HTML</a></li>
    <li><a href="/downloads/429134/Work.pdf?updated_at=1">PDF</a></li>
  </ul></li>
</ul>
<div class="wrapper"><dl class="work meta group">
  <dt class="rating tags">Rating:</dt><dd class="rating tags"><ul class="commas"><li><a class="tag">Teen And Up Audiences</a></li></ul></dd>
  <dt class="warning tags">Archive Warning:</dt><dd class="warning tags"><ul class="commas"><li><a class="tag">No Archive Warnings Apply</a></li></ul></dd>
  <dt class="category tags">Category:</dt><dd class="category tags"><ul class="commas"><li><a class="tag">Gen</a></li></ul></dd>
  <dt class="fandom tags">Fandom:</dt><dd class="fandom tags"><ul class="commas"><li><a class="tag">Harry Potter - J.K. Rowling</a></li></ul></dd>
  <dt class="character tags">Characters:</dt><dd class="character tags"><ul class="commas"><li><a class="tag">Harry Potter</a></li></ul></dd>
  <dt class="freeform tags">Additional Tags:</dt><dd class="freeform tags"><ul class="commas"><li><a class="tag">Humor</a></li></ul></dd>
  <dt class="language">Language:</dt><dd class="language">English</dd>
  <dt class="series">Series:</dt><dd class="series"><span class="series"><span class="position">Part 3 of <a href="/series/20586">Finding Home</a></span></span></dd>
  <dt class="stats">Stats:</dt><dd class="stats"><dl class="stats">
    <dt class="published">Published:</dt><dd class="published">2012-06-09</dd>
    <dt class="words">Words:</dt><dd class="words">5,019</dd>
    <dt class="chapters">Chapters:</dt><dd class="chapters">1/1</dd>
    <dt class="kudos">Kudos:</dt><dd class="kudos">2,238</dd>
    <dt class="hits">Hits:</dt><dd class="hits">37,945</dd>
  </dl></dd>
</dl></div>
<div id="workskin"><div class="preface group">
  <h2 class="title heading">Difference of Opinion</h2>
  <h3 class="byline heading"><a rel="author" href="/users/cywsaphyre">cywsaphyre</a></h3>
  <div class="summary module"><h3>Summary:</h3><blockquote><p>Things get explosive.</p></blockquote></div>
</div></div>
</div></body></html>`

func TestParseSearch(t *testing.T) {
	page, err := ParseSearch("https://archiveofourown.org/works/search?work_search%5Bfandom_names%5D=Harry+Potter", []byte(searchFixture))
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 1269 || page.Page != 1 {
		t.Fatalf("total=%d page=%d", page.Total, page.Page)
	}
	if page.NextURL != "https://archiveofourown.org/works/search?page=2&work_search%5Bfandom_names%5D=Harry+Potter" {
		t.Fatalf("next=%q", page.NextURL)
	}
	if len(page.Works) != 1 {
		t.Fatalf("works=%d", len(page.Works))
	}
	w := page.Works[0]
	if w.ID != 429134 || w.Title != "Difference of Opinion" {
		t.Fatalf("work=%+v", w)
	}
	if len(w.Authors) != 1 || w.Authors[0] != "cywsaphyre" {
		t.Fatalf("authors=%v", w.Authors)
	}
	if len(w.Fandoms) != 1 || w.Fandoms[0] != "Harry Potter - J.K. Rowling" {
		t.Fatalf("fandoms=%v", w.Fandoms)
	}
	if w.Rating != "Teen And Up Audiences" || len(w.Categories) != 1 || w.Categories[0] != "Gen" {
		t.Fatalf("rating=%q categories=%v", w.Rating, w.Categories)
	}
	if len(w.Warnings) != 1 || len(w.Relationships) != 1 || len(w.Characters) != 1 || len(w.Tags) != 1 {
		t.Fatalf("tags=%v %v %v %v", w.Warnings, w.Relationships, w.Characters, w.Tags)
	}
	if !w.Complete || w.Words != 5019 || w.Chapters != "1/1" || w.Comments != 8 || w.Kudos != 2238 || w.Bookmarks != 113 || w.Hits != 37945 {
		t.Fatalf("stats=%+v", w)
	}
	if w.Summary != "Things get explosive when Harry breaks the bad news." {
		t.Fatalf("summary=%q", w.Summary)
	}
	if len(w.Series) != 1 || w.Series[0].Title != "Finding Home" || w.Series[0].Index != "3" {
		t.Fatalf("series=%+v", w.Series)
	}
	if w.Series[0].URL != "https://archiveofourown.org/series/20586" {
		t.Fatalf("series URL=%q", w.Series[0].URL)
	}
	if w.Updated != "09 Jun 2012" || w.Language != "English" {
		t.Fatalf("date=%q language=%q", w.Updated, w.Language)
	}
}

func TestParseWorkPage(t *testing.T) {
	page, err := ParseWorkPage("https://archiveofourown.org/works/429134", []byte(workFixture))
	if err != nil {
		t.Fatal(err)
	}
	w := page.Work
	if w.ID != 429134 || w.Title != "Difference of Opinion" {
		t.Fatalf("work=%+v", w)
	}
	if len(w.Authors) != 1 || w.Authors[0] != "cywsaphyre" {
		t.Fatalf("authors=%v", w.Authors)
	}
	if w.Rating != "Teen And Up Audiences" || len(w.Fandoms) != 1 || len(w.Tags) != 1 {
		t.Fatalf("meta=%+v", w)
	}
	if w.Summary != "Things get explosive." || w.Words != 5019 || w.Chapters != "1/1" || w.Kudos != 2238 {
		t.Fatalf("work=%+v", w)
	}
	if w.Published != "2012-06-09" || w.Language != "English" {
		t.Fatalf("published=%q language=%q", w.Published, w.Language)
	}
	if len(w.Series) != 1 || w.Series[0].Title != "Finding Home" || w.Series[0].Index != "3" {
		t.Fatalf("series=%+v", w.Series)
	}
	if w.Series[0].URL != "https://archiveofourown.org/series/20586" {
		t.Fatalf("series URL=%q", w.Series[0].URL)
	}
	for _, format := range []string{"epub", "html", "pdf"} {
		if !strings.HasSuffix(page.Links[format], "/downloads/429134/Work."+format+"?updated_at=1") {
			t.Fatalf("%s link=%q", format, page.Links[format])
		}
	}
}

func TestParseLockedAndProceed(t *testing.T) {
	if _, err := ParseWorkPage("https://archiveofourown.org/works/1", []byte(`<div id="main" class="sessions-new system session"></div>`)); err != ErrLoginRequired {
		t.Fatalf("locked err=%v", err)
	}
	body := []byte(`<p class="caution">Adults only</p><a href="/works/1?view_adult=true">Yes, Continue</a>`)
	if got := adultProceedURL(body, "https://archiveofourown.org/works/1"); got != "https://archiveofourown.org/works/1?view_adult=true" {
		t.Fatalf("proceed=%q", got)
	}
}

func TestAdultProceedFallbacks(t *testing.T) {
	const base = "https://archiveofourown.org/works/1"
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "localized label but view_adult link",
			body: `<p class="caution notice">This work could have adult content.</p>
				<ul class="actions"><li><a href="/works/1?view_adult=true">Продолжить</a></li></ul>`,
			want: base + "?view_adult=true",
		},
		{
			name: "caution without an anchor",
			body: `<div class="caution">This work could have adult content.</div>`,
			want: base + "?view_adult=true",
		},
		{
			name: "no caution text",
			body: `<h2 class="title">Work</h2>`,
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := adultProceedURL([]byte(tc.body), base); got != tc.want {
				t.Fatalf("proceed=%q, want %q", got, tc.want)
			}
		})
	}
}

func TestWorkIDFromURL(t *testing.T) {
	if WorkIDFromURL("https://archiveofourown.org/works/429134") != 429134 {
		t.Fatal("work link id")
	}
	if WorkIDFromURL("https://archiveofourown.org/works/search?work_search%5Bquery%5D=x") != 0 {
		t.Fatal("search URL must not be treated as a work")
	}
}

func TestParseSearchWithoutBlurbs(t *testing.T) {
	page, err := ParseSearch("https://archiveofourown.org/users/someone/bookmarks", []byte(`
		<ol class="index group">
			<li><a href="/works/123">A bookmarked work</a></li>
			<li><a href="/works/123/comments">Comments</a></li>
		</ol>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Works) != 1 || page.Works[0].ID != 123 || page.Works[0].Title != "A bookmarked work" {
		t.Fatalf("works=%+v", page.Works)
	}
}
