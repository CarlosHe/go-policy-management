package validator

import (
	"fmt"

	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// StatementValidator checks an individual [policy.Statement]: Effect,
// Actions, Resources and the size bounds on each collection. All thresholds
// are configurable.
type StatementValidator struct {
	// MaxActionsPerStm is the inclusive upper bound on the number of
	// actions per statement. A value of 0 disables the check.
	// Default: 50.
	MaxActionsPerStm int

	// MaxResourcesPerStm is the inclusive upper bound on the number of
	// resources per statement. A value of 0 disables the check.
	// Default: 100.
	MaxResourcesPerStm int

	// MaxConditionsPerStm is the inclusive upper bound on the number of
	// conditions per statement. A value of 0 disables the check.
	// Default: 20.
	MaxConditionsPerStm int
}

// NewStatementValidator returns a [StatementValidator] pre-configured with
// conservative defaults (50 actions, 100 resources, 20 conditions).
func NewStatementValidator() *StatementValidator {
	return &StatementValidator{
		MaxActionsPerStm:    50,
		MaxResourcesPerStm:  100,
		MaxConditionsPerStm: 20,
	}
}

// ValidateStatement inspects statement and returns one [ValidationError]
// for each problem found. The index parameter is used to build the dotted
// field path (e.g. "Statements[3].Effect") so that callers can locate the
// offending piece of the policy.
func (v *StatementValidator) ValidateStatement(statement policy.Statement, index int) []ValidationError {
	var errors []ValidationError
	fieldPrefix := fmt.Sprintf("Statements[%d].", index)

	if statement.Effect != policy.Allow && statement.Effect != policy.Deny {
		errors = append(errors, ValidationError{
			Field:   fieldPrefix + "Effect",
			Message: "Effect must be either Allow or Deny",
		})
	}

	if len(statement.Actions) == 0 {
		errors = append(errors, ValidationError{
			Field:   fieldPrefix + "Actions",
			Message: "Statement must have at least one action",
		})
	}

	if v.MaxActionsPerStm > 0 && len(statement.Actions) > v.MaxActionsPerStm {
		errors = append(errors, ValidationError{
			Field:   fieldPrefix + "Actions",
			Message: fmt.Sprintf("Statement exceeds maximum number of actions (%d)", v.MaxActionsPerStm),
		})
	}

	if len(statement.Resources) == 0 {
		errors = append(errors, ValidationError{
			Field:   fieldPrefix + "Resources",
			Message: "Statement must have at least one resource",
		})
	}

	if v.MaxResourcesPerStm > 0 && len(statement.Resources) > v.MaxResourcesPerStm {
		errors = append(errors, ValidationError{
			Field:   fieldPrefix + "Resources",
			Message: fmt.Sprintf("Statement exceeds maximum number of resources (%d)", v.MaxResourcesPerStm),
		})
	}

	if v.MaxConditionsPerStm > 0 && len(statement.Conditions) > v.MaxConditionsPerStm {
		errors = append(errors, ValidationError{
			Field:   fieldPrefix + "Conditions",
			Message: fmt.Sprintf("Statement exceeds maximum number of conditions (%d)", v.MaxConditionsPerStm),
		})
	}

	return errors
}
