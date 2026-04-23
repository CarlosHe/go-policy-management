package factory

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy/evaluator/condition"
)

// ConditionFactory builds condition-level evaluators and also satisfies
// [evaluator.ConditionProvider], so it can be injected directly into the
// policy engine.
//
// The CreateXxxEvaluator methods are provided for callers that want to
// reuse the built-in implementations outside the policy engine (for
// example, inside a custom [condition.Evaluator]).
type ConditionFactory interface {
	// GetEvaluator returns the [condition.Evaluator] used by the policy
	// engine to resolve conditions.
	GetEvaluator() condition.Evaluator

	// GetPatternMatcher returns the [condition.PatternMatcher] used by
	// the policy engine to match actions and resources.
	GetPatternMatcher() condition.PatternMatcher

	// CreateStringEvaluator returns the built-in string-family
	// evaluator wired with the default pattern matcher.
	CreateStringEvaluator() *condition.StringEvaluator

	// CreateNumericEvaluator returns the built-in numeric-family
	// evaluator.
	CreateNumericEvaluator() *condition.NumericEvaluator

	// CreateDateEvaluator returns the built-in date-family evaluator.
	CreateDateEvaluator() *condition.DateEvaluator

	// CreateBoolEvaluator returns the built-in boolean evaluator.
	CreateBoolEvaluator() *condition.BoolEvaluator
}

type conditionFactory struct{}

// NewConditionFactory returns the default [ConditionFactory] implementation.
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
