package policy

// Statement is the unit of authorization within a Policy. It grants (when
// Effect is [Allow]) or revokes (when Effect is [Deny]) permission to
// perform Actions over Resources, optionally constrained by Conditions.
//
// During evaluation a Statement matches a request when at least one Action
// and at least one Resource match the request (using the configured pattern
// matcher) and every Condition evaluates to true.
type Statement struct {
	// ID is an optional stable identifier used when reporting matched
	// rules in the evaluation Result.
	ID string `json:"id,omitempty"`

	// Effect declares whether a match grants or revokes access.
	Effect Effect `json:"effect"`

	// Actions lists the operations covered by this Statement.
	Actions []Action `json:"actions"`

	// Resources lists the targets covered by this Statement.
	Resources []Resource `json:"resources"`

	// Conditions are additional constraints that must all evaluate to
	// true for the Statement to match.
	Conditions []Condition `json:"conditions,omitempty"`
}

// NewStatement builds a Statement applying fail-fast validation. It returns
// an [Error] with [ErrCodeInvalidArgument] when:
//
//   - effect is neither [Allow] nor [Deny];
//   - actions is empty;
//   - resources is empty.
//
// Conditions can be appended after construction; use [NewCondition] to build
// them with the same fail-fast guarantees.
func NewStatement(id string, effect Effect, actions []Action, resources []Resource) (Statement, error) {
	if effect != Allow && effect != Deny {
		return Statement{}, NewError(ErrCodeInvalidArgument, "statement effect must be Allow or Deny")
	}
	if len(actions) == 0 {
		return Statement{}, NewError(ErrCodeInvalidArgument, "statement must have at least one action")
	}
	if len(resources) == 0 {
		return Statement{}, NewError(ErrCodeInvalidArgument, "statement must have at least one resource")
	}
	return Statement{
		ID:        id,
		Effect:    effect,
		Actions:   actions,
		Resources: resources,
	}, nil
}
