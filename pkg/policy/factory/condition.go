package factory

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy/evaluator/condition"
)

// ConditionFactory builds condition-level evaluators and also satisfies
// evaluator.ConditionProvider, acting as the provider consumed by the policy
// Engine.
type ConditionFactory interface {
	GetEvaluator() condition.Evaluator
	GetPatternMatcher() condition.PatternMatcher
	CreateStringEvaluator() *condition.StringEvaluator
	CreateNumericEvaluator() *condition.NumericEvaluator
	CreateDateEvaluator() *condition.DateEvaluator
	CreateBoolEvaluator() *condition.BoolEvaluator
}

type conditionFactory struct{}

// NewConditionFactory returns the default ConditionFactory implementation.
func NewConditionFactory() ConditionFactory {
	return &conditionFactory{}
}

func (f *conditionFactory) GetEvaluator() condition.Evaluator {
	return condition.NewComposite()
}

func (f *conditionFactory) GetPatternMatcher() condition.PatternMatcher {
	return condition.NewRegexMatcher()
}

func (f *conditionFactory) CreateStringEvaluator() *condition.StringEvaluator {
	return condition.NewStringEvaluator(f.GetPatternMatcher())
}

func (f *conditionFactory) CreateNumericEvaluator() *condition.NumericEvaluator {
	return condition.NewNumericEvaluator()
}

func (f *conditionFactory) CreateDateEvaluator() *condition.DateEvaluator {
	return condition.NewDateEvaluator()
}

func (f *conditionFactory) CreateBoolEvaluator() *condition.BoolEvaluator {
	return condition.NewBoolEvaluator()
}
