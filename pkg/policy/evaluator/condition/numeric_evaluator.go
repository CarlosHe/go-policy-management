package condition

import "strconv"

// NumericEvaluator implements the numeric-family condition operators
// ([policy.NumericEquals], [policy.NumericNotEquals], [policy.NumericLessThan],
// [policy.NumericLessThanEquals], [policy.NumericGreaterThan],
// [policy.NumericGreaterThanEquals]).
//
// Accepted numeric types are int, int64, float32, float64 and numeric
// strings (parsed with strconv.ParseFloat). Any other type resolves to
// false without panicking.
type NumericEvaluator struct{}

// NewNumericEvaluator returns a ready-to-use [NumericEvaluator].
func NewNumericEvaluator() *NumericEvaluator {
	return &NumericEvaluator{}
}

// Equals reports whether contextValue and conditionValue are numerically
// equal after coercion to float64.
func (e *NumericEvaluator) Equals(contextValue, conditionValue interface{}) bool {
	cv, err1 := toFloat64(contextValue)
	cdv, err2 := toFloat64(conditionValue)
	if err1 != nil || err2 != nil {
		return false
	}
	return cv == cdv
}

// NotEquals is the negation of [NumericEvaluator.Equals].
func (e *NumericEvaluator) NotEquals(contextValue, conditionValue interface{}) bool {
	return !e.Equals(contextValue, conditionValue)
}

// LessThan reports whether contextValue < conditionValue after coercion.
func (e *NumericEvaluator) LessThan(contextValue, conditionValue interface{}) bool {
	cv, err1 := toFloat64(contextValue)
	cdv, err2 := toFloat64(conditionValue)
	if err1 != nil || err2 != nil {
		return false
	}
	return cv < cdv
}

// LessThanEquals reports whether contextValue <= conditionValue after
// coercion.
func (e *NumericEvaluator) LessThanEquals(contextValue, conditionValue interface{}) bool {
	return e.LessThan(contextValue, conditionValue) || e.Equals(contextValue, conditionValue)
}

// GreaterThan reports whether contextValue > conditionValue after coercion.
func (e *NumericEvaluator) GreaterThan(contextValue, conditionValue interface{}) bool {
	cv, err1 := toFloat64(contextValue)
	cdv, err2 := toFloat64(conditionValue)
	if err1 != nil || err2 != nil {
		return false
	}
	return cv > cdv
}

// GreaterThanEquals reports whether contextValue >= conditionValue after
// coercion.
func (e *NumericEvaluator) GreaterThanEquals(contextValue, conditionValue interface{}) bool {
	return e.GreaterThan(contextValue, conditionValue) || e.Equals(contextValue, conditionValue)
}

// toFloat64 coerces the supported numeric types to float64. It returns a
// non-nil error when value cannot be interpreted as a number.
func toFloat64(value interface{}) (float64, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, &strconv.NumError{Func: "toFloat64", Num: "", Err: strconv.ErrSyntax}
	}
}
