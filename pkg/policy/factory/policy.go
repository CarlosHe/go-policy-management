package factory

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// PolicyFactory builds Policy and Statement aggregates applying the domain
// fail-fast validations.
type PolicyFactory interface {
	CreatePolicy(id, name string, statements ...policy.Statement) (policy.Policy, error)
	CreateStatement(id string, effect policy.Effect, actions []policy.Action, resources []policy.Resource) (policy.Statement, error)
}

type policyFactory struct{}

// NewPolicyFactory returns the default PolicyFactory implementation.
func NewPolicyFactory() PolicyFactory {
	return &policyFactory{}
}

func (f *policyFactory) CreatePolicy(id, name string, statements ...policy.Statement) (policy.Policy, error) {
	return policy.NewPolicy(id, name, statements...)
}

func (f *policyFactory) CreateStatement(id string, effect policy.Effect, actions []policy.Action, resources []policy.Resource) (policy.Statement, error) {
	s, err := policy.NewStatement(id, effect, actions, resources)
	if err != nil {
		return policy.Statement{}, err
	}
	s.ID = id
	return s, nil
}
