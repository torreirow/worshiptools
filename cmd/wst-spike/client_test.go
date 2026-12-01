package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// mustDoc unmarshals a JSON literal into a Firestore-style document map.
func mustDoc(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("bad fixture: %v", err)
	}
	return m
}

const cuelistWithOrder = `{
  "fields": {
    "name": {"stringValue": "Team 1 - Spreker"},
    "data": {"mapValue": {"fields": {"cues": {"arrayValue": {"values": [
      {"mapValue": {"fields": {
        "cue_order": {"integerValue": "0"},
        "cue_name": {"stringValue": "Welkom"},
        "cue_type": {"stringValue": "song"}
      }}},
      {"mapValue": {"fields": {
        "cue_order": {"integerValue": "1"},
        "displayName": {"stringValue": "Preek"},
        "cue_type": {"stringValue": "text"}
      }}}
    ]}}}}}
  }
}`

func TestExtractCues(t *testing.T) {
	cues := ExtractCues(mustDoc(t, cuelistWithOrder))
	if len(cues) != 2 {
		t.Fatalf("want 2 cues, got %d", len(cues))
	}
	if cues[0].Name != "Welkom" || cues[0].Type != "song" || cues[0].Order != 0 {
		t.Errorf("cue0 = %+v", cues[0])
	}
	// second cue uses displayName instead of cue_name, and cue_order 1
	if cues[1].Name != "Preek" || cues[1].Order != 1 {
		t.Errorf("cue1 = %+v", cues[1])
	}
}

func TestIsEmptyOrderOfService(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want bool
	}{
		{"with cues", cuelistWithOrder, false},
		{"no data field", `{"fields": {"name": {"stringValue": "x"}}}`, true},
		{"empty cues array", `{"fields": {"data": {"mapValue": {"fields": {"cues": {"arrayValue": {}}}}}}}`, true},
		{"empty doc", `{}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsEmptyOrderOfService(mustDoc(t, tc.doc)); got != tc.want {
				t.Errorf("IsEmptyOrderOfService = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFirebaseAuth(t *testing.T) {
	var gotAuth, gotKey string
	var gotSignin map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/config/firebase":
			gotAuth = r.Header.Get("Authorization")
			io.WriteString(w, `{"apiKey":"KEY123","projectId":"proj-x"}`)
		case "/firebase/token":
			io.WriteString(w, `{"token":"custom-abc"}`)
		case "/accounts:signInWithCustomToken":
			gotKey = r.URL.Query().Get("key")
			_ = json.NewDecoder(r.Body).Decode(&gotSignin)
			io.WriteString(w, `{"idToken":"ID-TOKEN-XYZ"}`)
		default:
			http.Error(w, "unexpected path "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient()
	c.HTTP = srv.Client()
	c.RESTBase = srv.URL
	c.IdentityBase = srv.URL

	sess, err := c.FirebaseAuth(context.Background(), "wetoken")
	if err != nil {
		t.Fatalf("FirebaseAuth: %v", err)
	}
	if sess.IDToken != "ID-TOKEN-XYZ" {
		t.Errorf("idToken = %q", sess.IDToken)
	}
	if sess.ProjectID != "proj-x" || sess.APIKey != "KEY123" {
		t.Errorf("session = %+v", sess)
	}
	if gotAuth != "Bearer wetoken" {
		t.Errorf("REST Authorization = %q, want Bearer wetoken", gotAuth)
	}
	if gotKey != "KEY123" {
		t.Errorf("signin key query = %q, want KEY123", gotKey)
	}
	if gotSignin["token"] != "custom-abc" || gotSignin["returnSecureToken"] != true {
		t.Errorf("signin body = %+v", gotSignin)
	}
}

func TestGetCuelist(t *testing.T) {
	var gotAuth, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		io.WriteString(w, cuelistWithOrder)
	}))
	defer srv.Close()

	c := NewClient()
	c.HTTP = srv.Client()
	c.FirestoreBase = srv.URL
	c.Account = "acc-1"

	sess := FirebaseSession{ProjectID: "proj-x", IDToken: "id-tok"}
	doc, err := c.GetCuelist(context.Background(), sess, "svc-9")
	if err != nil {
		t.Fatalf("GetCuelist: %v", err)
	}
	if gotAuth != "Bearer id-tok" {
		t.Errorf("Firestore Authorization = %q, want Bearer id-tok", gotAuth)
	}
	want := "/projects/proj-x/databases/(default)/documents/accounts/acc-1/cuelists/svc-9"
	if gotPath != want {
		t.Errorf("path = %q, want %q", gotPath, want)
	}
	if n := len(ExtractCues(doc)); n != 2 {
		t.Errorf("cues in fetched doc = %d, want 2", n)
	}
}

func TestListServices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"response":{"docs":[
			{"id":"a","name":"Dienst A","times":["2026-07-05T10:00"]},
			{"id":"b","name":"Dienst B","times":[]}
		]}}`)
	}))
	defer srv.Close()

	c := NewClient()
	c.HTTP = srv.Client()
	c.RESTBase = srv.URL

	svcs, err := c.ListServices(context.Background(), "tok")
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if len(svcs) != 2 || svcs[0].ID != "a" || svcs[0].Times[0] != "2026-07-05T10:00" {
		t.Errorf("services = %+v", svcs)
	}
}

func TestHTTPErrorOnNon2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := NewClient()
	c.HTTP = srv.Client()
	c.RESTBase = srv.URL

	_, err := c.FirebaseAuth(context.Background(), "expired")
	if err == nil {
		t.Fatal("want error on 401, got nil")
	}
	var he *HTTPError
	if !asHTTPError(err, &he) || he.Status != http.StatusUnauthorized {
		t.Errorf("want wrapped HTTPError 401, got %v", err)
	}
}

func TestTokenExpiry(t *testing.T) {
	// Build a minimal JWT with a known exp claim.
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"exp":2000000000.5}`))
	jwt := "aGVhZGVy." + payload + ".c2ln"
	got, err := TokenExpiry(jwt)
	if err != nil {
		t.Fatalf("TokenExpiry: %v", err)
	}
	if got.Unix() != 2000000000 {
		t.Errorf("exp = %d, want 2000000000", got.Unix())
	}
	if _, err := TokenExpiry("not-a-jwt"); err == nil {
		t.Error("want error for non-JWT")
	}
	_ = time.Now
}

// asHTTPError is a tiny errors.As shim kept local to avoid importing errors just
// for the test file's single use.
func asHTTPError(err error, target **HTTPError) bool {
	for err != nil {
		if he, ok := err.(*HTTPError); ok {
			*target = he
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
