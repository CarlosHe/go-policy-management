package factory

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy"
	"github.com/CarlosHe/go-policy-management/pkg/policy/evaluator"
)

// EvaluatorFactory builds the policy [evaluator.Evaluator] wired with the
// default [ConditionFactory].
type EvaluatorFactory interface {
	// CreatePolicyEvaluator returns an Evaluator seeded with the given
	// policies. Additional policies can be registered later through
	// [evaluator.Evaluator.AddPolicy].
	CreatePolicyEvaluator(policies ...policy.Policy) evaluator.Evaluator
}

type evaluatorFactory struct {
	conditionFactory ConditionFactory
}

// NewEvaluatorFactory returns the default [EvaluatorFactory] implementation,
// pre-wired with the default [ConditionFactory]. Callers that need a
// custom condition provider can build the engine directly via
// [evaluator.NewEngine].
func NewEvaluatorFactory() EvaluatorFactory {
	return &evaluatorFactory{
		conditionFactory: NewConditionFactory(),
	}
}

func (f *evaluatorFactory) CreatePolicyEvaluator(policies ...policy.Policy) evaluator.Evaluator {
	return evaluator.NewEngine(f.conditionFactory, policies...)
}
