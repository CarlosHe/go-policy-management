package condition

import (
	"strconv"
	"time"
)

// DateEvaluator implements the date/time-family condition operators
// ([policy.DateEquals], [policy.DateNotEquals], [policy.DateLessThan],
// [policy.DateLessThanEquals], [policy.DateGreaterThan],
// [policy.DateGreaterThanEquals]).
//
// Accepted inputs are time.Time values and strings in any of the following
// layouts: RFC3339 (`2006-01-02T15:04:05Z07:00`), `2006-01-02`,
// `2006-01-02T15:04:05` and `2006-01-02 15:04:05`. Any other input resolves
// to false without panicking.
type DateEvaluator struct{}

// NewDateEvaluator returns a ready-to-use [DateEvaluator].
func NewDateEvaluator() *DateEvaluator {
	return &DateEvaluator{}
}

// Equals reports whether contextValue and conditionValue represent the same
// instant.
func (e *DateEvaluator) Equals(contextValue, conditionValue interface{}) bool {
	cv, err1 := toTime(contextValue)
	cdv, err2 := toTime(conditionValue)
	if err1 != nil || err2 != nil {
		return false
	}
	return cv.Equal(cdv)
}

// NotEquals is the negation of [DateEvaluator.Equals].
func (e *DateEvaluator) NotEquals(contextValue, conditionValue interface{}) bool {
	return !e.Equals(contextValue, conditionValue)
}

// GreaterThan reports whether contextValue is strictly after conditionValue.
func (e *DateEvaluator) GreaterThan(contextValue, conditionValue interface{}) bool {
	cv, err1 := toTime(contextValue)
	cdv, err2 := toTime(conditionValue)
	if err1 != nil || err2 != nil {
		return false
	}
	return cv.After(cdv)
}

// GreaterThanEquals reports whether contextValue is after or equal to
// conditionValue.
func (e *DateEvaluator) GreaterThanEquals(contextValue, conditionValue interface{}) bool {
	return e.GreaterThan(contextValue, conditionValue) || e.Equals(contextValue, conditionValue)
}

// LessThan reports whether contextValue is strictly before conditionValue.
func (e *DateEvaluator) LessThan(contextValue, conditionValue interface{}) bool {
	cv, err1 := toTime(contextValue)
	cdv, err2 := toTime(conditionValue)
	if err1 != nil || err2 != nil {
		return false
	}
	return cv.Before(cdv)
}

// LessThanEquals reports whether contextValue is before or equal to
// conditionValue.
func (e *DateEvaluator) LessThanEquals(contextValue, conditionValue interface{}) bool {
	return e.LessThan(contextValue, conditionValue) || e.Equals(contextValue, conditionValue)
}

// toTime coerces the supported inputs to time.Time. It returns a non-nil
// error when value cannot be interpreted as a date/time.
func toTime(value interface{}) (time.Time, error) {
	switch v := value.(type) {
	case time.Time:
		return v, nil
	case string:
		formats := []string{
			time.RFC3339,
			"2006-01-02",
			"2006-01-02T15:04:05",
			"2006-01-02 15:04:05",
		}

		for _, format := range formats {
			if t, err := time.Parse(format, v); err == nil {
				return t, nil
			}
		}
	}

	return time.Time{}, &strconv.NumError{Func: "toTime", Num: "", Err: strconv.ErrSyntax}
}
