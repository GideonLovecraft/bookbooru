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

func (s *Server) loaderDownloadRetryDelay() time.Duration {
	seconds := s.cfgSnapshot().Loaders.FFNRetrySeconds
	if seconds <= 0 {
		seconds = config.DefaultLoaderFFNRetrySeconds
	}
	return time.Duration(seconds) * time.Second
}

func (s *Server) loaderDownloadRetryAttempts() int {
	n := s.cfgSnapshot().Loaders.FFNRetryAttempts
	if n <= 0 {
		return config.DefaultLoaderFFNRetryAttempts
	}
	return n
}

func (s *Server) applyLoaderTimers(timers config.LoaderTimersConfig) {
	delay := time.Duration(timers.RequestDelayMinSeconds) * time.Second
	maxDelay := time.Duration(timers.RequestDelayMaxSeconds) * time.Second
	rateLimit := time.Duration(timers.RateLimitSeconds) * time.Second
	if s.ao3 != nil {
		s.ao3.SetTimers(delay, maxDelay, rateLimit, timers.MaxPerHour)
		botWait, botAttempts := timers.BotRetryWaitSeconds, timers.BotRetryAttempts
		if botWait <= 0 {
			botWait = config.DefaultLoaderBotRetryWaitSeconds
		}
		if botAttempts <= 0 {
			botAttempts = config.DefaultLoaderBotRetryAttempts
		}
		s.ao3.SetBotRetry(time.Duration(botWait)*time.Second, botAttempts)
		s.ao3.SetRetryPolicy(timers.AO3RetryAttempts,
			time.Duration(timers.AO3NetworkRetrySeconds)*time.Second,
			time.Duration(timers.AO3ServerRetrySeconds)*time.Second)
	}
	if s.ffn != nil {
		s.ffn.SetTimers(delay, maxDelay, timers.MaxPerHour)
	}
	if s.wattpad != nil {
		s.wattpad.SetTimers(delay, maxDelay, timers.MaxPerHour)
	}
	if s.ficbook != nil {
		s.ficbook.SetTimers(delay, maxDelay, rateLimit, timers.MaxPerHour)
		s.ficbook.SetRetryPolicy(timers.FicbookRetryAttempts,
			time.Duration(timers.FicbookRetrySeconds)*time.Second,
			time.Duration(timers.FicbookMaxRetrySeconds)*time.Second)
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
	botRetryWait, err := read("bot_retry_wait_seconds", 1, 3600)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	botRetryAttempts, err := read("bot_retry_attempts", 1, 20)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	ao3Attempts, err := read("ao3_retry_attempts", 1, 20)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	ao3Network, err := read("ao3_network_retry_seconds", 1, 3600)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	ao3Server, err := read("ao3_server_retry_seconds", 1, 3600)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	ffnAttempts, err := read("ffn_retry_attempts", 1, 20)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	ffnWait, err := read("ffn_retry_seconds", 1, 3600)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	ficbookAttempts, err := read("ficbook_retry_attempts", 1, 20)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	ficbookWait, err := read("ficbook_retry_seconds", 1, 3600)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	ficbookMax, err := read("ficbook_max_retry_seconds", 1, 86400)
	if err != nil {
		return config.LoaderTimersConfig{}, err
	}
	if ficbookMax < ficbookWait {
		return config.LoaderTimersConfig{}, fmt.Errorf("ficbook_max_retry_seconds must be at least ficbook_retry_seconds")
	}
	return config.LoaderTimersConfig{
		RequestDelayMinSeconds: delayMin, RequestDelayMaxSeconds: delayMax,
		RateLimitSeconds: rateLimit, MaxPerHour: maxPerHour,
		BotRetryWaitSeconds: botRetryWait, BotRetryAttempts: botRetryAttempts,
		AO3RetryAttempts: ao3Attempts, AO3NetworkRetrySeconds: ao3Network, AO3ServerRetrySeconds: ao3Server,
		FFNRetryAttempts: ffnAttempts, FFNRetrySeconds: ffnWait,
		FicbookRetryAttempts: ficbookAttempts, FicbookRetrySeconds: ficbookWait, FicbookMaxRetrySeconds: ficbookMax,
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
