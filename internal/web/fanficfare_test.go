package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bookbooru/internal/config"
)

func TestMapFanficFareMetadataPreservesListsAndCategories(t *testing.T) {
	sep := fanficFareListSep
	meta := map[string]any{
		"title": "A Test Story", "storyId": "42", "site": "archiveofourown.org", "siteabbrev": "ao3",
		"storyUrl": "https://example.test/works/42", "author": "First Author" + sep + "Second Author",
		"fandoms": "Fandom One" + sep + "Fandom, With Comma", "characters": "Alice" + sep + "Bob",
		"ships": "Alice/Bob", "freeformtags": "Fluff" + sep + "Friends to Lovers",
		"warnings": "No Archive Warnings Apply", "genre": "Romance", "ao3categories": "F/M",
		"description": "<p>Summary</p>", "language": "English", "langcode": "en",
		"datePublished": "2025-01-02", "dateUpdated": "2025-03-04",
		"status": "Completed", "rating": "Teen And Up Audiences",
		"numWords": "12,345", "numChapters": "7", "series": "Test Series [2]",
		"kudos": "99", "zchapters": []any{map[string]any{"title": "One"}},
	}
	got, err := mapFanficFareMetadata(meta, "epub", "4.63.0", "logs/test.log")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "A Test Story" || got.Author != "First Author, Second Author" || got.Words != 12345 {
		t.Fatalf("basic metadata = %#v", got)
	}
	if got.Series != "Test Series" || got.SeriesIndex != "2" || got.Status != "complete" || got.Rating != "teen" {
		t.Fatalf("series/status/rating = %q/%q/%q/%q", got.Series, got.SeriesIndex, got.Status, got.Rating)
	}
	want := map[string]string{
		"fandom:Fandom One": "fandom", "fandom:Fandom, With Comma": "fandom", "character:Alice": "character",
		"relationship:Alice/Bob": "relationship", "general:Fluff": "general", "genre:Romance": "genre",
		"ao3_category:F/M": "ao3_category", "warning:No Archive Warnings Apply": "warning",
	}
	for _, tag := range got.Tags {
		if cat, ok := want[tag.Category+":"+tag.Name]; ok {
			if cat != tag.Category {
				t.Fatalf("tag %q category = %q", tag.Name, tag.Category)
			}
			delete(want, tag.Category+":"+tag.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing mapped tags: %v; got %#v", want, got.Tags)
	}
	if got.Extra["fanficfare_id"] != "42" || got.Extra["fanficfare_site"] != "archiveofourown.org" {
		t.Fatalf("identity extra = %#v", got.Extra)
	}
	raw, ok := got.Extra["fanficfare_metadata"].(map[string]any)
	if !ok || raw["title"] != "A Test Story" {
		t.Fatalf("raw metadata missing: %#v", got.Extra["fanficfare_metadata"])
	}
	if _, exists := raw["zchapters"]; exists {
		t.Fatal("chapter inventory should not be duplicated into Extra")
	}
	if got.Summary != "<p>Summary</p>" || got.Source != "https://example.test/works/42" {
		t.Fatalf("summary/source lost")
	}
}

func TestNormalizeFanficFareRange(t *testing.T) {
	begin, end, err := normalizeFanficFareRange(" 3 ", "18")
	if err != nil || begin != "3" || end != "18" {
		t.Fatalf("range = %q..%q err=%v", begin, end, err)
	}
	if begin, end, err = normalizeFanficFareRange("", "5"); err != nil || begin != "" || end != "5" {
		t.Fatalf("open start = %q..%q err=%v", begin, end, err)
	}
	for _, pair := range [][2]string{{"0", "5"}, {"9", "2"}, {"a", "3"}, {"1", "x"}} {
		if _, _, err := normalizeFanficFareRange(pair[0], pair[1]); err == nil {
			t.Fatalf("range %v should be rejected", pair)
		}
	}
}

func TestNormalizeFanficFareCookieFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "cookies.txt")
	if err := os.WriteFile(file, []byte("# Netscape HTTP Cookie File\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := normalizeFanficFareCookieFile(file)
	if err != nil || got != file {
		t.Fatalf("cookies path = %q err=%v", got, err)
	}
	if _, err := normalizeFanficFareCookieFile(dir); err == nil {
		t.Fatal("directory should not be accepted as cookie file")
	}
	if _, err := normalizeFanficFareCookieFile(filepath.Join(dir, "missing.txt")); err == nil {
		t.Fatal("missing cookie file should be rejected")
	}
}

func TestParseFanficFareListURLs(t *testing.T) {
	urls, name, desc, err := parseFanficFareListURLs([]byte(`{"name":"A Series","desc":"Things","urllist":["https://example.test/1","https://example.test/1","https://example.test/2"]}`))
	if err != nil || len(urls) != 2 || urls[0] != "https://example.test/1" || name != "A Series" || desc != "Things" {
		t.Fatalf("list urls=%v name=%q desc=%q err=%v", urls, name, desc, err)
	}
}

func TestFanficFareFormatsAreBookbooruIngestible(t *testing.T) {
	for _, format := range []string{"epub", "html", "mobi"} {
		if !fanficFareValidFormat(format) {
			t.Fatalf("%s should be supported", format)
		}
	}
	for _, format := range []string{"txt", "pdf", "azw3", ""} {
		if fanficFareValidFormat(format) {
			t.Fatalf("%s should not be offered", format)
		}
	}
	if strings.Join(fanficFareFormats, ",") != "epub,html,mobi" {
		t.Fatalf("formats = %v", fanficFareFormats)
	}
}

func TestMapFanficFareMetadataAcceptsLosslessLists(t *testing.T) {
	meta := map[string]any{
		"title": "Lossless", "storyId": "90", "site": "www.fanfiction.net", "siteabbrev": "ffn",
		"author": []any{"One", "Two"}, "genre": []any{"Adventure", "Romance"},
		"characters": []any{"Hero"}, "ships": []any{"Hero/Heroine"},
		"fandoms": []any{"A Fandom"}, "warnings": []any{"None"},
		"tags": []any{"Tag With, Comma", "Second Tag"}, "numChapters": "2",
		"zchapters": []any{map[string]any{"title": "1"}, map[string]any{"title": "2"}},
	}
	got, err := mapFanficFareMetadata(meta, "epub", "4.63.0", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Author != "One, Two" || got.Chapters != "2" {
		t.Fatalf("author/chapters = %q/%q", got.Author, got.Chapters)
	}
	want := map[string]string{
		"fandom:A Fandom": "fandom", "genre:Adventure": "genre", "genre:Romance": "genre",
		"character:Hero": "character", "relationship:Hero/Heroine": "relationship",
		"warning:None": "warning", "general:Tag With, Comma": "general", "general:Second Tag": "general",
	}
	for _, tag := range got.Tags {
		if _, ok := want[tag.Category+":"+tag.Name]; ok {
			delete(want, tag.Category+":"+tag.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing lossless tags: %v; got %#v", want, got.Tags)
	}
	raw := got.Extra["fanficfare_metadata"].(map[string]any)
	if authors, ok := raw["author"].([]any); !ok || len(authors) != 2 {
		t.Fatalf("raw author is not a list: %#v", raw["author"])
	}
}

func TestFanficFareFailureHintForFFNForbidden(t *testing.T) {
	hint := fanficFareFailureHint("HTTP Error in FFF '403 Client Error: Forbidden'", "https://www.fanfiction.net/s/5904185/1/Emperor")
	if !strings.Contains(hint, "Cloudflare") || !strings.Contains(hint, "browser relay") {
		t.Fatalf("hint = %q", hint)
	}
	if fanficFareFailureHint("HTTP 500", "https://example.test/story") != "" {
		t.Fatal("unrelated error should not get an FFN hint")
	}
}

func TestFanficFareFFNHost(t *testing.T) {
	for _, host := range []string{"fanfiction.net", "www.fanfiction.net", "m.fanfiction.net", "WWW.FANFICTION.NET."} {
		if !fanficFareIsFFNHost(host) {
			t.Fatalf("%q should be recognized as FFN", host)
		}
	}
	if fanficFareIsFFNHost("example.test") {
		t.Fatal("wrong host classified as FFN")
	}
}

func TestMaterializeFanficFareNativeSessionCookies(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "ffn"), 0o700); err != nil {
		t.Fatal(err)
	}
	session := `{"cookie":"cf_clearance=abc; __cf_bm=def","user_agent":"Matching Browser UA"}`
	if err := os.WriteFile(filepath.Join(dir, "ffn", "session.json"), []byte(session), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &Server{cfg: &config.Config{Paths: config.PathsConfig{DataPath: dir}}}
	staging := t.TempDir()
	path, ua, label, err := s.materializeFanficFareSessionCookies(staging, "https://www.fanfiction.net/s/5904185/1/Emperor")
	if err != nil || path == "" || ua != "Matching Browser UA" || label != "FFN" {
		t.Fatalf("session -> path=%q ua=%q label=%q err=%v", path, ua, label, err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.Contains(text, "# Netscape HTTP Cookie File") || !strings.Contains(text, "cf_clearance\tabc") || !strings.Contains(text, "__cf_bm\tdef") {
		t.Fatalf("cookies file = %q", text)
	}
	if path, _, _, _ := s.materializeFanficFareSessionCookies(staging, "https://example.test/story"); path != "" {
		t.Fatal("unknown site should not get a native session")
	}
}
