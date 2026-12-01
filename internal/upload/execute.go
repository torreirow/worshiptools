package upload

import (
	"context"
	"fmt"

	"github.com/torreirow/worshiptools/internal/model"
)

// Assigner performs the role-assignment write (POST people).
type Assigner interface {
	Assign(ctx context.Context, serviceID, userID, roleID string) (string, error)
}

// AssignmentReader reads the current role assignments for a service. Execute
// uses it to skip pairs that already exist: re-POSTing an existing person+role
// overwrites the assignment and clears its accepted/declined status.
type AssignmentReader interface {
	Assignments(ctx context.Context, serviceID string) ([]model.Assignment, error)
}

// MetadataWriter performs the service name/notes write (Firestore PATCH).
type MetadataWriter interface {
	UpdateServiceMetadata(ctx context.Context, serviceID, name, notes string) error
}

// ExecOptions control an execution.
type ExecOptions struct {
	WriteMetadata bool             // also PATCH service name + notes
	Existing      AssignmentReader // current assignments; required to avoid clearing statuses
}

// ItemResult is the outcome for one item.
type ItemResult struct {
	ServiceID       string
	Assigned        int
	SkippedExisting int // person+role pairs that already existed and were left untouched
	Errors          []string
	Skipped         bool
}

// ExecResult aggregates an execution.
type ExecResult struct {
	Items                []ItemResult
	TotalAssigned        int
	TotalSkippedExisting int
	TotalErrors          int
	Skipped              int
}

// Execute POSTs the resolved assignments for every approved item. approved(i)
// decides whether item i is included. It never writes for unapproved items, and
// only writes resolved (person,role) pairs. meta may be nil.
func Execute(ctx context.Context, plan *Plan, approved func(i int) bool, assigner Assigner, meta MetadataWriter, opts ExecOptions) *ExecResult {
	res := &ExecResult{}
	for i, item := range plan.Items {
		if approved != nil && !approved(i) {
			res.Items = append(res.Items, ItemResult{ServiceID: item.ServiceID, Skipped: true})
			res.Skipped++
			continue
		}
		ir := ItemResult{ServiceID: item.ServiceID}
		if item.ServiceID == "" {
			ir.Errors = append(ir.Errors, "no service_id; skipped")
			res.TotalErrors++
			res.Items = append(res.Items, ir)
			continue
		}

		if opts.WriteMetadata && meta != nil {
			if err := meta.UpdateServiceMetadata(ctx, item.ServiceID, item.ServiceName, item.Notes); err != nil {
				ir.Errors = append(ir.Errors, fmt.Sprintf("metadata: %v", err))
				res.TotalErrors++
			}
		}

		existing := map[string]bool{}
		if opts.Existing != nil {
			as, err := opts.Existing.Assignments(ctx, item.ServiceID)
			if err != nil {
				// Refuse to POST blind: an existing assignment would lose its
				// accepted/declined status if it were written again.
				ir.Errors = append(ir.Errors, fmt.Sprintf("read existing assignments: %v; no assignments written", err))
				res.TotalErrors++
				res.Items = append(res.Items, ir)
				continue
			}
			for _, a := range as {
				existing[a.User+"\x00"+a.Role] = true
			}
		}

		for _, a := range item.Assignments {
			if a.RoleID == "" {
				continue
			}
			for _, p := range a.People {
				if p.ID == "" {
					continue
				}
				if existing[p.ID+"\x00"+a.RoleID] {
					ir.SkippedExisting++
					res.TotalSkippedExisting++
					continue
				}
				if _, err := assigner.Assign(ctx, item.ServiceID, p.ID, a.RoleID); err != nil {
					ir.Errors = append(ir.Errors, fmt.Sprintf("%s/%s %s: %v", a.Team, a.Role, p.Name, err))
					res.TotalErrors++
					continue
				}
				ir.Assigned++
				res.TotalAssigned++
			}
		}
		res.Items = append(res.Items, ir)
	}
	return res
}
