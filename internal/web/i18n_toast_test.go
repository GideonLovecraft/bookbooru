package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"bookbooru/internal/i18n"
)

func TestPlainTextFlashUsesCurrentLanguage(t *testing.T) {
	previous := i18n.Current()
	defer i18n.SetLanguage(previous)
	i18n.SetLanguage("ru")
	rec := httptest.NewRecorder()
	writeInlineFlash(rec, "ok", "Saved.")
	if !strings.Contains(rec.Body.String(), "Сохранено.") {
		t.Fatalf("flash was not translated: %s", rec.Body.String())
	}
}
