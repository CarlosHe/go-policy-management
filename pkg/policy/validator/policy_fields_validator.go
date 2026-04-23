package validator

import (
	"fmt"

	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// PolicyFieldsValidator checks the top-level fields of a [policy.Policy]:
// ID, Name, Version, CreatedAt and the size of the Statements slice. The
// thresholds are configurable so that services with different SLAs can
// reuse the same rule object.
type PolicyFieldsValidator struct {
	// RequireID toggles validation of the policy ID. Default: true.
	RequireID bool

	// RequireName toggles validation of the policy Name. Default: true.
	RequireName bool

	// MaxStatements is the inclusive upper bound on the number of
	// statements a policy may carry. A value of 0 disables the check.
	// Default: 100.
	MaxStatements int
}

// NewPolicyFieldsValidator returns a [PolicyFieldsValidator] pre-configured
// with conservative defaults (ID required, Name required, up to 100
// statements).
func NewPolicyFieldsValidator() *PolicyFieldsValidator {
	return &PolicyFieldsValidator{
		RequireID:     true,
		RequireName:   true,
		MaxStatements: 100,
	}
}

// ValidateFields inspects the top-level fields of policy and returns one
// [ValidationError] for each problem found.
func (v *PolicyFieldsValidator) ValidateFields(policy policy.Policy) []ValidationError {
	var errors []ValidationError

	if v.RequireID && policy.ID == "" {
		errors = append(errors, ValidationError{
			Field:   "ID",
			Message: "Policy ID is required",
		})
	}

	if v.RequireName && policy.Name == "" {
		errors = append(errors, ValidationError{
			Field:   "Name",
			Message: "Policy Name is required",
		})
	}

	if policy.Version == "" {
		errors = append(errors, ValidationError{
			Field:   "Version",
			Message: "Policy Version is required",
		})
	}

	if policy.CreatedAt.IsZero() {
		errors = append(errors, ValidationError{
			Field:   "CreatedAt",
			Message: "Creation date is required",
		})
	}

	if len(policy.Statements) == 0 {
		errors = append(errors, ValidationError{
			Field:   "Statements",
			Message: "Policy must have at least one statement",
		})
	}

	if v.MaxStatements > 0 && len(policy.Statements) > v.MaxStatements {
		errors = append(errors, ValidationError{
			Field:   "Statements",
			Message: fmt.Sprintf("Policy exceeds maximum number of statements (%d)", v.MaxStatements),
		})
	}

	return errors
}
