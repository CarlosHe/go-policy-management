package condition

// StringEvaluator implements the string-family condition operators
// ([policy.StringEquals], [policy.StringNotEquals], [policy.StringLike],
// [policy.StringNotLike]). It delegates pattern matching to the configured
// [PatternMatcher].
type StringEvaluator struct {
	patternMatcher PatternMatcher
}

// NewStringEvaluator builds a [StringEvaluator] that uses matcher for
// pattern-based comparisons.
func NewStringEvaluator(matcher PatternMatcher) *StringEvaluator {
	return &StringEvaluator{
		patternMatcher: matcher,
	}
}

// Equals reports whether contextValue and conditionValue are equal. It
// returns false when either value is not a string.
func (e *StringEvaluator) Equals(contextValue, conditionValue interface{}) bool {
	cv, ok1 := contextValue.(string)
	cdv, ok2 := conditionValue.(string)
	if !ok1 || !ok2 {
		return false
	}
	return cv == cdv
}

// NotEquals is the negation of [StringEvaluator.Equals].
func (e *StringEvaluator) NotEquals(contextValue, conditionValue interface{}) bool {
	return !e.Equals(contextValue, conditionValue)
}

// Like reports whether contextValue matches the pattern held by
// conditionValue, using the configured [PatternMatcher]. It returns false
// when either value is not a string.
func (e *StringEvaluator) Like(contextValue, conditionValue interface{}) bool {
	cv, ok1 := contextValue.(string)
	cdv, ok2 := conditionValue.(string)
	if !ok1 || !ok2 {
		return false
	}

	return e.patternMatcher.MatchesPattern(cv, cdv)
}

// NotLike is the negation of [StringEvaluator.Like].
func (e *StringEvaluator) NotLike(contextValue, conditionValue interface{}) bool {
	return !e.Like(contextValue, conditionValue)
}
