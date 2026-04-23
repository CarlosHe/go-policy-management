package validator

import (
	"fmt"

	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// ConditionValidator checks the shape of an individual [policy.Condition]:
// Operator, Key and Value presence. It does not validate the semantic
// correctness of the Value (that is the evaluator's responsibility).
type ConditionValidator struct{}

// NewConditionValidator returns a ready-to-use [ConditionValidator]. The
// validator is stateless; the constructor exists only to keep the API
// symmetrical with the other rule objects.
func NewConditionValidator() *ConditionValidator {
	return &ConditionValidator{}
}

// ValidateCondition inspects condition and returns one [ValidationError]
// for each problem found. stmIndex and condIndex are used to build the
// dotted field path (e.g. "Statements[2].Conditions[0].Key") so that
// callers can locate the offending piece of the policy.
func (v *ConditionValidator) ValidateCondition(condition policy.Condition, stmIndex, condIndex int) []ValidationError {
	var errors []ValidationError
	fieldPrefix := fmt.Sprintf("Statements[%d].Conditions[%d].", stmIndex, condIndex)

	if condition.Operator == "" {
		errors = append(errors, ValidationError{
			Field:   fieldPrefix + "Operator",
			Message: "Condition operator is required",
		})
	}

	if condition.Key == "" {
		errors = append(errors, ValidationError{
			Field:   fieldPrefix + "Key",
			Message: "Condition key is required",
		})
	}

	if condition.Value == nil {
		errors = append(errors, ValidationError{
			Field:   fieldPrefix + "Value",
			Message: "Condition value cannot be nil",
		})
	}

	return errors
}
