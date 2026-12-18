package ffn

import (
	"strings"
	"testing"
)

const listingFixture = `<div id="content_wrapper">
<div class="z-list">
  <a class="stitle" href="/s/12345/1/Test-Story"><img src="x"><b>Test Story</b></a>
  <a href="/u/42/Author">Author Name</a>
  <div class="xgray">Rated: Fiction T - English - Adventure/Romance - Chapters: 10 - Words: 12,345 - Updated: 01-02-24</div>
</div>
</div>
<a href="/search/?keywords=x&p=2">Next →</a>`

const storyFixture = `<html><head><link rel="canonical" href="//www.fanfiction.net/s/12345/1/Test-Story"></head><body>
<div id="profile_top">
  <b class="xcontrast_txt">Test Story</b>
  <a href="/u/42/Author">Author Name</a>
  <div style="margin-top:2px">A summary.</div>
  <img class="cimage" data-original="https://img.example/cover.jpg">
  <span class="xgray xcontrast_txt">Rated: Fiction T - English - Adventure/Romance - [Sasuke U., Naruto U.] Kakashi H. - Chapters: 2 - Words: 12,345 - Reviews: 50 - Favs: 100 - Follows: 20 - Updated: 01-02-24 - Published: 01-01-23 - id: 12345 - Status: Complete</span>
  <a href="https://www.fictionratings.com/rating">Fiction T</a>
</div>
<div id="pre_story_links"><a class="xcontrast_txt">Books</a><a class="xcontrast_txt">Harry Potter</a></div>
<select name="chapter"><option value="1">Chapter One</option><option value="2">Chapter Two</option></select>
<div id="storytext"><p>Hello <a onclick="bad()" href="javascript:bad()">there</a>.</p><div class="google-auto-placed">ad</div><script>bad()</script></div>
</body></html>`

func TestParseListing(t *testing.T) {
	page, err := ParseListing("https://www.fanfiction.net/search/?keywords=x", []byte(listingFixture))
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Works) != 1 || page.NextURL == "" {
		t.Fatalf("page=%+v", page)
	}
	w := page.Works[0]
	if w.ID != 12345 || w.Title != "Test Story" || w.Author != "Author Name" || w.ChapterCount != 10 || w.Words != 12345 {
		t.Fatalf("work=%+v", w)
	}
	if w.URL != "https://www.fanfiction.net/s/12345/1/" {
		t.Fatalf("url=%q", w.URL)
	}
}

func TestParseStory(t *testing.T) {
	w, err := ParseStory("https://www.fanfiction.net/s/12345/1/Test-Story", []byte(storyFixture))
	if err != nil {
		t.Fatal(err)
	}
	if w.ID != 12345 || w.Title != "Test Story" || w.Author != "Author Name" {
		t.Fatalf("story=%+v", w)
	}
	if w.Summary != "A summary." || w.CoverURL != "https://img.example/cover.jpg" || w.Rating != "T" {
		t.Fatalf("story fields=%+v", w)
	}
	if len(w.Fandoms) != 1 || w.Fandoms[0] != "Harry Potter" {
		t.Fatalf("fandoms=%v", w.Fandoms)
	}
	if len(w.Genres) != 2 || w.Genres[0] != "Adventure" || w.Genres[1] != "Romance" {
		t.Fatalf("genres=%v", w.Genres)
	}
	if len(w.Relationships) != 1 || w.Relationships[0] != "Sasuke U./Naruto U." || len(w.Characters) != 1 || w.Characters[0] != "Kakashi H." {
		t.Fatalf("chars=%v ships=%v", w.Characters, w.Relationships)
	}
	if w.Words != 12345 || w.Reviews != 50 || w.Favs != 100 || w.Follows != 20 || w.Status != "complete" {
		t.Fatalf("stats=%+v", w)
	}
	if len(w.Chapters) != 2 || w.Chapters[1].URL != "https://www.fanfiction.net/s/12345/2/" || w.Chapters[1].Title != "Chapter Two" {
		t.Fatalf("chapters=%+v", w.Chapters)
	}
}

func TestParseChapter(t *testing.T) {
	html, err := ParseChapter([]byte(storyFixture))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "<p>Hello") || !strings.Contains(html, "there") {
		t.Fatalf("html=%q", html)
	}
	if strings.Contains(strings.ToLower(html), "javascript:") || strings.Contains(html, "onclick") || strings.Contains(html, "google-auto-placed") || strings.Contains(html, "<script") {
		t.Fatalf("active content remains=%q", html)
	}
}
