package auth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestExchanger(handler http.Handler) (*Exchanger, *httptest.Server) {
	srv := httptest.NewServer(handler)
	e := NewExchanger()
	e.HTTP = srv.Client()
	e.RESTBase = srv.URL
	e.IdentityBase = srv.URL
	return e, srv
}

func TestExchangerSessionAndCache(t *testing.T) {
	idToken := makeJWT(2_000_000_000) // far future
	var hits int
	var gotAuth, gotKey string
	var gotBody map[string]any

	e, srv := newTestExchanger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		switch r.URL.Path {
		case "/config/firebase":
			gotAuth = r.Header.Get("Authorization")
			io.WriteString(w, `{"apiKey":"KEY123","projectId":"proj-x"}`)
		case "/firebase/token":
			io.WriteString(w, `{"token":"custom-abc"}`)
		case "/accounts:signInWithCustomToken":
			gotKey = r.URL.Query().Get("key")
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			io.WriteString(w, `{"idToken":"`+idToken+`"}`)
		default:
			http.Error(w, "unexpected "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	now := time.Unix(1_000_000_000, 0)
	sess, err := e.Session(context.Background(), "wetoken", now)
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	if sess.IDToken != idToken || sess.ProjectID != "proj-x" || sess.APIKey != "KEY123" {
		t.Errorf("session = %+v", sess)
	}
	if sess.Expiry.Unix() != 2_000_000_000 {
		t.Errorf("expiry = %d, want 2000000000", sess.Expiry.Unix())
	}
	if gotAuth != "Bearer wetoken" {
		t.Errorf("REST Authorization = %q", gotAuth)
	}
	if gotKey != "KEY123" || gotBody["token"] != "custom-abc" || gotBody["returnSecureToken"] != true {
		t.Errorf("signin key=%q body=%+v", gotKey, gotBody)
	}

	firstHits := hits
	// Second call while the cached token is still valid: no new HTTP traffic.
	if _, err := e.Session(context.Background(), "wetoken", now.Add(time.Minute)); err != nil {
		t.Fatalf("cached Session: %v", err)
	}
	if hits != firstHits {
		t.Errorf("cache miss: hits went %d -> %d", firstHits, hits)
	}

	// Once we are within a minute of expiry, it must re-exchange.
	if _, err := e.Session(context.Background(), "wetoken", time.Unix(2_000_000_000, 0)); err != nil {
		t.Fatalf("re-exchange Session: %v", err)
	}
	if hits <= firstHits {
		t.Errorf("expected re-exchange, hits stayed %d", hits)
	}
}

func TestExchangerHTTPError(t *testing.T) {
	e, srv := newTestExchanger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "expired", http.StatusUnauthorized)
	}))
	defer srv.Close()

	_, err := e.Session(context.Background(), "expired", time.Unix(1_000_000_000, 0))
	if err == nil {
		t.Fatal("want error on 401")
	}
	var he *HTTPError
	if !errorsAs(err, &he) || he.Status != http.StatusUnauthorized {
		t.Errorf("want wrapped HTTPError 401, got %v", err)
	}
}

// errorsAs is a tiny local unwrap to avoid importing errors solely for one As.
func errorsAs(err error, target **HTTPError) bool {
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
