package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Default endpoints; overridable on Exchanger for testing.
const (
	DefaultRESTBase     = "https://api.worship.tools/v1"
	DefaultIdentityBase = "https://identitytoolkit.googleapis.com/v1"
)

// Session is a Firebase session derived from a weAuthToken. The IDToken is the
// Bearer credential for the Firestore REST API.
type Session struct {
	APIKey    string
	ProjectID string
	IDToken   string
	Expiry    time.Time
}

// HTTPError carries a non-2xx API response.
type HTTPError struct {
	Status int
	URL    string
	Body   string
}

func (e *HTTPError) Error() string {
	b := e.Body
	if len(b) > 200 {
		b = b[:200]
	}
	return fmt.Sprintf("HTTP %d for %s: %s", e.Status, e.URL, b)
}

// Exchanger turns a weAuthToken into a Firebase ID token via the documented
// flow and caches the result until shortly before it expires:
//
//  1. GET  {REST}/config/firebase   (Bearer weAuthToken) -> {apiKey, projectId}
//  2. GET  {REST}/firebase/token    (Bearer weAuthToken) -> {token}
//  3. POST {Identity}/accounts:signInWithCustomToken?key={apiKey}
//     {token, returnSecureToken:true}                    -> {idToken}
//
// Exchanger is safe for concurrent use.
type Exchanger struct {
	HTTP         *http.Client
	RESTBase     string
	IdentityBase string

	mu    sync.Mutex
	cache Session
}

// NewExchanger returns an Exchanger wired to the live endpoints.
func NewExchanger() *Exchanger {
	return &Exchanger{
		HTTP:         &http.Client{Timeout: 20 * time.Second},
		RESTBase:     DefaultRESTBase,
		IdentityBase: DefaultIdentityBase,
	}
}

// Session returns a valid Firebase session for weToken. A cached session is
// reused while it still has more than a minute of life left (relative to now);
// otherwise a fresh exchange is performed.
func (e *Exchanger) Session(ctx context.Context, weToken string, now time.Time) (Session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.cache.IDToken != "" && e.cache.Expiry.After(now.Add(time.Minute)) {
		return e.cache, nil
	}
	sess, err := e.exchange(ctx, weToken)
	if err != nil {
		return Session{}, err
	}
	e.cache = sess
	return sess, nil
}

func (e *Exchanger) exchange(ctx context.Context, weToken string) (Session, error) {
	var cfg struct {
		APIKey    string `json:"apiKey"`
		ProjectID string `json:"projectId"`
	}
	if err := e.getJSON(ctx, e.RESTBase+"/config/firebase", weToken, &cfg); err != nil {
		return Session{}, fmt.Errorf("config/firebase: %w", err)
	}
	if cfg.APIKey == "" || cfg.ProjectID == "" {
		return Session{}, fmt.Errorf("config/firebase: missing apiKey/projectId")
	}

	var custom struct {
		Token string `json:"token"`
	}
	if err := e.getJSON(ctx, e.RESTBase+"/firebase/token", weToken, &custom); err != nil {
		return Session{}, fmt.Errorf("firebase/token: %w", err)
	}
	if custom.Token == "" {
		return Session{}, fmt.Errorf("firebase/token: empty custom token")
	}

	signinURL := e.IdentityBase + "/accounts:signInWithCustomToken?key=" + url.QueryEscape(cfg.APIKey)
	var signin struct {
		IDToken string `json:"idToken"`
	}
	if err := e.postJSON(ctx, signinURL, map[string]any{
		"token":             custom.Token,
		"returnSecureToken": true,
	}, &signin); err != nil {
		return Session{}, fmt.Errorf("signInWithCustomToken: %w", err)
	}
	if signin.IDToken == "" {
		return Session{}, fmt.Errorf("signInWithCustomToken: empty idToken")
	}

	sess := Session{APIKey: cfg.APIKey, ProjectID: cfg.ProjectID, IDToken: signin.IDToken}
	// Firebase ID tokens are JWTs (~1h TTL). Derive the cache expiry from the
	// token itself; fall back to a conservative default if it cannot be parsed.
	if exp, err := Expiry(signin.IDToken); err == nil {
		sess.Expiry = exp
	} else {
		sess.Expiry = time.Now().Add(30 * time.Minute)
	}
	return sess, nil
}

func (e *Exchanger) getJSON(ctx context.Context, rawurl, bearer string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	return e.do(req, out)
}

func (e *Exchanger) postJSON(ctx context.Context, rawurl string, body, out any) error {
	buf, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rawurl, bytes.NewReader(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	return e.do(req, out)
}

func (e *Exchanger) do(req *http.Request, out any) error {
	resp, err := e.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &HTTPError{Status: resp.StatusCode, URL: req.URL.String(), Body: strings.TrimSpace(string(data))}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(data, out)
}
