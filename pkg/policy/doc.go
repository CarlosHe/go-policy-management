// Package policy provides the core domain model of the go-policy-management
// library: the Policy aggregate together with its Statement and Condition
// value objects, the supported condition operators, and JSON serialization
// helpers.
//
// The package exposes a typed Error surface (see [Error]) with three stable
// codes: [ErrCodeInvalidArgument], [ErrCodeInvariantViolation] and
// [ErrCodeNotFound]. All constructors are fail-fast: they validate the input
// up front and return a non-nil error when an invariant is violated instead
// of producing partially-built aggregates.
//
// Evaluation of authorization requests lives in the sibling
// github.com/CarlosHe/go-policy-management/pkg/policy/evaluator package;
// structural validation of already-built policies lives in
// github.com/CarlosHe/go-policy-management/pkg/policy/validator; and wiring
// helpers live in github.com/CarlosHe/go-policy-management/pkg/policy/factory.
//
// Typical usage:
//
//stmt, err := policy.NewStatement(
//    "s-1",
//    policy.Allow,
//    []policy.Action{"read"},
//    []policy.Resource{"resource:doc:*"},
//)
//if err != nil {
//    return err
//}
//p, err := policy.NewPolicy("p-1", "ReadOnly", stmt)
//if err != nil {
//    return err
//}
package policy
