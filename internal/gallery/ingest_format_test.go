package gallery

import (
	"testing"

	"bookbooru/internal/book"
)

func TestAppendFormatTag(t *testing.T) {
	tags := appendFormatTag(nil, "fb2")
	if len(tags) != 1 || tags[0].Name != "fb2" || tags[0].Category != "booktype" {
		t.Fatalf("appendFormatTag(nil) = %#v", tags)
	}
	again := appendFormatTag(tags, "FB2")
	if len(again) != 1 {
		t.Fatalf("appendFormatTag duplicated the tag: %#v", again)
	}
	other := appendFormatTag([]book.Tag{{Name: "novel", Category: "booktype"}}, "fb2")
	if len(other) != 2 {
		t.Fatalf("appendFormatTag should keep other booktype tags: %#v", other)
	}
}
