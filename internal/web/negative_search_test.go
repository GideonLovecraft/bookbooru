package web

import (
	"testing"

	"bookbooru/internal/config"
)

func TestCombinedSearchQuery(t *testing.T) {
	s := &Server{cfg: &config.Config{UI: config.UIConfig{NegativeSearch: true}}}
	if got := s.combinedSearchQuery("fandom:one OR fandom:two", "character:foo -general:bar"); got != "( fandom:one OR fandom:two ) -character:foo -general:bar" {
		t.Fatalf("combined = %q", got)
	}
	if got := s.combinedSearchQuery("title:kept", ""); got != "title:kept" {
		t.Fatalf("empty negative changed primary: %q", got)
	}
	s.cfg.UI.NegativeSearch = false
	if got := s.combinedSearchQuery("title:kept", "character:foo"); got != "title:kept" {
		t.Fatalf("disabled feature changed primary: %q", got)
	}
}

func TestComputeExcludedTagTerms(t *testing.T) {
	got := computeExcludedTagTerms("( character:foo OR general:bar ) -character:baz -year:2020")
	if !got["character:baz"] || !got["year:2020"] {
		t.Fatalf("excluded terms = %v", got)
	}
	if got["character:foo"] || got["general:bar"] {
		t.Fatalf("positive terms marked excluded: %v", got)
	}
}
