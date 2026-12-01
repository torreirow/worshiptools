package upload

import (
	"context"
	"errors"
	"testing"

	"github.com/torreirow/worshiptools/internal/model"
	"github.com/torreirow/worshiptools/internal/roster"
)

func ptr(s string) *string { return &s }

func sampleEntries() []roster.Entry {
	return []roster.Entry{
		{
			Date:      "2026-09-13",
			ServiceID: ptr("svc1"),
			Assignments: []roster.Assignment{
				{Team: "Worship Team", Role: "Piano", Persons: []string{"Lid 17"}},
				{Team: "Tech Team", Role: "Media", Persons: []string{"NOT_FOUND: Xyz", "Lid 07"}},
			},
		},
		{
			Date:      "2026-09-20",
			ServiceID: nil, // no service id
			Assignments: []roster.Assignment{
				{Team: "Ghost Team", Role: "X", Persons: []string{"A"}},
			},
		},
	}
}

var (
	sampleMembers = map[string]string{"Lid 17": "m1", "Lid 07": "m2"}
	sampleRoles   = map[string]map[string]string{
		"Worship Team": {"Piano": "r1"},
		"Tech Team":    {"Media": "r2"},
	}
)

func TestBuildPlan(t *testing.T) {
	plan := BuildPlan(sampleEntries(), sampleMembers, sampleRoles)
	if len(plan.Items) != 2 {
		t.Fatalf("want 2 items, got %d", len(plan.Items))
	}

	it0 := plan.Items[0]
	if it0.ServiceID != "svc1" {
		t.Errorf("item0 service id = %q", it0.ServiceID)
	}
	if it0.Assignments[0].RoleID != "r1" || it0.Assignments[0].People[0].ID != "m1" {
		t.Errorf("Piano/Lid 17 not resolved: %+v", it0.Assignments[0])
	}
	// Media: NOT_FOUND person is an issue; Lid 07 resolves.
	media := it0.Assignments[1]
	if media.RoleID != "r2" || media.People[0].Err == "" || media.People[1].ID != "m2" {
		t.Errorf("Media assignment wrong: %+v", media)
	}
	if it0.OK() {
		t.Error("item0 should have issues (NOT_FOUND person)")
	}

	it1 := plan.Items[1]
	if it1.OK() {
		t.Error("item1 should have issues (no service id + unknown team)")
	}
	if it1.Assignments[0].Err == "" {
		t.Error("Ghost Team should carry an error")
	}

	if got := plan.Assignable(); got != 2 { // Lid 17 + Lid 07
		t.Errorf("Assignable = %d, want 2", got)
	}
}

type fakeAssigner struct{ calls []string }

func (f *fakeAssigner) Assign(_ context.Context, svc, user, role string) (string, error) {
	f.calls = append(f.calls, svc+"/"+user+"/"+role)
	return "asg", nil
}

type fakeMeta struct{ calls int }

func (f *fakeMeta) UpdateServiceMetadata(_ context.Context, _, _, _ string) error {
	f.calls++
	return nil
}

type fakeReader struct {
	byService map[string][]model.Assignment
	err       error
}

func (f *fakeReader) Assignments(_ context.Context, serviceID string) ([]model.Assignment, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.byService[serviceID], nil
}

func TestExecuteSkipsExistingAssignments(t *testing.T) {
	plan := BuildPlan(sampleEntries(), sampleMembers, sampleRoles)
	assigner := &fakeAssigner{}
	reader := &fakeReader{byService: map[string][]model.Assignment{
		"svc1": {{User: "m1", Role: "r1", Status: "accepted"}},
	}}

	res := Execute(context.Background(), plan, func(int) bool { return true }, assigner, nil,
		ExecOptions{Existing: reader})

	if res.TotalAssigned != 1 || res.TotalSkippedExisting != 1 {
		t.Errorf("result = %+v, want 1 assigned / 1 skipped existing", res)
	}
	if len(assigner.calls) != 1 || assigner.calls[0] != "svc1/m2/r2" {
		t.Errorf("existing pair must not be POSTed again: calls = %v", assigner.calls)
	}
}

func TestExecuteRefusesToPostWhenExistingReadFails(t *testing.T) {
	plan := BuildPlan(sampleEntries(), sampleMembers, sampleRoles)
	assigner := &fakeAssigner{}
	reader := &fakeReader{err: errors.New("firestore down")}

	res := Execute(context.Background(), plan, func(int) bool { return true }, assigner, nil,
		ExecOptions{Existing: reader})

	if len(assigner.calls) != 0 || res.TotalAssigned != 0 {
		t.Errorf("must not POST when existing assignments cannot be read: calls = %v result = %+v", assigner.calls, res)
	}
	if res.TotalErrors == 0 {
		t.Error("expected an error for the unreadable service")
	}
}

func TestExecuteApprovedOnly(t *testing.T) {
	plan := BuildPlan(sampleEntries(), sampleMembers, sampleRoles)
	assigner := &fakeAssigner{}
	meta := &fakeMeta{}

	// approve only item 0
	res := Execute(context.Background(), plan, func(i int) bool { return i == 0 }, assigner, meta, ExecOptions{WriteMetadata: true})

	if res.TotalAssigned != 2 || res.Skipped != 1 {
		t.Errorf("result = %+v", res)
	}
	if len(assigner.calls) != 2 {
		t.Errorf("assign calls = %v", assigner.calls)
	}
	if assigner.calls[0] != "svc1/m1/r1" || assigner.calls[1] != "svc1/m2/r2" {
		t.Errorf("wrong assign args: %v", assigner.calls)
	}
	if meta.calls != 1 {
		t.Errorf("metadata calls = %d, want 1", meta.calls)
	}
}

func TestExecuteNoneApproved(t *testing.T) {
	plan := BuildPlan(sampleEntries(), sampleMembers, sampleRoles)
	assigner := &fakeAssigner{}
	res := Execute(context.Background(), plan, func(int) bool { return false }, assigner, nil, ExecOptions{})
	if len(assigner.calls) != 0 {
		t.Errorf("dry-run should write nothing, got %v", assigner.calls)
	}
	if res.Skipped != 2 || res.TotalAssigned != 0 {
		t.Errorf("result = %+v", res)
	}
}
