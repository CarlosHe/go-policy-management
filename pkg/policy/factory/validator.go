package factory

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy/validator"
)

// ValidatorFactory builds the default [validator.Validator] used to check
// the structural correctness of already-built policies (typically ones
// loaded from JSON or a data store).
type ValidatorFactory interface {
	// CreatePolicyValidator returns a fresh Validator. The returned
	// instance is stateless and safe for concurrent use.
	CreatePolicyValidator() validator.Validator
}

type validatorFactory struct{}

// NewValidatorFactory returns the default [ValidatorFactory] implementation.
func NewValidatorFactory() ValidatorFactory {
	return &validatorFactory{}
}

func (f *validatorFactory) CreatePolicyValidator() validator.Validator {
	return validator.NewEngine()
}
