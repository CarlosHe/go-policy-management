// Package validator provides structural validation of already-built
// [policy.Policy] aggregates.
//
// Whereas the fail-fast constructors in the policy package protect against
// invalid inputs at creation time, the validator is intended for policies
// loaded from external sources (JSON, database, API payloads) where all
// fields may be populated independently of the domain rules. It reports
// every problem it finds as a [ValidationError] instead of returning on the
// first failure, so callers can present a complete list of issues.
//
// The entry point is [Validator], implemented by [Engine]. The engine
// composes three stateless rule objects — [PolicyFieldsValidator],
// [StatementValidator] and [ConditionValidator] — whose thresholds (maximum
// number of statements, actions, resources, conditions) can be tuned by
// instantiating them directly when a use case needs different limits.
package validator

import "github.com/CarlosHe/go-policy-management/pkg/policy"

// Validator validates a full [policy.Policy] aggregate and returns every
// detected [ValidationError]. An empty slice means the policy is valid.
type Validator interface {
	// Validate inspects p and returns a slice with every detected
	// issue.
	Validate(policy policy.Policy) []ValidationError
}

// Engine is the default [Validator] implementation. It composes the
// policy-level, statement-level and condition-level rule objects and runs
// them in order, accumulating the returned errors.
type Engine struct {
	policyFieldsRule *PolicyFieldsValidator
	statementRule    *StatementValidator
	conditionRule    *ConditionValidator
}

// NewEngine builds an [Engine] wired with the default rule set and the
// default thresholds. Callers that need custom thresholds can instantiate
// [PolicyFieldsValidator], [StatementValidator] or [ConditionValidator]
// directly and compose their own validator.
func NewEngine() *Engine {
	return &Engine{
		policyFieldsRule: NewPolicyFieldsValidator(),
		statementRule:    NewStatementValidator(),
		conditionRule:    NewConditionValidator(),
	}
}

// Validate runs the policy-level rules, then every statement and every
// condition, returning the accumulated [ValidationError] slice.
func (e *Engine) Validate(p policy.Policy) []ValidationError {
	errors := e.policyFieldsRule.ValidateFields(p)

	for i, statement := range p.Statements {
		errors = append(errors, e.statementRule.ValidateStatement(statement, i)...)
		for j, condition := range statement.Conditions {
			errors = append(errors, e.conditionRule.ValidateCondition(condition, i, j)...)
		}
	}

	return errors
}
