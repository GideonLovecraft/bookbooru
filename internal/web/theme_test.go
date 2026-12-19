package web

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"bookbooru/internal/registry"
	"bookbooru/internal/shared/webui"
)

func TestBuiltinThemePresetsRegistered(t *testing.T) {
	want := []string{"dark", "light", "sepia", "meadow", "ocean", "amoled", "ao3", "ficbook", "ficbook-dark"}
	got := make([]string, 0, len(builtinThemes))
	for _, theme := range builtinThemes {
		got = append(got, theme.Name)
		if theme.Name == "dark" {
			continue
		}
		if theme.Path == "" {
			t.Fatalf("theme %q has no bundled sheet", theme.Name)
		}
		if _, ok := builtinArt[theme.Name]; !ok {
			t.Fatalf("theme %q has no built-in art mapping", theme.Name)
		}
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("built-in theme order = %v, want %v", got, want)
	}
}

func TestBuiltinThemeTokenCoverage(t *testing.T) {
	for _, theme := range builtinThemes {
		if theme.Path == "" {
			continue
		}
		body, err := registry.FS.ReadFile(theme.Path)
		if err != nil {
			t.Fatalf("read theme %q: %v", theme.Name, err)
		}
		sheet := string(body)
		for _, name := range webui.ThemeVars {
			if !strings.Contains(sheet, name+":") {
				t.Errorf("theme %q is missing %s", theme.Name, name)
			}
		}
		if webui.SheetScheme(body, "") == "" {
			t.Errorf("theme %q does not declare color-scheme", theme.Name)
		}
	}
}

func TestLightThemeContrast(t *testing.T) {
	pairs := [][2]string{
		{"fg", "bg"}, {"fg", "bg-surface"}, {"fg-dim", "bg-surface"},
		{"on-accent", "accent"}, {"on-danger", "danger"},
		{"error", "bg-surface"}, {"warning", "bg-surface"}, {"success", "bg-surface"},
	}
	hexValue := regexp.MustCompile(`(?m)^\s*(--[a-z0-9-]+):\s*(#[0-9a-fA-F]{6})\s*;`)
	for _, theme := range builtinThemes {
		if theme.Path == "" || theme.Name == "dark" {
			continue
		}
		body, err := registry.FS.ReadFile(theme.Path)
		if err != nil {
			t.Fatal(err)
		}
		values := map[string]string{}
		for _, match := range hexValue.FindAllStringSubmatch(string(body), -1) {
			values[match[1]] = match[2]
		}
		for _, pair := range pairs {
			a, b := values["--"+pair[0]], values["--"+pair[1]]
			if a == "" || b == "" {
				t.Errorf("%s: missing %s or %s", theme.Name, pair[0], pair[1])
				continue
			}
			ratio := contrastRatio(a, b)
			if ratio < 4.5 {
				t.Errorf("%s: %s on %s contrast %.2f < 4.5", theme.Name, pair[0], pair[1], ratio)
			}
		}
	}
}

func contrastRatio(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func luminance(hex string) float64 {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	channels := [3]float64{float64(n >> 16 & 0xff), float64(n >> 8 & 0xff), float64(n & 0xff)}
	var linear [3]float64
	for i, channel := range channels {
		c := channel / 255
		if c <= 0.04045 {
			linear[i] = c / 12.92
		} else {
			linear[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*linear[0] + 0.7152*linear[1] + 0.0722*linear[2]
}
