// Package condition provides the building blocks used by the policy engine
// to evaluate [policy.Condition] values and to match actions/resources
// against their statement patterns.
//
// The package exposes two small abstractions:
//
//   - [Evaluator] decides whether a Condition matches a request context;
//     [Composite] is the default implementation and dispatches to the
//     operator-specific evaluators ([StringEvaluator], [NumericEvaluator],
//     [DateEvaluator], [BoolEvaluator]).
//   - [PatternMatcher] reports whether a concrete input matches a pattern;
//     [RegexMatcher] is the default implementation and treats `*` as the
//     wildcard character.
//
// New operators or pattern syntaxes can be added by supplying a custom
// implementation of the interfaces to the evaluator through a
// [evaluator.ConditionProvider].
package condition

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// Evaluator decides whether a [policy.Condition] matches the attributes
// carried by the request context.
//
// Implementations are expected to return false (not panic) when the
// requested attribute is missing or has an incompatible type.
type Evaluator interface {
	// Evaluate reports whether condition matches the given context.
	Evaluate(condition policy.Condition, context map[string]interface{}) bool
}
