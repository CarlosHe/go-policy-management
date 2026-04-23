package evaluator

import (
	"fmt"
	"time"

	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// matcher walks the policy set, decides which statements apply to the
// incoming Request and produces the evaluation Result.
//
// It is kept unexported on purpose: callers interact with the evaluator
// through [Engine], and matcher is an implementation detail that can evolve
// without breaking the public API.
type matcher struct {
	conditionProvider ConditionProvider
}

// newMatcher builds a matcher backed by the given ConditionProvider.
func newMatcher(conditionProvider ConditionProvider) *matcher {
	return &matcher{conditionProvider: conditionProvider}
}

// match returns the evaluation [Result] of req against the given policy set.
//
// The walk follows IAM-like semantics: Deny short-circuits, Allow keeps
// scanning so that a later Deny can still override it, and the default
// outcome is Deny.
func (m *matcher) match(req Request, policies []policy.Policy) Result {
	result := Result{
		Allowed:     false,
		EvaluatedAt: time.Now().UTC(),
	}
	if len(policies) == 0 {
		result.Reason = "No policies defined"
		return result
	}
	for _, p := range policies {
		for _, statement := range p.Statements {
			if m.matchStatement(req, statement) {
				if statement.Effect == policy.Allow {
					result.Allowed = true
					result.Reason = fmt.Sprintf("Allowed by policy %s, statement %s", p.ID, statement.ID)
					result.MatchedRules = append(result.MatchedRules, statement.ID)
				} else if statement.Effect == policy.Deny {
					result.Allowed = false
					result.Reason = fmt.Sprintf("Denied by policy %s, statement %s", p.ID, statement.ID)
					result.MatchedRules = append(result.MatchedRules, statement.ID)
					return result
				}
			}
		}
	}

	return result
}

// matchStatement reports whether statement applies to req. A Statement
// applies when at least one Action and at least one Resource match (through
// the configured pattern matcher) and every Condition evaluates to true.
func (m *matcher) matchStatement(req Request, statement policy.Statement) bool {
	actionMatched := false
	for _, action := range statement.Actions {
		if m.conditionProvider.GetPatternMatcher().MatchesPattern(string(req.Action), string(action)) {
			actionMatched = true
			break
		}
	}
	if !actionMatched {
		return false
	}

	resourceMatched := false
	for _, resource := range statement.Resources {
		if m.conditionProvider.GetPatternMatcher().MatchesPattern(string(req.Resource), string(resource)) {
			resourceMatched = true
			break
		}
	}
	if !resourceMatched {
		return false
	}
	for _, condition := range statement.Conditions {
		if !m.conditionProvider.GetEvaluator().Evaluate(condition, req.Context) {
			return false
		}
	}
	return true
}
