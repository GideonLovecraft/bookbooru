// Package i18n holds Bookbooru's embedded UI message catalogues.
//
// The UI language is an application-level setting, so one process-wide atomic
// is enough. If per-user languages arrive, replace it with request-scoped
// lookup; callers use T/TP only.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync/atomic"

	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
)

//go:embed locales/*.json
var files embed.FS

type Locale struct {
	Code string
	Name string
}

// Locales is the order offered by the settings picker. Add a catalogue here
// and it becomes selectable; no UI switch statement is needed.
var Locales = []Locale{
	{Code: "en", Name: "English"},
	{Code: "ru", Name: "Русский"},
}

type catalogue struct {
	code   string
	tag    language.Tag
	values map[string]any
}

var catalogs = mustLoad()
var current atomic.Value

func init() {
	current.Store(catalogs["en"])
}

func mustLoad() map[string]*catalogue {
	out := make(map[string]*catalogue, len(Locales))
	for _, locale := range Locales {
		body, err := files.ReadFile("locales/" + locale.Code + ".json")
		if err != nil {
			panic("i18n: " + err.Error())
		}
		var values map[string]any
		if err := json.Unmarshal(body, &values); err != nil {
			panic("i18n: invalid " + locale.Code + " catalogue: " + err.Error())
		}
		out[locale.Code] = &catalogue{code: locale.Code, tag: language.Make(locale.Code), values: values}
	}
	// A source-text key (an existing English message) can be translated
	// without editing the call site. The key itself is the English fallback.
	for code, c := range out {
		if code == "en" {
			continue
		}
		for key, value := range c.values {
			if _, exists := out["en"].values[key]; exists {
				continue
			}
			if _, isText := value.(string); isText {
				out["en"].values[key] = key
			}
		}
	}
	return out
}

// Normalize returns a supported locale code, falling back to English.
func Normalize(code string) string {
	code = strings.ToLower(strings.TrimSpace(code))
	if _, ok := catalogs[code]; ok {
		return code
	}
	// A browser-style tag such as ru-RU resolves to its base language.
	if base, _, _ := strings.Cut(code, "-"); base != code {
		if _, ok := catalogs[base]; ok {
			return base
		}
	}
	return "en"
}

func Supported(code string) bool {
	_, ok := catalogs[code]
	return ok
}

func Current() string {
	if c, ok := current.Load().(*catalogue); ok && c != nil {
		return c.code
	}
	return "en"
}

func SetLanguage(code string) {
	code = Normalize(code)
	if c := catalogs[code]; c != nil {
		current.Store(c)
	}
}

func valueFor(c *catalogue, key string) any {
	if c != nil {
		if v, ok := c.values[key]; ok {
			return v
		}
	}
	if en := catalogs["en"]; en != nil {
		return en.values[key]
	}
	return nil
}

func format(format string, args ...any) string {
	if len(args) == 0 || !strings.Contains(format, "%") {
		return format
	}
	return fmt.Sprintf(format, args...)
}

// T returns the current locale's message, falling back to English for a
// missing key. A key missing from English itself is returned unchanged so
// development mistakes are visible; catalogue parity tests catch them.
func T(key string, args ...any) string {
	return TFor(Current(), key, args...)
}

func TFor(lang, key string, args ...any) string {
	value := valueFor(catalogs[Normalize(lang)], key)
	if message, ok := value.(string); ok {
		return format(message, args...)
	}
	return key
}

// TP formats a count message. Catalogues may give an object with CLDR plural
// categories (one, few, many, other) plus optional zero/two forms.
func TP(key string, n int, args ...any) string {
	return TPFor(Current(), key, n, args...)
}

func TPFor(lang, key string, n int, args ...any) string {
	c := catalogs[Normalize(lang)]
	value := valueFor(c, key)
	message, _ := value.(string)
	if forms, pluralForm := value.(map[string]any); pluralForm {
		name := formName(plural.Cardinal.MatchPlural(c.tag, n, 0, 0, 0, 0))
		if s, ok := forms[name].(string); ok {
			message = s
		} else if s, ok := forms["other"].(string); ok {
			message = s
		}
	}
	if message == "" {
		return key
	}
	return format(message, append([]any{n}, args...)...)
}

func formName(form plural.Form) string {
	switch form {
	case plural.Zero:
		return "zero"
	case plural.One:
		return "one"
	case plural.Two:
		return "two"
	case plural.Few:
		return "few"
	case plural.Many:
		return "many"
	default:
		return "other"
	}
}

// CatalogJSON returns a merged current-language map for client-generated UI.
// English fills any gap, so the browser helper's fallback matches Go's.
func CatalogJSON(lang string) string {
	merged := map[string]any{}
	for k, v := range catalogs["en"].values {
		merged[k] = v
	}
	for k, v := range catalogs[Normalize(lang)].values {
		merged[k] = v
	}
	body, err := json.Marshal(merged)
	if err != nil {
		panic("i18n: " + err.Error())
	}
	return string(body)
}

// Keys returns a sorted key list for catalogue checks.
func Keys(lang string) []string {
	c := catalogs[Normalize(lang)]
	keys := make([]string, 0, len(c.values))
	for key := range c.values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
