package factory

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy/validator"
)

// ValidatorFactory builds the default Validator.
type ValidatorFactory interface {
	CreatePolicyValidator() validator.Validator
}

type validatorFactory struct{}

// NewValidatorFactory returns the default ValidatorFactory implementation.
func NewValidatorFactory() ValidatorFactory {
	return &validatorFactory{}
}

func (f *validatorFactory) CreatePolicyValidator() validator.Validator {
	return validator.NewEngine()
}
