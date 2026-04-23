package evaluator

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// Request is the input of [Evaluator.Evaluate]. It describes who is trying
// to do what, on which resource, and under which contextual attributes.
type Request struct {
	// Principal identifies the caller (e.g. user ID, service name). It
	// is propagated to the Result but is not used by the built-in
	// matchers; custom condition evaluators can read it via
	// Context if needed.
	Principal string

	// Action is the operation the caller is attempting.
	Action policy.Action

	// Resource is the target of the operation.
	Resource policy.Resource

	// Context carries the attributes consumed by Conditions at
	// evaluation time, keyed by [policy.ConditionKey].
	Context map[string]interface{}
}
