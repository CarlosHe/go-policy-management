package evaluator

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// Evaluator evaluates authorization requests against a set of policies.
type Evaluator interface {
	Evaluate(req Request) Result
	AddPolicy(policy policy.Policy)
}

// Engine is the default Evaluator implementation.
type Engine struct {
	policies          []policy.Policy
	conditionProvider ConditionProvider
	matcher           *matcher
}

// NewEngine builds an Engine with the given condition provider and seed policies.
func NewEngine(conditionProvider ConditionProvider, policies ...policy.Policy) *Engine {
	return &Engine{
		policies:          policies,
		conditionProvider: conditionProvider,
		matcher:           newMatcher(conditionProvider),
	}
}

func (e *Engine) AddPolicy(p policy.Policy) {
	e.policies = append(e.policies, p)
}

func (e *Engine) Evaluate(req Request) Result {
	return e.matcher.match(req, e.policies)
}
