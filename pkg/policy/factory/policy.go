// Package factory groups the small, composition-root-friendly constructors
// that wire the domain, validator and evaluator packages together.
//
// The factories are thin on purpose: each one returns an interface so that
// consumers can inject custom implementations (e.g. a [condition.Evaluator]
// that understands domain-specific operators, or a [validator.Validator]
// with different thresholds) without changing call sites.
//
//   - [PolicyFactory] builds [policy.Policy] and [policy.Statement] with
//     the domain's fail-fast semantics.
//   - [ValidatorFactory] builds the default [validator.Validator].
//   - [ConditionFactory] builds the default [condition.Evaluator] and
//     [condition.PatternMatcher], and also satisfies
//     [evaluator.ConditionProvider] so it can be injected directly into
//     the engine.
//   - [EvaluatorFactory] builds the policy [evaluator.Evaluator] wired
//     with a [ConditionFactory].
package factory

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// PolicyFactory builds [policy.Policy] and [policy.Statement] aggregates
// applying the domain fail-fast validations. The factory is stateless and
// safe for concurrent use.
type PolicyFactory interface {
	// CreatePolicy builds a Policy with the given id, name and
	// statements. See [policy.NewPolicy] for the validation rules.
	CreatePolicy(id, name string, statements ...policy.Statement) (policy.Policy, error)

	// CreateStatement builds a Statement with the given id, effect,
	// actions and resources. See [policy.NewStatement] for the
	// validation rules.
	CreateStatement(id string, effect policy.Effect, actions []policy.Action, resources []policy.Resource) (policy.Statement, error)
}

type policyFactory struct{}

// NewPolicyFactory returns the default [PolicyFactory] implementation.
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
