package condition

import (
	"regexp"
	"strings"
)

// RegexMatcher is the default [PatternMatcher] implementation. It compiles
// each pattern to an anchored regular expression, escaping all regex
// metacharacters and translating `*` to `.*`.
//
// As a consequence:
//
//   - `resource:doc:*` matches any string prefixed with `resource:doc:`.
//   - `*` matches every string, including the empty string.
//   - All other characters match literally, so dots, slashes, colons, etc.
//     are not special.
//
// RegexMatcher is stateless and safe for concurrent use.
type RegexMatcher struct{}

// NewRegexMatcher returns a ready-to-use [RegexMatcher].
func NewRegexMatcher() *RegexMatcher {
	return &RegexMatcher{}
}

// MatchesPattern reports whether input satisfies pattern. It returns false
// when the compiled regular expression fails to build — this should never
// happen in practice because the input pattern is fully escaped before `*`
// is translated.
func (m *RegexMatcher) MatchesPattern(input, pattern string) bool {
	regexPattern := strings.Replace(regexp.QuoteMeta(pattern), "\\*", ".*", -1)
	regex, err := regexp.Compile("^" + regexPattern + "$")
	if err != nil {
		return false
	}
	return regex.MatchString(input)
}
