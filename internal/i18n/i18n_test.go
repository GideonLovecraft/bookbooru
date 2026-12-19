package i18n

import (
	"fmt"
	"regexp"
	"slices"
	"testing"
)

func TestCataloguesHaveSameKeysAndPlaceholders(t *testing.T) {
	en, ru := Keys("en"), Keys("ru")
	if !slices.Equal(en, ru) {
		t.Fatalf("catalogue keys differ:\nen-only: %v\nru-only: %v", missing(en, ru), missing(ru, en))
	}
	placeholders := regexp.MustCompile(`%[a-zA-Z]`)
	forms := func(v any) string {
		var all []string
		switch value := v.(type) {
		case string:
			all = placeholders.FindAllString(value, -1)
		case map[string]any:
			for _, message := range value {
				all = append(all, placeholders.FindAllString(message.(string), -1)...)
			}
		}
		slices.Sort(all)
		return fmt.Sprint(slices.Compact(all))
	}
	for _, key := range en {
		a, b := catalogs["en"].values[key], catalogs["ru"].values[key]
		if forms(a) != forms(b) {
			t.Errorf("%s placeholders differ: en %q, ru %q", key, forms(a), forms(b))
		}
		if b == "" {
			t.Errorf("%s has an empty Russian translation", key)
		}
	}
}

func TestRussianPluralForms(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "0 книг"}, {1, "1 книга"}, {2, "2 книги"}, {5, "5 книг"},
		{11, "11 книг"}, {21, "21 книга"}, {22, "22 книги"}, {25, "25 книг"},
	}
	for _, tt := range tests {
		if got := TPFor("ru", "footer.books", tt.n); got != tt.want {
			t.Errorf("TPFor(ru, books, %d) = %q, want %q", tt.n, got, tt.want)
		}
	}
	if got := TPFor("en", "footer.books", 1); got != "1 book" {
		t.Errorf("English singular = %q", got)
	}
	if got := TPFor("en", "footer.books", 2); got != "2 books" {
		t.Errorf("English plural = %q", got)
	}
	if got := TPFor("ru", "gallery.matches", 5); got != "совпадений" {
		t.Errorf("word-only plural = %q", got)
	}
}

func TestLocaleNormalizationAndFallback(t *testing.T) {
	if got := Normalize("ru-RU"); got != "ru" {
		t.Errorf("ru-RU normalized to %q", got)
	}
	if got := Normalize("de"); got != "en" {
		t.Errorf("unsupported normalized to %q", got)
	}
	if TFor("ru", "settings.language.refused", "boom") == "settings.language.refused" {
		t.Fatal("existing Russian key returned the key")
	}
	if got := TFor("ru", "missing.key"); got != "missing.key" {
		t.Errorf("missing key = %q", got)
	}
	if got := TFor("ru", "Saved."); got != "Сохранено." {
		t.Errorf("source-text toast = %q", got)
	}
	if got := TFor("en", "Saved."); got != "Saved." {
		t.Errorf("source-text English fallback = %q", got)
	}
	if body := CatalogJSON("ru"); len(body) < 100 || !regexp.MustCompile(`"nav.books"`).MatchString(body) {
		t.Errorf("CatalogJSON is not a merged catalogue: %q", body)
	}
}

func missing(a, b []string) []string {
	var out []string
	for _, key := range a {
		if !slices.Contains(b, key) {
			out = append(out, key)
		}
	}
	return out
}
