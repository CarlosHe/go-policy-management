package evaluator

import "time"

// Result is the outcome of [Evaluator.Evaluate]. It reports whether the
// request is authorized, a human-readable Reason, the UTC timestamp at
// which the decision was taken, and the identifiers of the statements that
// matched during evaluation (useful for auditing and debugging).
type Result struct {
	// Allowed is true when the request is authorized. The default
	// outcome is false (Deny).
	Allowed bool

	// Reason is a short human-readable description of the decision.
	// It typically includes the IDs of the policy and statement that
	// produced it.
	Reason string

	// EvaluatedAt is the UTC timestamp at which the decision was made.
	EvaluatedAt time.Time

	// MatchedRules holds the IDs of the statements that matched during
	// evaluation, in the order they were visited. For Deny decisions it
	// contains the matched statements up to and including the denying
	// one.
	MatchedRules []string
}
