package web

import (
	"reflect"
	"testing"
)

func TestDownloadScopeRuns(t *testing.T) {
	cases := []struct {
		name  string
		scope downloadScope
		total int
		want  []chapterRun
	}{
		{"all", downloadScope{}, 7, []chapterRun{{1, 7}}},
		{"from only", downloadScope{Start: 4}, 7, []chapterRun{{4, 7}}},
		{"to only", downloadScope{End: 3}, 7, []chapterRun{{1, 3}}},
		{"range", downloadScope{Start: 3, End: 5}, 7, []chapterRun{{3, 5}}},
		{"split all", downloadScope{SplitEvery: 3}, 7, []chapterRun{{1, 3}, {4, 6}, {7, 7}}},
		{"range split", downloadScope{Start: 2, End: 8, SplitEvery: 3}, 10, []chapterRun{{2, 4}, {5, 7}, {8, 8}}},
		{"from split", downloadScope{Start: 6, SplitEvery: 2}, 9, []chapterRun{{6, 7}, {8, 9}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.scope.runs(tc.total)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
	if _, err := (downloadScope{Start: 9}).runs(7); err == nil {
		t.Fatal("expected start past end to fail")
	}
}

func TestChapterCountTotal(t *testing.T) {
	for raw, want := range map[string]int{"7": 7, "3/10": 10, "1,234": 1234, "2/1,000": 1000} {
		if got := chapterCountTotal(raw); got != want {
			t.Errorf("%q = %d, want %d", raw, got, want)
		}
	}
}

func TestParseAO3HTMLChapters(t *testing.T) {
	raw := []byte(`<html><body><div id="chapters" class="userstuff"><h2 class="toc-heading">One</h2><div class="userstuff"><p>First body</p></div></div><div id="chapters" class="userstuff"><div class="meta group"><h2 class="heading">Two</h2></div><div class="userstuff"><p>Second body</p></div></div></body></html>`)
	chapters, err := parseAO3HTMLChapters(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(chapters) != 2 || chapters[0].Title != "One" || chapters[1].Title != "Two" {
		t.Fatalf("unexpected chapters: %#v", chapters)
	}
	if chapters[0].HTML == "" || chapters[1].HTML == "" {
		t.Fatal("chapter bodies were not extracted")
	}
}
