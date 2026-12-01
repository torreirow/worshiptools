package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/torreirow/worshiptools/internal/api"
	"github.com/torreirow/worshiptools/internal/model"
)

func TestBuildRoster(t *testing.T) {
	as := []model.Assignment{
		{User: "u1", Role: "r1", Status: "accepted"},
		{User: "u2", Role: "rX", Status: "waiting"}, // unresolved name + role
	}
	names := map[string]string{"u1": "Lid 17"}
	roles := map[string]api.RoleInfo{"r1": {Team: "Worship Team", Role: "Piano"}}

	lines := buildRoster(as, names, roles)
	if len(lines) != 2 {
		t.Fatalf("want 2 lines, got %d", len(lines))
	}
	if lines[0] != (rosterLine{Team: "Worship Team", Role: "Piano", Person: "Lid 17", Status: "accepted"}) {
		t.Errorf("line0 = %+v", lines[0])
	}
	// unresolved: falls back to the raw uuids, empty team
	if lines[1] != (rosterLine{Team: "", Role: "rX", Person: "u2", Status: "waiting"}) {
		t.Errorf("line1 = %+v", lines[1])
	}
}

func TestServicesScreenFlow(t *testing.T) {
	s := servicesScreen{deps: testDeps(), loading: true}

	// services loaded
	ns, _ := s.Update(servicesLoadedMsg{
		services:    []model.Service{{ID: "a", Name: "Dienst A", Times: []string{"2026-09-06T10:00"}, Roles: model.RoleStatus{Accepted: 2, Waiting: 1}}},
		memberNames: map[string]string{},
		roles:       map[string]api.RoleInfo{},
	})
	s = ns.(servicesScreen)
	if s.loading {
		t.Fatal("still loading after servicesLoadedMsg")
	}
	view := s.View()
	if !strings.Contains(view, "Dienst A") || !strings.Contains(view, "✓2") {
		t.Errorf("list view missing service/status: %q", view)
	}

	// enter opens detail (loading)
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	s = ns.(servicesScreen)
	if !s.inDetail || !s.detailLoading {
		t.Fatalf("enter did not start detail load: inDetail=%v loading=%v", s.inDetail, s.detailLoading)
	}

	// detail loaded
	ns, _ = s.Update(detailLoadedMsg{
		order:  []model.Cue{{Name: "Welkom"}, {Type: "text"}},
		empty:  false,
		roster: []rosterLine{{Role: "Piano", Person: "Lid 17", Status: "accepted"}},
	})
	s = ns.(servicesScreen)
	if s.detailLoading {
		t.Fatal("still loading detail")
	}
	dv := s.View()
	for _, want := range []string{"Orde van dienst", "Welkom", "(text)", "Rooster", "Piano", "Lid 17"} {
		if !strings.Contains(dv, want) {
			t.Errorf("detail view missing %q\n%s", want, dv)
		}
	}

	// back to list
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyLeft})
	s = ns.(servicesScreen)
	if s.inDetail {
		t.Error("left did not return to list")
	}
}

func TestStatusSymbolWaitingIsQuestionMark(t *testing.T) {
	// anyone not accepted/declined (waiting, or an empty/absent status) -> "?"
	for _, s := range []string{"waiting", "", "pending", "invited"} {
		if got := statusSymbol(s); got != "?" {
			t.Errorf("statusSymbol(%q) = %q, want ?", s, got)
		}
	}
	if statusSymbol("accepted") != "✓" || statusSymbol("declined") != "✗" {
		t.Error("accepted/declined symbols changed unexpectedly")
	}
	if got := statusCounts(model.RoleStatus{Accepted: 2, Waiting: 1, Declined: 0}); !strings.Contains(got, "?1") {
		t.Errorf("counts = %q, want a ?1 for waiting", got)
	}
}

func TestServicesEmptyOrderNote(t *testing.T) {
	s := servicesScreen{deps: testDeps(), inDetail: true, selected: model.Service{Name: "X"}, orderEmpty: true}
	if !strings.Contains(s.View(), "kandidaat voor voorbeeld-orde") {
		t.Error("empty order note missing")
	}
}
