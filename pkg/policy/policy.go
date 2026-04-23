package policy

import "time"

// PolicyVersion is the schema version embedded in every Policy created by
// [NewPolicy]. It is written to the `version` JSON field and checked by the
// validator.
const PolicyVersion = "2023-01-01"

// Policy is the aggregate root of the domain. It groups one or more
// Statements under a stable identifier and a schema Version. The Policy
// itself does not carry any authorization logic — evaluation is delegated to
// the evaluator package, which consumes a slice of Policies.
type Policy struct {
	// Version is the schema version this Policy conforms to. It is set
	// to [PolicyVersion] by [NewPolicy].
	Version string `json:"version"`

	// ID is the stable identifier of the Policy.
	ID string `json:"id"`

	// Name is a human-readable label.
	Name string `json:"name"`

	// Description is an optional free-text description.
	Description string `json:"description,omitempty"`

	// Statements holds the rules the Policy applies. It must contain at
	// least one element for the Policy to be valid.
	Statements []Statement `json:"statements"`

	// CreatedAt is the UTC creation timestamp, populated by
	// [NewPolicy].
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the UTC timestamp of the last modification. It is
	// omitted from the JSON payload when zero.
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// NewPolicy builds a Policy applying fail-fast validation. It returns an
// [Error] with [ErrCodeInvalidArgument] when id or name is empty or when no
// statements are provided.
//
// CreatedAt is set to time.Now().UTC() and Version is set to
// [PolicyVersion]. Callers that need to model an UpdatedAt value should set
// it on the returned aggregate.
func NewPolicy(id, name string, statements ...Statement) (Policy, error) {
	if id == "" {
		return Policy{}, NewError(ErrCodeInvalidArgument, "policy id is required")
	}
	if name == "" {
		return Policy{}, NewError(ErrCodeInvalidArgument, "policy name is required")
	}
	if len(statements) == 0 {
		return Policy{}, NewError(ErrCodeInvalidArgument, "policy must have at least one statement")
	}
	return Policy{
		Version:    PolicyVersion,
		ID:         id,
		Name:       name,
		Statements: statements,
		CreatedAt:  time.Now().UTC(),
	}, nil
}
