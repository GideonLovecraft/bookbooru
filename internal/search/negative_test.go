package search

import "testing"

func TestNegateTermsPrefixesEachTagAndKeepsExistingNegation(t *testing.T) {
	cases := map[string]string{
		"":                                    "",
		"character:narcissa_black_malfoy":     "-character:narcissa_black_malfoy",
		"character:foo general:bar":           "-character:foo -general:bar",
		"-character:foo general:bar":          "-character:foo -general:bar",
		`category:"tag with spaces" fandom:x`: `-category:"tag with spaces" -fandom:x`,
	}
	for input, want := range cases {
		if got := NegateTerms(input); got != want {
			t.Errorf("NegateTerms(%q) = %q, want %q", input, got, want)
		}
	}
}
