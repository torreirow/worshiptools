package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/torreirow/worshiptools/internal/api"
	"github.com/torreirow/worshiptools/internal/model"
	"github.com/torreirow/worshiptools/internal/roster"
	"github.com/torreirow/worshiptools/internal/upload"
)

func reviewPlan() *upload.Plan {
	sid := "svc1"
	entries := []roster.Entry{
		{Date: "2026-09-13", ServiceID: &sid, Assignments: []roster.Assignment{
			{Team: "Worship Team", Role: "Piano", Persons: []string{"Lid 17"}},
		}},
		{Date: "2026-09-20", ServiceID: nil, Assignments: []roster.Assignment{
			{Team: "Worship Team", Role: "Piano", Persons: []string{"Lid 17"}},
		}},
	}
	members := map[string]string{"Lid 17": "m1"}
	roles := map[string]map[string]string{"Worship Team": {"Piano": "r1"}}
	return upload.BuildPlan(entries, members, roles)
}

func TestReviewLookupHelpers(t *testing.T) {
	members := []model.Member{
		{ID: "m1", FirstName: "Lid 17", LastName: ""},
		{ID: "m2", FirstName: "Lid 23", LastName: ""},
	}
	mem := memberLookup(members)
	if mem["Lid 17"] != "m1" || mem["Lid 23"] != "m2" {
		t.Errorf("memberLookup = %v", mem)
	}

	roles := roleLookup(map[string]api.RoleInfo{
		"r1": {Team: "Worship Team", Role: "Piano"},
		"r2": {Team: "Tech Team", Role: "Media"},
	})
	if roles["Worship Team"]["Piano"] != "r1" || roles["Tech Team"]["Media"] != "r2" {
		t.Errorf("roleLookup = %v", roles)
	}

	svcMap := buildServiceMap([]model.Service{
		{ID: "a", Name: "A", Times: []string{"2026-09-13T10:00"}},
		{ID: "b", Name: "B", Times: []string{"2026-09-13T18:00"}}, // same date
		{ID: "c", Name: "C", Times: nil},                          // no time -> skipped
	})
	if len(svcMap["2026-09-13"]) != 2 {
		t.Errorf("service map for date = %v", svcMap["2026-09-13"])
	}
	if _, ok := svcMap[""]; ok {
		t.Error("service without a time should be skipped")
	}
}

func TestResolveServiceIDs(t *testing.T) {
	existing := "existing"
	entries := []roster.Entry{
		{Date: "2026-10-04", ServiceID: nil},
		{Date: "2026-10-11", ServiceID: &existing}, // already set -> unchanged
		{Date: "2026-10-18", ServiceID: nil},       // no match in map -> stays nil
	}
	svcMap := map[string][]roster.ServiceRef{"2026-10-04": {{ID: "new1"}}}
	resolveServiceIDs(entries, svcMap)

	if entries[0].ServiceID == nil || *entries[0].ServiceID != "new1" {
		t.Errorf("entry0 not resolved: %v", entries[0].ServiceID)
	}
	if *entries[1].ServiceID != "existing" {
		t.Error("entry1 (already set) must not change")
	}
	if entries[2].ServiceID != nil {
		t.Error("entry2 has no matching service, should stay nil")
	}
}

func TestReviewCreateMissingFlow(t *testing.T) {
	sid := "svc1"
	entries := []roster.Entry{
		{Date: "2026-09-13", ServiceID: &sid, Assignments: []roster.Assignment{
			{Team: "Worship Team", Role: "Piano", Persons: []string{"Lid 17"}}}},
		{Date: "2026-10-04", ServiceID: nil, ServiceName: "Team 1 - Lid 31", Assignments: []roster.Assignment{
			{Team: "Worship Team", Role: "Piano", Persons: []string{"Lid 17"}}}}, // missing service
	}
	mem := map[string]string{"Lid 17": "m1"}
	roles := map[string]map[string]string{"Worship Team": {"Piano": "r1"}}
	services := []model.Service{{ID: "tmpl", Name: "Sept dienst", Times: []string{"2026-09-06T10:00"}}}

	s := newReviewScreen(testDeps()).(reviewScreen)
	ns, _ := s.Update(reviewLoadedMsg{
		plan: upload.BuildPlan(entries, mem, roles), entries: entries,
		members: mem, roles: roles, services: services,
	})
	s = ns.(reviewScreen)
	if s.missingCount() != 1 {
		t.Fatalf("missingCount = %d, want 1", s.missingCount())
	}

	// c -> template picker
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	s = ns.(reviewScreen)
	if s.mode != modeCreateTemplate || !strings.Contains(s.View(), "Sept dienst") {
		t.Fatalf("c did not open template picker (mode=%v)", s.mode)
	}

	// enter -> confirm
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyEnter})
	s = ns.(reviewScreen)
	if s.mode != modeCreateConfirm || !strings.Contains(s.View(), "LIVE") {
		t.Fatal("no live-write confirm for create")
	}

	// y -> executing (returns the create command)
	ns, cmd := s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	s = ns.(reviewScreen)
	if s.mode != modeCreateExecuting || cmd == nil {
		t.Error("y should begin creating missing services")
	}
}

func TestReviewApproveInitAndToggle(t *testing.T) {
	s := newReviewScreen(testDeps()).(reviewScreen)

	ns, _ := s.Update(reviewLoadedMsg{plan: reviewPlan()})
	s = ns.(reviewScreen)
	if s.mode != modeReview {
		t.Fatalf("mode = %v, want review", s.mode)
	}
	// item0 is clean -> pre-approved; item1 has no service_id -> not approved
	if !s.approved[0] || s.approved[1] {
		t.Errorf("pre-approval wrong: %v", s.approved)
	}

	// space toggles the current item off
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" ")})
	s = ns.(reviewScreen)
	if s.approved[0] {
		t.Error("space did not toggle item0 off")
	}

	// item1 has no service yet -> its own label, not a generic "probleem"
	if !strings.Contains(s.reviewView(), "dienst bestaat nog niet") {
		t.Error("review view should flag the missing-service item distinctly")
	}
}

func TestItemFlag(t *testing.T) {
	ok := upload.ItemPlan{ServiceID: "svc"}
	if got := itemFlag(ok); !strings.Contains(got, "ok") {
		t.Errorf("ok flag = %q", got)
	}
	missing := upload.ItemPlan{MissingService: true}
	if got := itemFlag(missing); !strings.Contains(got, "dienst bestaat nog niet") || strings.Contains(got, "probleem") {
		t.Errorf("missing flag = %q", got)
	}
	both := upload.ItemPlan{MissingService: true, Issues: []string{"x", "y"}}
	if got := itemFlag(both); !strings.Contains(got, "dienst bestaat nog niet") || !strings.Contains(got, "2 probleem") {
		t.Errorf("missing+issues flag = %q", got)
	}
	issues := upload.ItemPlan{ServiceID: "svc", Issues: []string{"x"}}
	if got := itemFlag(issues); !strings.Contains(got, "1 probleem") || strings.Contains(got, "dienst bestaat") {
		t.Errorf("issues flag = %q", got)
	}
}

func TestReviewConfirmFlow(t *testing.T) {
	s := newReviewScreen(testDeps()).(reviewScreen)
	ns, _ := s.Update(reviewLoadedMsg{plan: reviewPlan()})
	s = ns.(reviewScreen)

	// x -> confirm
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	s = ns.(reviewScreen)
	if s.mode != modeConfirm {
		t.Fatalf("x did not enter confirm mode")
	}
	if !strings.Contains(s.View(), "LIVE") {
		t.Error("confirm view must warn about a live write")
	}

	// n cancels back to review
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	s = ns.(reviewScreen)
	if s.mode != modeReview {
		t.Error("n did not cancel back to review")
	}

	// x then y begins execution (returns a command)
	ns, _ = s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	s = ns.(reviewScreen)
	ns, cmd := s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	s = ns.(reviewScreen)
	if s.mode != modeExecuting || cmd == nil {
		t.Error("y should begin execution with a command")
	}
}

func TestReviewDoneView(t *testing.T) {
	s := newReviewScreen(testDeps()).(reviewScreen)
	ns, _ := s.Update(reviewExecutedMsg{result: &upload.ExecResult{
		TotalAssigned: 3, TotalErrors: 1, Skipped: 2,
		Items: []upload.ItemResult{{ServiceID: "svc1", Assigned: 3, Errors: []string{"boom"}}},
	}})
	s = ns.(reviewScreen)
	if s.mode != modeDone {
		t.Fatal("executed msg did not reach done mode")
	}
	v := s.View()
	if !strings.Contains(v, "3 toegewezen") || !strings.Contains(v, "boom") {
		t.Errorf("done view missing results:\n%s", v)
	}
}
