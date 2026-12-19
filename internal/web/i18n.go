package web

import (
	"net/http"
	"strings"

	"bookbooru/internal/config"
	"bookbooru/internal/i18n"
	"bookbooru/internal/shared/logx"
)

func (s *Server) settingsLanguagePost(w http.ResponseWriter, r *http.Request) {
	if !parseFormOK(w, r) {
		return
	}
	lang := strings.TrimSpace(r.FormValue("language"))
	if !i18n.Supported(lang) {
		languageRefused(w, i18n.T("settings.language.refused", "unsupported language"))
		return
	}
	if err := s.withConfig(func(c *config.Config) error {
		c.Server.Language = lang
		return nil
	}); err != nil {
		languageRefused(w, i18n.T("settings.language.refused", err.Error()))
		return
	}
	i18n.SetLanguage(lang)
	logx.Infof("settings: interface language set to %q", lang)
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusNoContent)
}

func languageRefused(w http.ResponseWriter, msg string) {
	w.Header().Set("HX-Retarget", "#flash-language")
	w.Header().Set("HX-Reswap", "innerHTML")
	writeInlineFlash(w, "err", msg)
}
