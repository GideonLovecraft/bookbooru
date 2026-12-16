package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bookbooru/internal/book"
)

func TestAO3CurrentBookTagsCountsSourceTags(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, id int64, tags []book.Tag) {
		t.Helper()
		meta := book.Metadata{
			WorkUID: name, Title: name,
			Source: "https://archiveofourown.org/works/" + name,
			Extra:  map[string]any{"ao3_id": id, "ao3_format": "html"},
			Tags:   tags,
		}
		raw, err := json.Marshal(meta)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".json"), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("one", 1, []book.Tag{{Name: "Humor", Category: "general"}, {Name: "Harry Potter", Category: "character"}})
	write("two", 2, []book.Tag{{Name: "humor", Category: "general"}, {Name: "Gen", Category: "ao3_category"}})

	tags, works := ao3CurrentBookTags(dir)
	if works != 2 {
		t.Fatalf("works = %d, tags = %+v", works, tags)
	}
	got := map[string]int{}
	for _, tag := range tags {
		got[strings.ToLower(tag.Name)] = tag.Count
	}
	if got["humor"] != 2 || got["harry potter"] != 1 || got["gen"] != 1 {
		t.Fatalf("tags = %+v", got)
	}
	if tags[0].Count != 2 || !strings.EqualFold(tags[0].Name, "Humor") {
		t.Fatalf("most-used tag first = %+v", tags)
	}
}
