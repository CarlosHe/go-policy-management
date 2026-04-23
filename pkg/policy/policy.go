package policy

import "time"

const (
	PolicyVersion = "2023-01-01"
)

type Policy struct {
	Version     string      `json:"version"`
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Statements  []Statement `json:"statements"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at,omitempty"`
}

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
