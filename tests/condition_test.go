package tests

import (
	"testing"

	"github.com/CarlosHe/go-policy-management/pkg/policy/evaluator/condition"
)

func TestRegexMatcher_Wildcards(t *testing.T) {
	m := condition.NewRegexMatcher()

	tests := []struct {
		name    string
		input   string
		pattern string
		want    bool
	}{
		{"exact match", "resource:doc:1", "resource:doc:1", true},
		{"star prefix", "resource:doc:1", "resource:doc:*", true},
		{"star suffix", "read", "*", true},
		{"no match", "resource:other:1", "resource:doc:*", false},
		{"empty input vs star", "", "*", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := m.MatchesPattern(tt.input, tt.pattern); got != tt.want {
				t.Errorf("MatchesPattern(%q,%q) = %v, want %v", tt.input, tt.pattern, got, tt.want)
			}
		})
	}
}

func TestStringEvaluator_EqualsAndLike(t *testing.T) {
	e := condition.NewStringEvaluator(condition.NewRegexMatcher())

	if !e.Equals("admin", "admin") {
		t.Error("equals should be true")
	}
	if e.Equals("admin", "user") {
		t.Error("equals should be false")
	}
	if !e.Like("resource:doc:1", "resource:doc:*") {
		t.Error("like should match")
	}
	if e.NotLike("resource:doc:1", "resource:doc:*") {
		t.Error("not-like should be false when pattern matches")
	}
}

func TestNumericEvaluator_Comparisons(t *testing.T) {
	e := condition.NewNumericEvaluator()

	if !e.Equals(10, 10) {
		t.Error("equals 10==10")
	}
	if !e.LessThan(5, 10) {
		t.Error("5 < 10")
	}
	if !e.GreaterThan(10, 5) {
		t.Error("10 > 5")
	}
	if !e.LessThanEquals(10, 10) {
		t.Error("10 <= 10")
	}
	if !e.GreaterThanEquals(10, 10) {
		t.Error("10 >= 10")
	}
	// string coercion
	if !e.Equals("10", 10) {
		t.Error("string-to-number coercion failed")
	}
	// invalid type
	if e.Equals("abc", 10) {
		t.Error("abc should not equal 10")
	}
}

func TestDateEvaluator_Formats(t *testing.T) {
	e := condition.NewDateEvaluator()

	if !e.Equals("2023-05-01T10:00:00Z", "2023-05-01T10:00:00Z") {
		t.Error("RFC3339 equality failed")
	}
	if !e.LessThan("2023-05-01", "2023-06-01") {
		t.Error("date-only less-than failed")
	}
	if !e.GreaterThan("2023-06-01T10:00:00", "2023-05-01T10:00:00") {
		t.Error("datetime greater-than failed")
	}
}

func TestBoolEvaluator(t *testing.T) {
	e := condition.NewBoolEvaluator()

	if !e.Equals(true, true) {
		t.Error("true==true")
	}
	if e.Equals(true, false) {
		t.Error("true!=false")
	}
	if e.Equals("true", true) {
		t.Error("string is not bool")
	}
}
