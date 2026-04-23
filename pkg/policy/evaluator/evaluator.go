// Package evaluator turns a slice of [policy.Policy] into authorization
// decisions for incoming [Request] values.
//
// The entry point is [Evaluator], implemented by [Engine]. The engine
// delegates statement/pattern/condition work to a [ConditionProvider]
// (typically the one exposed by the factory package, but callers are free to
// supply their own).
//
// Decision semantics are intentionally AWS-IAM-like:
//
//   - The default outcome is Deny.
//   - A Statement with Effect Allow turns the outcome into Allow but keeps
//     scanning the remaining statements so that a later Deny can still win.
//   - A Statement with Effect Deny short-circuits the evaluation and
//     returns immediately.
//
// See the factory package for a one-liner wiring:
// factory.NewEvaluatorFactory().CreatePolicyEvaluator(policies...).
package evaluator

import (
	"github.com/CarlosHe/go-policy-management/pkg/policy"
)

// Evaluator evaluates authorization [Request] values against a set of
// [policy.Policy] aggregates and returns the resulting [Result].
//
// Implementations are expected to honor the Deny-overrides-Allow semantics
// described in the package documentation.
type Evaluator interface {
	// Evaluate returns the authorization decision for req.
	Evaluate(req Request) Result

	// AddPolicy appends a Policy to the set of policies the evaluator
	// considers. It is intended for bootstrap-time wiring; callers that
	// mutate the policy set concurrently must synchronize externally.
	AddPolicy(policy policy.Policy)
}

// Engine is the default [Evaluator] implementation. It holds the policy set
// together with the [ConditionProvider] used to resolve the pattern matcher
// and condition evaluator during evaluation.
//
// Engine is safe for concurrent reads; concurrent calls to [Engine.AddPolicy]
// and [Engine.Evaluate] must be synchronized by the caller.
type Engine struct {
	policies          []policy.Policy
	conditionProvider ConditionProvider
	matcher           *matcher
}

// NewEngine builds an [Engine] with the given condition provider and seed
// policies. Additional policies can be registered later with
// [Engine.AddPolicy].
func NewEngine(conditionProvider ConditionProvider, policies ...policy.Policy) *Engine {
	return &Engine{
		policies:          policies,
		conditionProvider: conditionProvider,
		matcher:           newMatcher(conditionProvider),
	}
}

// AddPolicy appends p to the set of policies the engine evaluates.
func (e *Engine) AddPolicy(p policy.Policy) {
	e.policies = append(e.policies, p)
}

// Evaluate returns the authorization decision for req, honoring the
// Deny-overrides-Allow semantics described in the package documentation.
func (e *Engine) Evaluate(req Request) Result {
	return e.matcher.match(req, e.policies)
}
