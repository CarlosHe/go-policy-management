package evaluator

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy/evaluator/condition"
)

// ConditionProvider supplies the dependencies the policy engine needs to
// evaluate statements: a [condition.Evaluator] to resolve condition
// operators and a [condition.PatternMatcher] to match actions and resources.
//
// The factory package provides a default implementation wired with the
// built-in evaluators; callers can supply a custom provider to extend the
// evaluator with new operators or a different pattern syntax.
type ConditionProvider interface {
	// GetEvaluator returns the Evaluator used to resolve Conditions.
	GetEvaluator() condition.Evaluator

	// GetPatternMatcher returns the PatternMatcher used to match
	// actions and resources against their statement patterns.
	GetPatternMatcher() condition.PatternMatcher
}
