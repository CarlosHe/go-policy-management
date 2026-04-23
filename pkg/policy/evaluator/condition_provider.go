package evaluator

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy/evaluator/condition"
)

// ConditionProvider exposes the condition evaluator and pattern matcher used
// during policy evaluation.
type ConditionProvider interface {
	GetEvaluator() condition.Evaluator
	GetPatternMatcher() condition.PatternMatcher
}
