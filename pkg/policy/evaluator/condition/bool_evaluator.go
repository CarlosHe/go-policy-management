package condition

// BoolEvaluator implements the boolean condition operator ([policy.Bool]).
//
// Both operands must be actual bool values; strings like "true" or "false"
// are intentionally not coerced so that policy authors state the expected
// type explicitly in the context.
type BoolEvaluator struct{}

// NewBoolEvaluator returns a ready-to-use [BoolEvaluator].
func NewBoolEvaluator() *BoolEvaluator {
	return &BoolEvaluator{}
}

// Equals reports whether contextValue and conditionValue are the same bool.
// It returns false when either value is not a bool.
func (e *BoolEvaluator) Equals(contextValue, conditionValue interface{}) bool {
	cv, ok1 := contextValue.(bool)
	cdv, ok2 := conditionValue.(bool)
	if !ok1 || !ok2 {
		return false
	}
	return cv == cdv
}
