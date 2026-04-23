package condition

// PatternMatcher reports whether a concrete input matches a pattern
// declared in a Statement's actions, resources or StringLike/StringNotLike
// condition value.
//
// The default implementation ([RegexMatcher]) treats `*` as the only
// wildcard; custom implementations can introduce different syntaxes
// (for example, globbing with `?` and character classes) and be plugged
// into the evaluator via an [evaluator.ConditionProvider].
type PatternMatcher interface {
	// MatchesPattern reports whether input satisfies pattern.
	MatchesPattern(input, pattern string) bool
}
