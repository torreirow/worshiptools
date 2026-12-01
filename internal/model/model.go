// Package model holds the domain types shared across the wst clients and TUI.
package model

import "strings"

// Service is a trimmed view of a WorshipTools service from the REST (Solr) index.
type Service struct {
	ID    string
	Name  string
	Type  string
	Times []string // ISO datetimes; Times[0] is the service moment
	Roles RoleStatus
}

// RoleStatus holds the assignment-status counts reported by the REST index.
type RoleStatus struct {
	Accepted int
	Waiting  int
	Declined int
}

// Member is a person in the account's member list.
type Member struct {
	ID        string
	FirstName string
	LastName  string
}

// Name returns the member's full name ("First Last"), trimmed.
func (m Member) Name() string {
	return strings.TrimSpace(strings.TrimSpace(m.FirstName) + " " + strings.TrimSpace(m.LastName))
}

// Cue is one entry in a service's order of service (one element of data.cues).
type Cue struct {
	Order int
	Name  string
	Type  string
}

// Assignment is a person assigned to a role on a service, read from the
// Firestore `people` subcollection.
type Assignment struct {
	ID     string // Firestore document id
	User   string // person uuid
	Role   string // role uuid
	Status string // accepted | declined | waiting
}
