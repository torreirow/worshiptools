package firestore

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/torreirow/worshiptools/internal/auth"
)

// jwtWithExp builds an unsigned JWT with the given exp (seconds).
func jwtWithExp(exp int64) string {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"exp":` + itoa(exp) + `}`))
	return "aGVhZGVy." + payload + ".c2ln"
}

func itoa(i int64) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

// newTestClient wires a firestore Client and its Exchanger to one httptest
// server that serves both the Firebase exchange and the Firestore documents.
func newTestClient(t *testing.T, docHandler func(w http.ResponseWriter, r *http.Request)) *Client {
	t.Helper()
	idToken := jwtWithExp(time.Now().Add(time.Hour).Unix())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/config/firebase":
			io.WriteString(w, `{"apiKey":"K","projectId":"proj"}`)
		case r.URL.Path == "/firebase/token":
			io.WriteString(w, `{"token":"custom"}`)
		case r.URL.Path == "/accounts:signInWithCustomToken":
			io.WriteString(w, `{"idToken":"`+idToken+`"}`)
		case strings.HasPrefix(r.URL.Path, "/projects/"):
			docHandler(w, r)
		default:
			http.Error(w, "unexpected "+r.URL.Path, 404)
		}
	}))
	t.Cleanup(srv.Close)

	ex := auth.NewExchanger()
	ex.HTTP = srv.Client()
	ex.RESTBase = srv.URL
	ex.IdentityBase = srv.URL

	c := New("acc", ex, func() (string, error) { return "wetoken", nil })
	c.HTTP = srv.Client()
	c.Base = srv.URL
	return c
}

func TestOrderOfService(t *testing.T) {
	var gotAuth, gotPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		io.WriteString(w, cuelistWithOrder)
	})
	cues, empty, err := c.OrderOfService(context.Background(), "svc")
	if err != nil {
		t.Fatalf("OrderOfService: %v", err)
	}
	if empty || len(cues) != 2 {
		t.Errorf("empty=%v cues=%d", empty, len(cues))
	}
	if !strings.HasPrefix(gotAuth, "Bearer ") {
		t.Errorf("Firestore Authorization = %q", gotAuth)
	}
	want := "/projects/proj/databases/(default)/documents/accounts/acc/cuelists/svc"
	if gotPath != want {
		t.Errorf("path = %q, want %q", gotPath, want)
	}
}

func TestUpdateServiceMetadata(t *testing.T) {
	var gotMethod, gotBody string
	var gotMasks []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotMasks = r.URL.Query()["updateMask.fieldPaths"]
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		io.WriteString(w, `{}`)
	})
	err := c.UpdateServiceMetadata(context.Background(), "svc", "Team 1 - Spreker", "Team 1\nnotes")
	if err != nil {
		t.Fatalf("UpdateServiceMetadata: %v", err)
	}
	if gotMethod != http.MethodPatch {
		t.Errorf("method = %s", gotMethod)
	}
	if len(gotMasks) != 2 || gotMasks[0] != "name" || gotMasks[1] != "service.notes" {
		t.Errorf("masks = %v", gotMasks)
	}
	if !strings.Contains(gotBody, `"Team 1 - Spreker"`) || !strings.Contains(gotBody, `"mapValue"`) {
		t.Errorf("body = %s", gotBody)
	}
}

func TestUpdateServiceMetadataEmptyNoop(t *testing.T) {
	called := false
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		called = true
		io.WriteString(w, `{}`)
	})
	if err := c.UpdateServiceMetadata(context.Background(), "svc", "", ""); err != nil {
		t.Fatalf("UpdateServiceMetadata: %v", err)
	}
	if called {
		t.Error("empty name+notes must not issue a PATCH")
	}
}

func TestApplyExampleOrder(t *testing.T) {
	var gotMethod, gotBody string
	var gotMasks []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotMasks = r.URL.Query()["updateMask.fieldPaths"]
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		io.WriteString(w, `{}`)
	})
	tmpl := []byte(`{"mapValue":{"fields":{"cues":{"arrayValue":{"values":[]}}}}}`)
	if err := c.ApplyExampleOrder(context.Background(), "svc", tmpl); err != nil {
		t.Fatalf("ApplyExampleOrder: %v", err)
	}
	if gotMethod != http.MethodPatch {
		t.Errorf("method = %s", gotMethod)
	}
	if len(gotMasks) != 1 || gotMasks[0] != "data" {
		t.Errorf("masks = %v, want [data]", gotMasks)
	}
	if !strings.Contains(gotBody, `"data"`) || !strings.Contains(gotBody, `"cues"`) {
		t.Errorf("body missing template data: %s", gotBody)
	}
}

const templateDoc = `{
  "name": "projects/proj/databases/(default)/documents/accounts/acc/cuelists/tmpl",
  "createTime": "2026-07-26T00:00:00Z",
  "fields": {
    "name": {"stringValue": "old name"},
    "service": {"mapValue": {"fields": {
      "notes": {"stringValue": "old notes"},
      "times": {"arrayValue": {"values": [
        {"mapValue": {"fields": {"time": {"stringValue": "2026-07-26T10:00"}}}}
      ]}}
    }}},
    "data": {"arrayValue": {"values": [{"stringValue": "song1"}]}}
  }
}`

func TestCreateService(t *testing.T) {
	var patchPath, patchBody string
	var patched bool
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			patched = true
			patchPath = r.URL.Path
			b, _ := io.ReadAll(r.Body)
			patchBody = string(b)
			io.WriteString(w, `{}`)
			return
		}
		io.WriteString(w, templateDoc) // GET template
	})

	id, err := c.CreateService(context.Background(), "tmpl", "2026-10-04", "Team 1 - Lid 31", "Team 1\nx")
	if err != nil {
		t.Fatalf("CreateService: %v", err)
	}
	if !patched {
		t.Fatal("no PATCH issued")
	}
	// new id is a v4 uuid and appears in the PATCH path
	if len(id) != 36 || !strings.HasSuffix(patchPath, "/cuelists/"+id) {
		t.Errorf("id=%q path=%q", id, patchPath)
	}
	for _, want := range []string{`"Team 1 - Lid 31"`, `"Team 1\nx"`, `"2026-10-04T10:00"`} {
		if !strings.Contains(patchBody, want) {
			t.Errorf("PATCH body missing %s:\n%s", want, patchBody)
		}
	}
	// songs cleared: the template song must be gone
	if strings.Contains(patchBody, "song1") {
		t.Error("data (songs) should have been cleared")
	}
	// Firestore metadata not sent back
	if strings.Contains(patchBody, "createTime") {
		t.Error("createTime must not be sent on create")
	}
}

func TestAssignments(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"documents":[
			{"name":"projects/proj/databases/(default)/documents/accounts/acc/cuelists/svc/people/asg1",
			 "fields":{"user":{"stringValue":"u1"},"role":{"stringValue":"r1"},"status":{"stringValue":"accepted"}}},
			{"name":"projects/.../people/asg2",
			 "fields":{"user":{"stringValue":"u2"},"role":{"stringValue":"r2"},"status":{"stringValue":"waiting"}}}
		]}`)
	})
	as, err := c.Assignments(context.Background(), "svc")
	if err != nil {
		t.Fatalf("Assignments: %v", err)
	}
	if len(as) != 2 {
		t.Fatalf("want 2 assignments, got %d", len(as))
	}
	if as[0].ID != "asg1" || as[0].User != "u1" || as[0].Role != "r1" || as[0].Status != "accepted" {
		t.Errorf("a0 = %+v", as[0])
	}
	if as[1].ID != "asg2" || as[1].Status != "waiting" {
		t.Errorf("a1 = %+v", as[1])
	}
}
