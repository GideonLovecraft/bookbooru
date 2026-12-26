package search

import "testing"

func TestParseGroupingAndPrecedence(t *testing.T) {
	tag := func(name string) TagExpr { return TagExpr{Tag: name} }
	not := func(e Expr) NotExpr { return NotExpr{Expr: e} }
	cases := []struct {
		name, query string
		want        Expr
	}{
		{"and over or", "cat OR dog beach", OrExpr{Left: tag("cat"), Right: AndExpr{Left: tag("dog"), Right: tag("beach")}}},
		{"explicit and", "a AND b OR c AND d", OrExpr{Left: AndExpr{Left: tag("a"), Right: tag("b")}, Right: AndExpr{Left: tag("c"), Right: tag("d")}}},
		{"group before and", "( cat OR dog ) beach", AndExpr{Left: OrExpr{Left: tag("cat"), Right: tag("dog")}, Right: tag("beach")}},
		{"nested group", "a OR ( b ( c OR d ) )", OrExpr{Left: tag("a"), Right: AndExpr{Left: tag("b"), Right: OrExpr{Left: tag("c"), Right: tag("d")}}}},
		{"negated group", "NOT ( cat OR dog )", not(OrExpr{Left: tag("cat"), Right: tag("dog")})},
		{"negated group tight binding", "-( a b ) c", AndExpr{Left: not(AndExpr{Left: tag("a"), Right: tag("b")}), Right: tag("c")}},
		{"paren inside tag", "saber_(fate)", tag("saber_(fate)")},
		{"unclosed recovers", "( a OR b", OrExpr{Left: tag("a"), Right: tag("b")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Parse(tc.query); got != tc.want {
				t.Fatalf("Parse(%q) = %#v, want %#v", tc.query, got, tc.want)
			}
		})
	}
}
