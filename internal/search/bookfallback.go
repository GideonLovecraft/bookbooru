package search

import "strings"

// WithBookFallback lets a bare search term match book metadata as well as a
// tag. Exact terms only: a wildcard keeps its tag meaning.
func WithBookFallback(expr Expr) Expr {
	switch e := expr.(type) {
	case TagExpr:
		if e.Tag == "" || e.Wildcard != "" {
			return e
		}
		return OrExpr{
			Left:  e,
			Right: FilterExpr{Key: "book", Val: strings.ReplaceAll(e.Tag, "_", " ")},
		}
	case AndExpr:
		return AndExpr{Left: WithBookFallback(e.Left), Right: WithBookFallback(e.Right)}
	case OrExpr:
		return OrExpr{Left: WithBookFallback(e.Left), Right: WithBookFallback(e.Right)}
	case NotExpr:
		return NotExpr{Expr: WithBookFallback(e.Expr)}
	default:
		return expr
	}
}
