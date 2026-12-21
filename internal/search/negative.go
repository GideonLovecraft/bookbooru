package search

import "strings"

// NegateTerms turns a plain list of tags/filters into exclusions. Each tag
// gets a '-' unless it already has a negation, so the second search field
// behaves as if every term had been typed with a leading minus.
func NegateTerms(query string) string {
	tokens, _ := tokenize(query)
	parts := make([]string, 0, len(tokens))
	for i, tok := range tokens {
		switch tok.kind {
		case tokNot:
			if tok.val == "-" && i+1 < len(tokens) &&
				(tokens[i+1].kind == tokTag || tokens[i+1].kind == tokFilter) {
				continue
			}
			parts = append(parts, tok.val)
		case tokTag, tokFilter:
			if i > 0 && tokens[i-1].kind == tokNot {
				if tokens[i-1].val == "-" {
					parts = append(parts, "-"+tok.val)
				} else {
					parts = append(parts, tok.val)
				}
			} else {
				parts = append(parts, "-"+tok.val)
			}
		default:
			parts = append(parts, tok.val)
		}
	}
	return strings.Join(parts, " ")
}
