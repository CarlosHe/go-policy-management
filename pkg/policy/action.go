package policy

// Action identifies an operation that can be authorized by a Policy, such as
// "read", "write" or "delete". Wildcards (e.g. "*") are supported by the
// evaluator through the configured pattern matcher.
type Action string

// Resource identifies the target of an Action, typically a URN-like string
// such as "resource:doc:123". Wildcards (e.g. "resource:doc:*") are supported
// by the evaluator through the configured pattern matcher.
type Resource string

// Effect declares the outcome a Statement applies when it matches a request.
// Only [Allow] and [Deny] are valid values; any other value is rejected by
// the domain constructors and by the validator.
type Effect string

const (
	// Allow grants access when the Statement matches the request.
	Allow Effect = "Allow"

	// Deny revokes access when the Statement matches the request. Deny
	// always wins over Allow during evaluation.
	Deny Effect = "Deny"
)
