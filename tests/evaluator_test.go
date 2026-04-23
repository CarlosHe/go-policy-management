package tests

import (
	"testing"

	"github.com/CarlosHe/go-policy-management/pkg/policy"
	"github.com/CarlosHe/go-policy-management/pkg/policy/evaluator"
	"github.com/CarlosHe/go-policy-management/pkg/policy/factory"
)

func buildTestEngine(t *testing.T, policies ...policy.Policy) evaluator.Evaluator {
	t.Helper()
	return factory.NewEvaluatorFactory().CreatePolicyEvaluator(policies...)
}

func mustPolicy(t *testing.T, id string, effect policy.Effect, actions []policy.Action, resources []policy.Resource, conditions ...policy.Condition) policy.Policy {
	t.Helper()
	stmt, err := policy.NewStatement("s-1", effect, actions, resources)
	if err != nil {
		t.Fatalf("NewStatement: %v", err)
	}
	stmt.Conditions = conditions
	p, err := policy.NewPolicy(id, id, stmt)
	if err != nil {
		t.Fatalf("NewPolicy: %v", err)
	}
	return p
}

func TestEvaluate_AllowByExactMatch(t *testing.T) {
	p := mustPolicy(t, "p-allow",
		policy.Allow,
		[]policy.Action{"read"},
		[]policy.Resource{"resource:doc:1"},
	)
	eng := buildTestEngine(t, p)

	res := eng.Evaluate(evaluator.Request{
		Principal: "user-1",
		Action:    "read",
		Resource:  "resource:doc:1",
		Context:   map[string]interface{}{},
	})
	if !res.Allowed {
		t.Fatalf("expected allowed, got %+v", res)
	}
	if len(res.MatchedRules) == 0 {
		t.Error("expected matched rules to contain statement id")
	}
}

func TestEvaluate_NoPoliciesDefaultDeny(t *testing.T) {
	eng := buildTestEngine(t)
	res := eng.Evaluate(evaluator.Request{Principal: "u", Action: "read", Resource: "r"})
	if res.Allowed {
		t.Errorf("expected deny when no policies, got %+v", res)
	}
}

func TestEvaluate_DenyOverridesAllow(t *testing.T) {
	allowP := mustPolicy(t, "p-allow", policy.Allow,
		[]policy.Action{"read"},
		[]policy.Resource{"resource:*"})
	denyP := mustPolicy(t, "p-deny", policy.Deny,
		[]policy.Action{"read"},
		[]policy.Resource{"resource:secret"})

	eng := buildTestEngine(t, allowP, denyP)

	res := eng.Evaluate(evaluator.Request{
		Principal: "u", Action: "read", Resource: "resource:secret",
	})
	if res.Allowed {
		t.Errorf("expected deny to win, got %+v", res)
	}
}

func TestEvaluate_WildcardActionAndResource(t *testing.T) {
	p := mustPolicy(t, "p-wild", policy.Allow,
		[]policy.Action{"*"},
		[]policy.Resource{"resource:*"})
	eng := buildTestEngine(t, p)

	res := eng.Evaluate(evaluator.Request{Action: "anything", Resource: "resource:abc"})
	if !res.Allowed {
		t.Errorf("wildcard should match, got %+v", res)
	}
}

func TestEvaluate_NoMatchReturnsDeny(t *testing.T) {
	p := mustPolicy(t, "p-allow", policy.Allow,
		[]policy.Action{"read"},
		[]policy.Resource{"resource:doc:1"})
	eng := buildTestEngine(t, p)

	res := eng.Evaluate(evaluator.Request{Action: "write", Resource: "resource:doc:1"})
	if res.Allowed {
		t.Errorf("expected deny for unmatched action, got %+v", res)
	}
}

func TestEvaluate_StringEqualsCondition(t *testing.T) {
	cond, err := policy.NewCondition(policy.StringEquals, "user.role", "admin")
	if err != nil {
		t.Fatalf("NewCondition: %v", err)
	}
	p := mustPolicy(t, "p-cond", policy.Allow,
		[]policy.Action{"read"},
		[]policy.Resource{"resource:*"},
		cond,
	)
	eng := buildTestEngine(t, p)

	allowRes := eng.Evaluate(evaluator.Request{
		Action:   "read",
		Resource: "resource:doc",
		Context:  map[string]interface{}{"user.role": "admin"},
	})
	if !allowRes.Allowed {
		t.Errorf("expected allow when condition matches, got %+v", allowRes)
	}

	denyRes := eng.Evaluate(evaluator.Request{
		Action:   "read",
		Resource: "resource:doc",
		Context:  map[string]interface{}{"user.role": "user"},
	})
	if denyRes.Allowed {
		t.Errorf("expected deny when condition does not match, got %+v", denyRes)
	}
}

func TestEvaluate_NumericGreaterThanCondition(t *testing.T) {
	cond, _ := policy.NewCondition(policy.NumericGreaterThan, "age", 18)
	p := mustPolicy(t, "p-cond", policy.Allow,
		[]policy.Action{"read"},
		[]policy.Resource{"resource:*"},
		cond,
	)
	eng := buildTestEngine(t, p)

	if !eng.Evaluate(evaluator.Request{Action: "read", Resource: "resource:doc", Context: map[string]interface{}{"age": 25}}).Allowed {
		t.Error("expected allow for age=25 > 18")
	}
	if eng.Evaluate(evaluator.Request{Action: "read", Resource: "resource:doc", Context: map[string]interface{}{"age": 10}}).Allowed {
		t.Error("expected deny for age=10")
	}
}

func TestEvaluate_BoolCondition(t *testing.T) {
	cond, _ := policy.NewCondition(policy.Bool, "mfa", true)
	p := mustPolicy(t, "p-cond", policy.Allow,
		[]policy.Action{"read"},
		[]policy.Resource{"resource:*"},
		cond,
	)
	eng := buildTestEngine(t, p)

	if !eng.Evaluate(evaluator.Request{Action: "read", Resource: "resource:doc", Context: map[string]interface{}{"mfa": true}}).Allowed {
		t.Error("expected allow when mfa=true")
	}
	if eng.Evaluate(evaluator.Request{Action: "read", Resource: "resource:doc", Context: map[string]interface{}{"mfa": false}}).Allowed {
		t.Error("expected deny when mfa=false")
	}
}

func TestEvaluate_MissingContextKeyDenies(t *testing.T) {
	cond, _ := policy.NewCondition(policy.StringEquals, "user.role", "admin")
	p := mustPolicy(t, "p-cond", policy.Allow,
		[]policy.Action{"read"},
		[]policy.Resource{"resource:*"},
		cond,
	)
	eng := buildTestEngine(t, p)

	res := eng.Evaluate(evaluator.Request{Action: "read", Resource: "resource:doc", Context: map[string]interface{}{}})
	if res.Allowed {
		t.Errorf("expected deny when context key absent, got %+v", res)
	}
}

func TestEvaluate_AddPolicyLater(t *testing.T) {
	eng := factory.NewEvaluatorFactory().CreatePolicyEvaluator()
	res := eng.Evaluate(evaluator.Request{Action: "read", Resource: "r"})
	if res.Allowed {
		t.Fatal("expected deny before adding policy")
	}

	p := mustPolicy(t, "p-allow", policy.Allow,
		[]policy.Action{"read"},
		[]policy.Resource{"r"})
	eng.AddPolicy(p)

	res = eng.Evaluate(evaluator.Request{Action: "read", Resource: "r"})
	if !res.Allowed {
		t.Errorf("expected allow after adding policy, got %+v", res)
	}
}
