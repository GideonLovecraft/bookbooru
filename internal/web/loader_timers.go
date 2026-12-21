package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/config"
)

type loaderTimersPageData struct {
	baseData
	Timers   config.LoaderTimersConfig
	Defaults config.LoaderTimersConfig
}

func (s *Server) loaderTimersLegacy(w http.ResponseWriter, r *http.Request) {
	target := "/downloads/timers"
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (s *Server) loaderRateLimitDelay() time.Duration {
	seconds := s.cfgSnapshot().Loaders.RateLimitSeconds
	if seconds <= 0 {
		seconds = config.DefaultLoaderRateLimitSeconds
	}
	return time.Duration(seconds) * time.Second
}

func (s *Server) applyLoaderTimers(timers config.LoaderTimersConfig) {
	delay := time.Duration(timers.RequestDelayMinSeconds) * time.Second
	maxDelay := time.Duration(timers.RequestDelayMaxSeconds) * time.Second
	rateLimit := time.Duration(timers.RateLimitSeconds) * time.Second
	if s.ao3 != nil {
		s.ao3.SetTimers(delay, maxDelay, rateLimit, timers.MaxPerHour)
	}
	if s.ffn != nil {
		s.ffn.SetTimers(delay, maxDelay, timers.MaxPerHour)
	}
	if s.wattpad != nil {
		s.wattpad.SetTimers(delay, maxDelay, timers.MaxPerHour)
	}
	if s.ficbook != nil {
		s.ficbook.SetTimers(delay, maxDelay, rateLimit, timers.MaxPerHour)
	}
}

func (s *Server) loaderTimersPage(w http.ResponseWriter, r *http.Request) {
	s.renderTemplate(w, "loader_timers.html", loaderTimersPageData{
		baseData: s.base(r, "settings", "Loader timers - "+s.booruName()),
		Timers:   s.cfgSnapshot().Loaders,
		Defaults: config.DefaultLoaderTimers(),
	})
}

func parseLoaderTimersForm(r *http.Request) (config.LoaderTimersConfig, error) {
	read := func(name string, minValue, maxValue int) (int, error) {
		raw := strings.TrimSpace(r.FormValue(name))
		n, err := strconv.Atoi(raw)
		if err != nil || n < minValue || n > maxValue {
			return 0, fmt.Errorf("%s must be a whole number from %d to %d", name, minValue, maxValue)
		}
		return n, nil
	}
	delayMin, err := read("request_delay_min_seconds", 0, 3600)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	delayMax, err := read("request_delay_max_seconds", 0, 3600)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	if delayMax < delayMin {
		return config.LoaderTimersConfig{}, fmt.Errorf("request_delay_max_seconds must be at least request_delay_min_seconds")
	}
	rateLimit, err := read("rate_limit_seconds", 1, 86400)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	maxPerHour, err := read("max_per_hour", 0, 1_000_000)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	return config.LoaderTimersConfig{
		RequestDelayMinSeconds: delayMin, RequestDelayMaxSeconds: delayMax,
		RateLimitSeconds: rateLimit, MaxPerHour: maxPerHour,
	}, nil
}

func (s *Server) loaderTimersSave(w http.ResponseWriter, r *http.Request) {
	if !parseFormOK(w, r) {
		return
	}
	timers, err := parseLoaderTimersForm(r)
	if err != nil {
		writeInlineFlash(w, "err", "settings.loaders.invalid")
		return
	}
	if err := s.withConfig(func(c *config.Config) error {
		c.Loaders = timers
		return nil
	}); err != nil {
		writeInlineFlash(w, "err", "Could not save loader timers.")
		return
	}
	s.applyLoaderTimers(timers)
	writeInlineFlash(w, "ok", "settings.loaders.saved")
}

func (s *Server) loaderTimersReset(w http.ResponseWriter, r *http.Request) {
	timers := config.DefaultLoaderTimers()
	if err := s.withConfig(func(c *config.Config) error {
		c.Loaders = timers
		return nil
	}); err != nil {
		writeInlineFlash(w, "err", "Could not restore loader timer defaults.")
		return
	}
	s.applyLoaderTimers(timers)
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}
