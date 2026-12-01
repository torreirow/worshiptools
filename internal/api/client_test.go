package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c := New("acc", func() (string, error) { return "tok", nil })
	c.HTTP = srv.Client()
	c.Base = srv.URL
	return c
}

func TestListServices(t *testing.T) {
	var gotAuth, gotPath string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		io.WriteString(w, `{"response":{"docs":[
			{"id":"a","name":"Dienst A","type":"t1","times":["2026-07-05T10:00"],
			 "roleStatus":{"accepted":3,"waiting":1,"declined":0}},
			{"id":"b","name":"Dienst B","times":[]}
		]}}`)
	}))
	svcs, err := c.ListServices(context.Background())
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if gotAuth != "Bearer tok" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if gotPath != "/account/acc/service" {
		t.Errorf("path = %q", gotPath)
	}
	if len(svcs) != 2 || svcs[0].ID != "a" || svcs[0].Roles.Accepted != 3 || svcs[0].Times[0] != "2026-07-05T10:00" {
		t.Errorf("services = %+v", svcs)
	}
}

func TestListMembers(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/acc/people" {
			http.Error(w, "bad path", 404)
			return
		}
		io.WriteString(w, `[{"id":"1","firstName":"Lid 17","lastName":""},
		                    {"id":"2","firstName":"Lid 23","lastName":""}]`)
	}))
	ms, err := c.ListMembers(context.Background())
	if err != nil {
		t.Fatalf("ListMembers: %v", err)
	}
	if len(ms) != 2 || ms[0].Name() != "Lid 17" || ms[1].Name() != "Lid 23" {
		t.Errorf("members = %+v", ms)
	}
}

func TestRoles(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/acc/meta/roles" {
			http.Error(w, "bad path", 404)
			return
		}
		io.WriteString(w, `[
			{"name":"Worship Team","roles":[{"id":"r1","name":"Piano"},{"id":"r2","name":"Gitaar"}]},
			{"name":"Tech Team","roles":[{"id":"r3","name":"Media"}]}
		]`)
	}))
	roles, err := c.Roles(context.Background())
	if err != nil {
		t.Fatalf("Roles: %v", err)
	}
	if len(roles) != 3 || roles["r1"].Team != "Worship Team" || roles["r1"].Role != "Piano" || roles["r3"].Role != "Media" {
		t.Errorf("roles = %+v", roles)
	}
}

func TestAssign(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"id":"asg-9"}`)
	}))
	id, err := c.Assign(context.Background(), "svc", "user-1", "role-1")
	if err != nil {
		t.Fatalf("Assign: %v", err)
	}
	if id != "asg-9" {
		t.Errorf("assignment id = %q", id)
	}
	if gotMethod != http.MethodPost || gotPath != "/account/acc/service/svc/people" {
		t.Errorf("method/path = %s %s", gotMethod, gotPath)
	}
	if !strings.Contains(gotBody, `"user":"user-1"`) || !strings.Contains(gotBody, `"role":"role-1"`) {
		t.Errorf("body = %s", gotBody)
	}
}

func TestUnassign(t *testing.T) {
	var gotMethod, gotPath string
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	if err := c.Unassign(context.Background(), "svc", "asg-9"); err != nil {
		t.Fatalf("Unassign: %v", err)
	}
	if gotMethod != http.MethodDelete || gotPath != "/account/acc/service/svc/people/asg-9" {
		t.Errorf("method/path = %s %s", gotMethod, gotPath)
	}
}

func TestListServicesError(t *testing.T) {
	c := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	if _, err := c.ListServices(context.Background()); err == nil {
		t.Fatal("want error on 401")
	}
}
