package ranobelib

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	authorizeURL = "https://auth.lib.social/auth/oauth/authorize"
	oauthClient  = "1"
	redirectURI  = "https://ranobelib.me/ru/front/auth/oauth/callback"
)

type storedAuth struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	User         string `json:"user,omitempty"`
}

type pendingAuth struct {
	verifier string
	expires  time.Time
}

type Auth struct {
	Client    *Client
	StorePath string

	mu      sync.Mutex
	pending map[string]pendingAuth

	windowMu sync.Mutex
	window   *windowLogin
}

func NewAuth(client *Client, dataPath string) *Auth {
	return &Auth{
		Client:    client,
		StorePath: filepath.Join(dataPath, "ranobelib", "auth.json"),
		pending:   map[string]pendingAuth{},
		window:    &windowLogin{},
	}
}

func (a *Auth) Load() (storedAuth, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.loadLocked()
}

func (a *Auth) loadLocked() (storedAuth, error) {
	var s storedAuth
	raw, err := os.ReadFile(a.StorePath)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return s, err
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return s, fmt.Errorf("read RanobeLIB auth: %w", err)
	}
	if s.AccessToken != "" {
		a.Client.SetToken(s.AccessToken)
	}
	return s, nil
}

func (a *Auth) save(s storedAuth) error {
	if err := os.MkdirAll(filepath.Dir(a.StorePath), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := a.StorePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, a.StorePath); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	a.Client.SetToken(s.AccessToken)
	return nil
}

func (a *Auth) Status() (loggedIn bool, user string) {
	s, err := a.Load()
	if err != nil || s.AccessToken == "" {
		return false, ""
	}
	return true, s.User
}

func (a *Auth) Clear() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Client.SetToken("")
	if err := os.Remove(a.StorePath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func randomCode(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// StartBrowserAuth creates the OAuth authorize URL. The user logs in in the
// system browser; CompleteBrowserAuth exchanges the callback code.
func (a *Auth) StartBrowserAuth() (string, error) {
	a.mu.Lock()
	now := time.Now()
	for k, p := range a.pending {
		if now.After(p.expires) {
			delete(a.pending, k)
		}
	}
	var state string
	var p pendingAuth
	for st, candidate := range a.pending {
		if state == "" || candidate.expires.After(p.expires) {
			state, p = st, candidate
		}
	}
	if state == "" {
		verifier, err := randomCode(64)
		if err != nil {
			a.mu.Unlock()
			return "", err
		}
		state, err = randomCode(24)
		if err != nil {
			a.mu.Unlock()
			return "", err
		}
		p = pendingAuth{verifier: verifier, expires: now.Add(15 * time.Minute)}
		a.pending[state] = p
	}
	a.mu.Unlock()
	sum := sha256.Sum256([]byte(p.verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	q := url.Values{}
	q.Set("scope", "")
	q.Set("client_id", oauthClient)
	q.Set("response_type", "code")
	q.Set("redirect_uri", redirectURI)
	q.Set("state", state)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("prompt", "consent")
	return authorizeURL + "?" + q.Encode(), nil
}

// CompleteBrowserAuth accepts the full callback URL (or a bare code when
// exactly one login is pending) and stores the resulting token.
func (a *Auth) CompleteBrowserAuth(ctx context.Context, input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("paste the callback URL from the browser")
	}
	var code, state, oauthErr, oauthErrDesc string
	if strings.Contains(input, "code=") || strings.Contains(input, "?") || strings.Contains(input, "://") {
		u, err := url.Parse(input)
		if err != nil {
			return "", errors.New("that is not a valid callback URL")
		}
		q := u.Query()
		code, state = q.Get("code"), q.Get("state")
		oauthErr, oauthErrDesc = q.Get("error"), q.Get("error_description")
	} else if !strings.ContainsAny(input, " /") {
		code = input
	}
	if oauthErr != "" {
		if oauthErrDesc != "" {
			return "", fmt.Errorf("RanobeLIB login refused: %s: %s", oauthErr, oauthErrDesc)
		}
		return "", fmt.Errorf("RanobeLIB login refused: %s", oauthErr)
	}
	if code == "" {
		return "", errors.New("callback URL has no code; after signing in, copy the final URL starting with https://ranobelib.me/ru/front/auth/oauth/callback?code=... and paste it here")
	}

	a.mu.Lock()
	if state == "" {
		// A bare code carries no state. Use the most recently created pending
		// login; the verifier still has to match the code; useful when the
		// site bounces from its callback page too fast to copy the URL.
		var latest time.Time
		for st, p := range a.pending {
			if p.expires.After(latest) {
				latest = p.expires
				state = st
			}
		}
	}
	p, ok := a.pending[state]
	if ok {
		delete(a.pending, state)
	}
	a.mu.Unlock()
	if !ok || time.Now().After(p.expires) {
		return "", errors.New("login state is missing or expired; start the browser login again")
	}
	tok, err := a.Client.ExchangeCode(ctx, code, p.verifier, redirectURI)
	if err != nil {
		return "", err
	}
	user, err := a.Client.CurrentUser(ctx, tok.AccessToken)
	if err != nil {
		return "", fmt.Errorf("validate RanobeLIB login: %w", err)
	}
	name := authUserName(user)
	a.mu.Lock()
	err = a.save(storedAuth{AccessToken: tok.AccessToken, RefreshToken: tok.RefreshToken, User: name})
	a.mu.Unlock()
	if err != nil {
		return "", err
	}
	return name, nil
}

// DirectToken validates a token the user copied from the normal browser and
// stores it. A Bearer prefix is accepted.
func (a *Auth) DirectToken(ctx context.Context, token string) (string, error) {
	return a.DirectTokenData(ctx, token, "")
}

// DirectTokenData validates an access token and optionally stores the
// refresh token that the browser already holds.
func (a *Auth) DirectTokenData(ctx context.Context, token, refresh string) (string, error) {
	token = strings.TrimSpace(token)
	if len(token) >= 7 && strings.EqualFold(token[:7], "bearer ") {
		token = strings.TrimSpace(token[7:])
	}
	if token == "" {
		return "", errors.New("enter a token or callback URL")
	}
	user, err := a.Client.CurrentUser(ctx, token)
	if err != nil {
		return "", fmt.Errorf("token was refused: %w", err)
	}
	name := authUserName(user)
	a.mu.Lock()
	err = a.save(storedAuth{AccessToken: token, RefreshToken: strings.TrimSpace(refresh), User: name})
	a.mu.Unlock()
	if err != nil {
		return "", err
	}
	return name, nil
}

func (a *Auth) Refresh(ctx context.Context) error {
	s, err := a.Load()
	if err != nil {
		return err
	}
	if s.RefreshToken == "" {
		return errors.New("login expired; sign in again")
	}
	tok, err := a.Client.RefreshToken(ctx, s.RefreshToken)
	if err != nil {
		return err
	}
	if tok.RefreshToken == "" {
		tok.RefreshToken = s.RefreshToken
	}
	a.mu.Lock()
	err = a.save(storedAuth{AccessToken: tok.AccessToken, RefreshToken: tok.RefreshToken, User: s.User})
	a.mu.Unlock()
	return err
}

func authUserName(user map[string]any) string {
	for _, k := range []string{"username", "name", "nickname"} {
		if v, ok := user[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return "RanobeLIB user"
}
