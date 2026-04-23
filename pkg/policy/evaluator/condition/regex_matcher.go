package condition

import (
	"regexp"
	"strings"
)

// RegexMatcher implements PatternMatcher using regular expressions where `*`
// is translated to `.*`.
type RegexMatcher struct{}

func NewRegexMatcher() *RegexMatcher {
	return &RegexMatcher{}
}

func (m *RegexMatcher) MatchesPattern(input, pattern string) bool {
	regexPattern := strings.Replace(regexp.QuoteMeta(pattern), "\\*", ".*", -1)
	regex, err := regexp.Compile("^" + regexPattern + "$")
	if err != nil {
		return false
	}
	return regex.MatchString(input)
}
