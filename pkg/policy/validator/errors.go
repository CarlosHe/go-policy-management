package validator

// ValidationError describes one problem detected by the validator. Field
// uses dotted/bracketed path notation (e.g. "Statements[0].Actions",
// "Statements[0].Conditions[1].Operator") so callers can map the error back
// to the concrete piece of the Policy that caused it.
type ValidationError struct {
	// Field is the dotted/bracketed path to the offending piece of
	// the Policy aggregate.
	Field string

	// Message is a short, human-readable description of the issue.
	Message string
}
