package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Default endpoints for the live WorshipTools / Firebase / Firestore APIs.
// They are struct fields on Client so tests can point them at httptest servers.
const (
	DefaultRESTBase      = "https://api.worship.tools/v1"
	DefaultIdentityBase  = "https://identitytoolkit.googleapis.com/v1"
	DefaultFirestoreBase = "https://firestore.googleapis.com/v1"

	// EGHAccount is the EGH account id (see project memory / config.py).
	EGHAccount = "1de6ec12-1992-4229-9f0b-198be4e62d22"
)

// Client talks to the WorshipTools REST API, the Firebase Identity Toolkit and
// the Firestore REST API. It is deliberately minimal: this is spike code.
type Client struct {
	HTTP          *http.Client
	RESTBase      string
	IdentityBase  string
	FirestoreBase string
	Account       string
}

// NewClient returns a Client wired to the live endpoints.
func NewClient() *Client {
	return &Client{
		HTTP:          &http.Client{Timeout: 20 * time.Second},
		RESTBase:      DefaultRESTBase,
		IdentityBase:  DefaultIdentityBase,
		FirestoreBase: DefaultFirestoreBase,
		Account:       EGHAccount,
	}
}

// FirebaseSession is the result of the token exchange: the Firebase project it
// belongs to plus the short-lived Firebase ID token used to reach Firestore.
type FirebaseSession struct {
	APIKey    string
	ProjectID string
	IDToken   string
}

// HTTPError carries a non-2xx response for a request.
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

func (c *Client) getJSON(ctx context.Context, rawurl, bearer string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	return c.do(req, out)
}

func (c *Client) postJSON(ctx context.Context, rawurl string, body, out any) error {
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
	return c.do(req, out)
}

func (c *Client) do(req *http.Request, out any) error {
	resp, err := c.HTTP.Do(req)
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

// FirebaseAuth performs the token exchange that unlocks Firestore:
//
//  1. GET  {REST}/config/firebase   (Bearer weAuthToken) -> {apiKey, projectId}
//  2. GET  {REST}/firebase/token    (Bearer weAuthToken) -> {token}
//  3. POST {Identity}/accounts:signInWithCustomToken?key={apiKey}
//     body {token, returnSecureToken:true}               -> {idToken}
//
// The returned idToken is the Bearer credential for the Firestore REST API.
func (c *Client) FirebaseAuth(ctx context.Context, weToken string) (FirebaseSession, error) {
	var cfg struct {
		APIKey    string `json:"apiKey"`
		ProjectID string `json:"projectId"`
	}
	if err := c.getJSON(ctx, c.RESTBase+"/config/firebase", weToken, &cfg); err != nil {
		return FirebaseSession{}, fmt.Errorf("config/firebase: %w", err)
	}
	if cfg.APIKey == "" || cfg.ProjectID == "" {
		return FirebaseSession{}, fmt.Errorf("config/firebase: missing apiKey/projectId")
	}

	var custom struct {
		Token string `json:"token"`
	}
	if err := c.getJSON(ctx, c.RESTBase+"/firebase/token", weToken, &custom); err != nil {
		return FirebaseSession{}, fmt.Errorf("firebase/token: %w", err)
	}
	if custom.Token == "" {
		return FirebaseSession{}, fmt.Errorf("firebase/token: empty custom token")
	}

	signinURL := c.IdentityBase + "/accounts:signInWithCustomToken?key=" + url.QueryEscape(cfg.APIKey)
	var signin struct {
		IDToken string `json:"idToken"`
	}
	if err := c.postJSON(ctx, signinURL, map[string]any{
		"token":             custom.Token,
		"returnSecureToken": true,
	}, &signin); err != nil {
		return FirebaseSession{}, fmt.Errorf("signInWithCustomToken: %w", err)
	}
	if signin.IDToken == "" {
		return FirebaseSession{}, fmt.Errorf("signInWithCustomToken: empty idToken")
	}
	return FirebaseSession{APIKey: cfg.APIKey, ProjectID: cfg.ProjectID, IDToken: signin.IDToken}, nil
}

func (c *Client) firestoreDocURL(projectID, docPath string) string {
	return fmt.Sprintf("%s/projects/%s/databases/(default)/documents/%s", c.FirestoreBase, projectID, docPath)
}

// GetCuelist fetches the raw Firestore cuelist document for a service. The
// document is returned as Firestore's typed-value JSON (see ExtractCues).
func (c *Client) GetCuelist(ctx context.Context, sess FirebaseSession, serviceID string) (map[string]any, error) {
	u := c.firestoreDocURL(sess.ProjectID, fmt.Sprintf("accounts/%s/cuelists/%s", c.Account, serviceID))
	var doc map[string]any
	if err := c.getJSON(ctx, u, sess.IDToken, &doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// Service is a trimmed view of an upcoming service from the REST (Solr) index.
type Service struct {
	ID    string
	Name  string
	Times []string
}

// ListServices returns the upcoming services from the REST endpoint
// (GET /account/{account}/service -> response.docs).
func (c *Client) ListServices(ctx context.Context, weToken string) ([]Service, error) {
	u := fmt.Sprintf("%s/account/%s/service", c.RESTBase, c.Account)
	var raw struct {
		Response struct {
			Docs []struct {
				ID    string   `json:"id"`
				Name  string   `json:"name"`
				Times []string `json:"times"`
			} `json:"docs"`
		} `json:"response"`
	}
	if err := c.getJSON(ctx, u, weToken, &raw); err != nil {
		return nil, err
	}
	out := make([]Service, 0, len(raw.Response.Docs))
	for _, d := range raw.Response.Docs {
		out = append(out, Service{ID: d.ID, Name: d.Name, Times: d.Times})
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Pure helpers (no I/O) — the order-of-service model, unit-testable offline.
// ---------------------------------------------------------------------------

// Cue is one entry in the order of service (one element of data.cues).
type Cue struct {
	Order int
	Name  string
	Type  string
}

// ExtractCues walks the Firestore-typed cuelist document and returns the order
// of service, i.e. fields.data.mapValue.fields.cues.arrayValue.values. A missing
// data field or cues array yields an empty slice (never nil-panics).
func ExtractCues(doc map[string]any) []Cue {
	values := cuesValues(doc)
	cues := make([]Cue, 0, len(values))
	for i, v := range values {
		f := fieldsOf(v)
		cue := Cue{Order: i}
		if s, ok := stringField(f, "cue_name"); ok {
			cue.Name = s
		} else if s, ok := stringField(f, "displayName"); ok {
			cue.Name = s
		}
		if s, ok := stringField(f, "cue_type"); ok {
			cue.Type = s
		}
		if n, ok := intField(f, "cue_order"); ok {
			cue.Order = n
		}
		cues = append(cues, cue)
	}
	return cues
}

// IsEmptyOrderOfService reports whether the cuelist has no order of service:
// either no data field at all, or a data.cues array with zero entries. This is
// the definition used to decide whether a service is a candidate for
// apply-example-order.
func IsEmptyOrderOfService(doc map[string]any) bool {
	return len(cuesValues(doc)) == 0
}

func cuesValues(doc map[string]any) []any {
	fields := mapAt(doc, "fields")
	dataFields := mapAt(mapAt(mapAt(fields, "data"), "mapValue"), "fields")
	arr := mapAt(mapAt(dataFields, "cues"), "arrayValue")
	if vals, ok := arr["values"].([]any); ok {
		return vals
	}
	return nil
}

func mapAt(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	return nil
}

// fieldsOf unwraps a Firestore mapValue element to its fields map.
func fieldsOf(v any) map[string]any {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	return mapAt(mapAt(m, "mapValue"), "fields")
}

func stringField(fields map[string]any, key string) (string, bool) {
	f := mapAt(fields, key)
	if f == nil {
		return "", false
	}
	if s, ok := f["stringValue"].(string); ok {
		return s, true
	}
	return "", false
}

func intField(fields map[string]any, key string) (int, bool) {
	f := mapAt(fields, key)
	if f == nil {
		return 0, false
	}
	switch v := f["integerValue"].(type) {
	case string: // Firestore encodes integerValue as a JSON string
		if n, err := strconv.Atoi(v); err == nil {
			return n, true
		}
	case float64:
		return int(v), true
	}
	return 0, false
}

// TokenExpiry extracts the `exp` claim (as a time) from a JWT without verifying
// its signature. Used to fail fast on an expired weAuthToken.
func TokenExpiry(jwt string) (time.Time, error) {
	parts := strings.Split(jwt, ".")
	if len(parts) < 2 {
		return time.Time{}, fmt.Errorf("not a JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, fmt.Errorf("decode payload: %w", err)
	}
	var claims struct {
		Exp float64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return time.Time{}, err
	}
	if claims.Exp == 0 {
		return time.Time{}, fmt.Errorf("no exp claim")
	}
	sec := int64(claims.Exp)
	nsec := int64((claims.Exp - float64(sec)) * 1e9)
	return time.Unix(sec, nsec), nil
}
