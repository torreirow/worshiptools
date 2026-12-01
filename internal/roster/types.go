package roster

// Assignment is one team/role with the people assigned to it. It is the shape
// assign_service.py consumes.
type Assignment struct {
	Team    string   `json:"team"`
	Role    string   `json:"role"`
	Persons []string `json:"persons"`
}

// Entry is one roster row converted to an assignments-JSON entry. ServiceID is a
// pointer so it marshals to JSON null when no service matched the date.
type Entry struct {
	Date        string       `json:"date"`
	ServiceID   *string      `json:"service_id"`
	ServiceName string       `json:"service_name"`
	Notes       string       `json:"notes"`
	Assignments []Assignment `json:"assignments"`
}

// Warning is a non-fatal issue found while converting a row.
type Warning struct {
	Date    string
	Column  string
	Message string
}

// UnknownRef is a cell value that could not be resolved to a member.
type UnknownRef struct {
	Date   string
	Column string
	Raw    string
}

// ServiceRef identifies a service found for a date.
type ServiceRef struct {
	ID   string
	Name string
}

// Result is the outcome of a conversion.
type Result struct {
	Entries  []Entry
	Warnings []Warning
	Unknown  []UnknownRef
	Renames  []string // informational: mapping keys canonicalised to the API spelling
}
