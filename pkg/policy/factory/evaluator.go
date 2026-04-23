package factory

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy"
	"github.com/CarlosHe/go-policy-management/pkg/policy/evaluator"
)

// EvaluatorFactory builds the policy Evaluator wired with the default
// condition provider.
type EvaluatorFactory interface {
	CreatePolicyEvaluator(policies ...policy.Policy) evaluator.Evaluator
}

type evaluatorFactory struct {
	conditionFactory ConditionFactory
}

// NewEvaluatorFactory returns the default EvaluatorFactory implementation.
func NewEvaluatorFactory() EvaluatorFactory {
	return &evaluatorFactory{
		conditionFactory: NewConditionFactory(),
	}
}

func (f *evaluatorFactory) CreatePolicyEvaluator(policies ...policy.Policy) evaluator.Evaluator {
	return evaluator.NewEngine(f.conditionFactory, policies...)
}
