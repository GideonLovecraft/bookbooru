package ficbook

import (
	"strings"
	"testing"
)

const storyFixture = `<html><body><section class="chapter-info">
  <h1>Тени чужих окон</h1>
  <a itemprop="author" href="/authors/abc">Автор</a>
  <div class="ds-label ds-label-rating-NC-17">NC-17</div>
  <div class="ds-label ds-label-status-finished">Закончен</div>
  <div class="ds-label direction-slash direction">Слэш</div>
  <fanfic-cover src-original="https://assets.example/cover.webp"></fanfic-cover>
  <div><strong>Фэндом:</strong><div><a href="/fanfiction/foo">Фэндом</a></div></div>
  <div><strong>Фандом:</strong><div><a href="/fanfiction/bar">Ещё фэндом</a></div></div>
  <div><strong>Пэйринг и персонажи:</strong><div>
    <a class="pairing-link pairing-highlight" href="/pairings/ab">А/Б</a>
    <a class="pairing-link" href="/pairings/v">В</a>
  </div></div>
  <div><strong>Серия:</strong><div><a href="/series/x">Серия</a></div></div>
  <div><strong>Размер:</strong><div>163 страницы, 46 650 слов, 10 частей</div></div>
  <div class="tags"><a href="/tags/1">Ангст</a><a href="/tags/2">Hurt/Comfort</a></div>
  <div itemprop="description">Описание работы.</div>
  <ul class="list-of-fanfic-parts">
    <li class="part"><a href="/readfic/019e557e-a253-761c-be82-960dcbc3bf15/42025891#part_content"><h3>Часть 1</h3></a><span title="23 мая 2026 г., 18:55"></span></li>
    <li class="part"><a href="/readfic/019e557e-a253-761c-be82-960dcbc3bf15/42110596#part_content"><h3>Часть 2</h3></a></li>
  </ul>
</section>
<div id="content">Текст <script>bad()</script><p>глава</p></div>
</body></html>`

func TestParseStory(t *testing.T) {
	story, err := ParseStory("https://ficbook.net/readfic/019e557e-a253-761c-be82-960dcbc3bf15", []byte(storyFixture))
	if err != nil {
		t.Fatal(err)
	}
	if story.ID != "019e557e-a253-761c-be82-960dcbc3bf15" || story.Title != "Тени чужих окон" || story.Author != "Автор" {
		t.Fatalf("story=%+v", story)
	}
	if story.Rating != "NC-17" || story.Status != "complete" || len(story.Directions) != 1 || story.Directions[0] != "Слэш" {
		t.Fatalf("fields=%+v", story)
	}
	if len(story.Fandoms) != 2 || story.Fandoms[0] != "Фэндом" || story.Fandoms[1] != "Ещё фэндом" {
		t.Fatalf("fandoms=%v", story.Fandoms)
	}
	if len(story.Relationships) != 1 || story.Relationships[0] != "А/Б" || len(story.Characters) != 3 {
		t.Fatalf("chars=%v ships=%v", story.Characters, story.Relationships)
	}
	if story.Series != "Серия" || story.Words != 46650 || story.Pages != 163 || story.ChapterCount != 2 {
		t.Fatalf("size=%+v", story)
	}
	if len(story.Tags) != 2 || story.Tags[0] != "Ангст" || story.Tags[1] != "Hurt/Comfort" {
		t.Fatalf("tags=%v", story.Tags)
	}
	if story.Summary != "Описание работы." || story.CoverURL == "" || len(story.Chapters) != 2 {
		t.Fatalf("story=%+v", story)
	}
}

func TestParseChapter(t *testing.T) {
	html, err := ParseChapter([]byte(storyFixture))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "Текст") || !strings.Contains(html, "глава") || strings.Contains(html, "<script") {
		t.Fatalf("html=%q", html)
	}
}

func TestParseListing(t *testing.T) {
	page, err := ParseListing("https://ficbook.net/find?find=1&p=2", []byte(`<a href="/readfic/abc"><h3>Work</h3></a><a href="/readfic/def">Second</a><a href="/find?find=1&p=3">Следующая</a>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Works) != 2 || page.Works[0].Title != "Work" || page.Works[1].ID != "def" {
		t.Fatalf("page=%+v", page)
	}
	if page.NextURL != "https://ficbook.net/find?find=1&p=3" {
		t.Fatalf("next=%q", page.NextURL)
	}
}

func TestParseListingCardMetadata(t *testing.T) {
	body := `<article class="fanfic-inline js-fanfic-inline">
  <h3 class="fanfic-inline-title"><a class="visit-link" href="/readfic/11109067?source=premium">Blind date or the Fragile test of life</a></h3>
  <div class="fanfic-badges">
    <div class="ds-label direction-het direction">Гет</div>
    <div class="ds-label ds-label-rating-NC-21">NC-21</div>
    <div class="ds-label ds-label-status-in-progress">В процессе</div>
    <span class="js-like-count">116</span>
  </div>
  <dl class="fanfic-inline-info"><dt>Автор:</dt><dd><a class="word-break" href="/authors/5896973">Риэла</a></dd></dl>
  <dl class="fanfic-inline-info"><dt>Фэндом:</dt><dd><a href="/fanfiction/a">Ориджиналы</a><a href="/fanfiction/b">Ещё фэндом</a></dd></dl>
  <dl class="fanfic-inline-info"><dt>Размер:</dt><dd>планируется Макси, написано 128 страниц, 43 707 слов, 27 частей</dd></dl>
  <dl class="fanfic-inline-info"><dt>Дата обновления:</dt><dd>04.08.2024</dd></dl>
  <div class="fanfic-description"><div class="fanfic-description-text">Описание работы.</div></div>
  <div class="tags"><span class="font-bold mr-5">Метки:</span><a class="tag" href="/tags/1682">Hurt/Comfort</a><a class="tag tag-spoiler" href="/tags/439">Спойлер</a></div>
</article>`
	page, err := ParseListing("https://ficbook.net/search_fanfics?query=test", []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Works) != 1 {
		t.Fatalf("works=%+v", page.Works)
	}
	w := page.Works[0]
	if w.ID != "11109067" || w.Title != "Blind date or the Fragile test of life" || w.Author != "Риэла" || w.AuthorURL != "https://ficbook.net/authors/5896973" {
		t.Fatalf("identity=%+v", w)
	}
	if w.Rating != "NC-21" || w.Status != "in_progress" || w.Words != 43707 || w.Pages != 128 || w.ChapterCount != 27 || w.Likes != 116 {
		t.Fatalf("metadata=%+v", w)
	}
	if len(w.Fandoms) != 2 || len(w.Tags) != 2 || w.Summary != "Описание работы." || w.Updated != "04.08.2024" {
		t.Fatalf("listing metadata=%+v", w)
	}
}

func TestDownloadLinks(t *testing.T) {
	links := downloadLinks([]byte(`&quot;link&quot;:&quot;\/fanfic_download\/abc\/Flamingo.epub&quot;`))
	if links["epub"] != "https://ficbook.net/fanfic_download/abc/Flamingo.epub" {
		t.Fatalf("links=%v", links)
	}
}

func TestDownloadLinksDisabled(t *testing.T) {
	body := `<fanfic-download-button :can-download="false" :download-links="[{&quot;link&quot;:&quot;\/fanfic_download\/abc\/Flamingo.epub&quot;}]"></fanfic-download-button>`
	if links := downloadLinks([]byte(body)); len(links) != 0 {
		t.Fatalf("disabled download links=%v", links)
	}
}
