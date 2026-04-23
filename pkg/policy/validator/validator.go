package validator

import "github.com/CarlosHe/go-policy-management/pkg/policy"

// Validator validates a full Policy aggregate returning all detected
// ValidationError entries.
type Validator interface {
	Validate(policy policy.Policy) []ValidationError
}

// Engine is the default Validator implementation. It composes policy-level,
// statement-level and condition-level rules.
type Engine struct {
	policyFieldsRule *PolicyFieldsValidator
	statementRule    *StatementValidator
	conditionRule    *ConditionValidator
}

// NewEngine builds an Engine wired with the default rule set.
func NewEngine() *Engine {
	return &Engine{
		policyFieldsRule: NewPolicyFieldsValidator(),
		statementRule:    NewStatementValidator(),
		conditionRule:    NewConditionValidator(),
	}
}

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
