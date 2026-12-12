package book

import "regexp"

// SanitizeHTML removes executable content from untrusted book HTML.
func SanitizeHTML(s string) string {
	for _, re := range []*regexp.Regexp{
		regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`),
		regexp.MustCompile(`(?is)<script\b[^>]*/>`),
		regexp.MustCompile(`(?is)<iframe\b[^>]*>.*?</iframe>`),
		regexp.MustCompile(`(?is)<object\b[^>]*>.*?</object>`),
		regexp.MustCompile(`(?is)<embed\b[^>]*>`),
		regexp.MustCompile(`(?is)<link\b[^>]*>`),
		regexp.MustCompile(`(?is)\son[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`),
	} {
		s = re.ReplaceAllString(s, "")
	}
	return s
}
