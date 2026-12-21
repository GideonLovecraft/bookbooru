package web

import (
	"strings"

	"bookbooru/internal/search"
)

// combinedSearchQuery folds the optional negative field into the engine
// query. The primary query is grouped so its OR branches cannot escape the
// exclusions. With the feature off, the primary query is untouched.
func (s *Server) combinedSearchQuery(primary, negative string) string {
	if !s.cfgSnapshot().UI.NegativeSearch {
		return primary
	}
	negative = strings.TrimSpace(negative)
	if negative == "" {
		return primary
	}
	terms := search.NegateTerms(negative)
	if terms == "" {
		return primary
	}
	primary = strings.TrimSpace(primary)
	if primary == "" {
		return terms
	}
	return "( " + primary + " ) " + terms
}
