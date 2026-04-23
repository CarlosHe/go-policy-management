package tests

import (
	"testing"
	"time"

	"github.com/CarlosHe/go-policy-management/pkg/policy"
	"github.com/CarlosHe/go-policy-management/pkg/policy/factory"
	"github.com/CarlosHe/go-policy-management/pkg/policy/validator"
)

func TestValidate_ValidPolicy(t *testing.T) {
	policyFactory := factory.NewPolicyFactory()
	engine := validator.NewEngine()

	stmt, err := policyFactory.CreateStatement(
		"statement-1",
		policy.Allow,
		[]policy.Action{"read", "write"},
		[]policy.Resource{"resource:test:*"},
	)
	if err != nil {
		t.Fatalf("CreateStatement: %v", err)
	}

	validPolicy, err := policyFactory.CreatePolicy("test-policy", "Test Policy", stmt)
	if err != nil {
		t.Fatalf("CreatePolicy: %v", err)
	}

	if errs := engine.Validate(validPolicy); len(errs) > 0 {
		t.Errorf("valid policy should not produce errors: %v", errs)
	}
}

func TestValidate_MissingID(t *testing.T) {
	engine := validator.NewEngine()

	// Build manually to bypass fail-fast and test engine behavior.
	p := policy.Policy{
		Version: policy.PolicyVersion,
		Name:    "Test",
		Statements: []policy.Statement{{
			ID:        "s-1",
			Effect:    policy.Allow,
			Actions:   []policy.Action{"read"},
			Resources: []policy.Resource{"resource:*"},
		}},
		CreatedAt: time.Now().UTC(),
	}

	errs := engine.Validate(p)
	if !hasField(errs, "ID") {
		t.Errorf("expected ID error, got %v", errs)
	}
}

func TestValidateStatement_InvalidEffect(t *testing.T) {
	rule := validator.NewStatementValidator()

	stmt := policy.Statement{
		ID:        "s-1",
		Effect:    "INVALID",
		Actions:   []policy.Action{"read"},
		Resources: []policy.Resource{"resource:*"},
	}

	errs := rule.ValidateStatement(stmt, 0)
	if !hasField(errs, "Statements[0].Effect") {
		t.Errorf("expected Effect error, got %v", errs)
	}
}

func TestValidateStatement_NoActions(t *testing.T) {
	rule := validator.NewStatementValidator()

	stmt := policy.Statement{
		ID:        "s-1",
		Effect:    policy.Allow,
		Actions:   []policy.Action{},
		Resources: []policy.Resource{"resource:*"},
	}

	errs := rule.ValidateStatement(stmt, 0)
	if !hasField(errs, "Statements[0].Actions") {
		t.Errorf("expected Actions error, got %v", errs)
	}
}

func TestValidateCondition_EmptyOperator(t *testing.T) {
	rule := validator.NewConditionValidator()

	cond := policy.Condition{Operator: "", Key: "user.role", Value: "admin"}
	errs := rule.ValidateCondition(cond, 0, 0)
	if !hasField(errs, "Statements[0].Conditions[0].Operator") {
		t.Errorf("expected Operator error, got %v", errs)
	}
}

func TestValidateCondition_EmptyKey(t *testing.T) {
	rule := validator.NewConditionValidator()

	cond := policy.Condition{Operator: policy.StringEquals, Key: "", Value: "admin"}
	errs := rule.ValidateCondition(cond, 0, 0)
	if !hasField(errs, "Statements[0].Conditions[0].Key") {
		t.Errorf("expected Key error, got %v", errs)
	}
}

func TestFailFast_NewPolicyWithoutID(t *testing.T) {
	stmt, _ := policy.NewStatement("s-1", policy.Allow, []policy.Action{"read"}, []policy.Resource{"resource:*"})
	if _, err := policy.NewPolicy("", "Name", stmt); err == nil {
		t.Error("expected error for empty policy ID")
	}
}

func TestFailFast_NewStatementWithoutActions(t *testing.T) {
	if _, err := policy.NewStatement("s-1", policy.Allow, nil, []policy.Resource{"r"}); err == nil {
		t.Error("expected error for empty actions")
	}
}

func TestFailFast_NewConditionWithoutOperator(t *testing.T) {
	if _, err := policy.NewCondition("", "key", "value"); err == nil {
		t.Error("expected error for empty operator")
	}
}

// helpers

func hasField(errs []validator.ValidationError, field string) bool {
	for _, e := range errs {
		if e.Field == field {
			return true
		}
	}
	return false
}
