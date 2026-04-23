package policy

// ConditionOperator identifies the comparison performed by a Condition during
// policy evaluation. Operators are grouped by value type (string, numeric,
// date, boolean) and each one is dispatched to the corresponding condition
// evaluator by the evaluator engine.
type ConditionOperator string

// Supported condition operators.
const (
	// StringEquals checks that the context value equals the condition
	// value using case-sensitive comparison.
	StringEquals ConditionOperator = "StringEquals"

	// StringNotEquals is the negation of [StringEquals].
	StringNotEquals ConditionOperator = "StringNotEquals"

	// StringEqualsIgnoreCase checks that the context value equals the
	// condition value using case-insensitive comparison.
	StringEqualsIgnoreCase ConditionOperator = "StringEqualsIgnoreCase"

	// StringNotEqualsIgnoreCase is the negation of
	// [StringEqualsIgnoreCase].
	StringNotEqualsIgnoreCase ConditionOperator = "StringNotEqualsIgnoreCase"

	// StringLike performs a pattern match of the context value against
	// the condition value using the pattern syntax exposed by the
	// configured PatternMatcher (typically `*` as a wildcard).
	StringLike ConditionOperator = "StringLike"

	// StringNotLike is the negation of [StringLike].
	StringNotLike ConditionOperator = "StringNotLike"

	// NumericEquals checks numeric equality between the context value
	// and the condition value. Numeric-like strings are coerced.
	NumericEquals ConditionOperator = "NumericEquals"

	// NumericNotEquals is the negation of [NumericEquals].
	NumericNotEquals ConditionOperator = "NumericNotEquals"

	// NumericLessThan checks that the context value is strictly less
	// than the condition value.
	NumericLessThan ConditionOperator = "NumericLessThan"

	// NumericLessThanEquals checks that the context value is less than
	// or equal to the condition value.
	NumericLessThanEquals ConditionOperator = "NumericLessThanEquals"

	// NumericGreaterThan checks that the context value is strictly
	// greater than the condition value.
	NumericGreaterThan ConditionOperator = "NumericGreaterThan"

	// NumericGreaterThanEquals checks that the context value is greater
	// than or equal to the condition value.
	NumericGreaterThanEquals ConditionOperator = "NumericGreaterThanEquals"

	// DateEquals checks date/time equality. RFC3339, "2006-01-02",
	// "2006-01-02T15:04:05" and "2006-01-02 15:04:05" are accepted as
	// string inputs. time.Time values are used as-is.
	DateEquals ConditionOperator = "DateEquals"

	// DateNotEquals is the negation of [DateEquals].
	DateNotEquals ConditionOperator = "DateNotEquals"

	// DateLessThan checks that the context date is strictly before the
	// condition date.
	DateLessThan ConditionOperator = "DateLessThan"

	// DateLessThanEquals checks that the context date is before or
	// equal to the condition date.
	DateLessThanEquals ConditionOperator = "DateLessThanEquals"

	// DateGreaterThan checks that the context date is strictly after
	// the condition date.
	DateGreaterThan ConditionOperator = "DateGreaterThan"

	// DateGreaterThanEquals checks that the context date is after or
	// equal to the condition date.
	DateGreaterThanEquals ConditionOperator = "DateGreaterThanEquals"

	// Bool checks boolean equality between the context value and the
	// condition value. Both must be actual bool values; string
	// coercion is intentionally not performed.
	Bool ConditionOperator = "Bool"
)

// ConditionKey is the identifier of the context attribute the condition
// reads at evaluation time, for example "user.role" or "request.ip".
type ConditionKey string

// ConditionValue is the comparison value held by a Condition. It is declared
// as interface{} because the underlying type depends on the operator
// (string, number, bool, date).
type ConditionValue interface{}

// Condition constrains when a Statement applies. It compares the value
// stored under Key in the request Context against Value using Operator.
//
// Conditions are ANDed together inside a Statement: a Statement matches only
// when every one of its Conditions evaluates to true.
type Condition struct {
	// Operator is the comparison to perform.
	Operator ConditionOperator `json:"operator"`

	// Key is the attribute name read from the request Context.
	Key ConditionKey `json:"key"`

	// Value is the value compared against the context attribute.
	Value ConditionValue `json:"value"`
}

// NewCondition builds a Condition applying fail-fast validation. It returns
// an [Error] with [ErrCodeInvalidArgument] if operator, key or value is
// missing.
func NewCondition(operator ConditionOperator, key ConditionKey, value ConditionValue) (Condition, error) {
	if operator == "" {
		return Condition{}, NewError(ErrCodeInvalidArgument, "condition operator is required")
	}
	if key == "" {
		return Condition{}, NewError(ErrCodeInvalidArgument, "condition key is required")
	}
	if value == nil {
		return Condition{}, NewError(ErrCodeInvalidArgument, "condition value cannot be nil")
	}
	return Condition{Operator: operator, Key: key, Value: value}, nil
}
