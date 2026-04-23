package policy

type Statement struct {
	ID         string      `json:"id,omitempty"`
	Effect     Effect      `json:"effect"`
	Actions    []Action    `json:"actions"`
	Resources  []Resource  `json:"resources"`
	Conditions []Condition `json:"conditions,omitempty"`
}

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
