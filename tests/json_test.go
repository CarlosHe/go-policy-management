package tests

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/CarlosHe/go-policy-management/pkg/policy"
	"github.com/CarlosHe/go-policy-management/pkg/policy/factory"
)

func TestPolicyMarshalJSON(t *testing.T) {
	testTime := time.Date(2023, 5, 1, 10, 0, 0, 0, time.UTC)

	testPolicy := policy.Policy{
		Version:     policy.PolicyVersion,
		ID:          "test-policy",
		Name:        "Test Policy",
		Description: "Policy for testing",
		Statements: []policy.Statement{
			{
				ID:        "statement-1",
				Effect:    policy.Allow,
				Actions:   []policy.Action{"read", "list"},
				Resources: []policy.Resource{"resource:test:*"},
			},
		},
		CreatedAt: testTime,
		UpdatedAt: testTime.Add(24 * time.Hour),
	}

	bytes, err := json.Marshal(testPolicy)
	if err != nil {
		t.Fatalf("failed to serialize policy: %v", err)
	}

	var jsonMap map[string]interface{}
	if err := json.Unmarshal(bytes, &jsonMap); err != nil {
		t.Fatalf("failed to parse resulting JSON: %v", err)
	}

	assertJSONField(t, jsonMap, "id", "test-policy")
	assertJSONField(t, jsonMap, "name", "Test Policy")
	assertJSONField(t, jsonMap, "description", "Policy for testing")
	assertJSONField(t, jsonMap, "version", policy.PolicyVersion)
	assertJSONField(t, jsonMap, "created_at", "2023-05-01T10:00:00Z")
	assertJSONField(t, jsonMap, "updated_at", "2023-05-02T10:00:00Z")

	statements, ok := jsonMap["statements"].([]interface{})
	if !ok || len(statements) != 1 {
		t.Fatalf("invalid statements structure")
	}
	statement := statements[0].(map[string]interface{})
	assertJSONField(t, statement, "id", "statement-1")
	assertJSONField(t, statement, "effect", "Allow")

	actions := statement["actions"].([]interface{})
	if len(actions) != 2 || actions[0].(string) != "read" || actions[1].(string) != "list" {
		t.Errorf("incorrect actions in JSON: %v", actions)
	}
}

func TestPolicyUnmarshalJSON(t *testing.T) {
	jsonStr := `{
		"version": "2023-01-01",
		"id": "test-policy",
		"name": "Test Policy",
		"statements": [
			{
				"id": "statement-1",
				"effect": "Allow",
				"actions": ["read", "list"],
				"resources": ["resource:test:*"]
			}
		],
		"created_at": "2023-05-01T10:00:00Z",
		"updated_at": "2023-05-02T10:00:00Z"
	}`

	var result policy.Policy
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		t.Fatalf("failed to deserialize: %v", err)
	}

	if result.ID != "test-policy" || result.Name != "Test Policy" {
		t.Errorf("incorrect fields: %+v", result)
	}
	expectedCreatedAt := time.Date(2023, 5, 1, 10, 0, 0, 0, time.UTC)
	if !result.CreatedAt.Equal(expectedCreatedAt) {
		t.Errorf("incorrect CreatedAt: %v", result.CreatedAt)
	}
}

func TestFromJSON(t *testing.T) {
	jsonStr := `{
		"version": "2023-01-01",
		"id": "test-policy",
		"name": "Test Policy",
		"statements": [
			{
				"id": "statement-1",
				"effect": "Allow",
				"actions": ["read"],
				"resources": ["resource:test:*"]
			}
		],
		"created_at": "2023-05-01T10:00:00Z"
	}`

	result, err := policy.FromJSON(jsonStr)
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}
	if result.ID != "test-policy" {
		t.Errorf("incorrect ID: %s", result.ID)
	}
}

func TestToJSONRoundTrip(t *testing.T) {
	policyFactory := factory.NewPolicyFactory()

	statement, err := policyFactory.CreateStatement(
		"statement-1",
		policy.Allow,
		[]policy.Action{"read"},
		[]policy.Resource{"resource:test:*"},
	)
	if err != nil {
		t.Fatalf("CreateStatement failed: %v", err)
	}

	testPolicy, err := policyFactory.CreatePolicy("test-policy", "Test Policy", statement)
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	jsonStr, err := testPolicy.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}
	result, err := policy.FromJSON(jsonStr)
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}
	if result.ID != "test-policy" {
		t.Errorf("round-trip mismatch: %s", result.ID)
	}
}

func TestFromJSONList(t *testing.T) {
	jsonStr := `{
		"policies": [
			{
				"version": "2023-01-01",
				"id": "policy-1",
				"name": "Policy 1",
				"statements": [{"id":"s-1","effect":"Allow","actions":["read"],"resources":["resource:test:*"]}],
				"created_at": "2023-05-01T10:00:00Z"
			},
			{
				"version": "2023-01-01",
				"id": "policy-2",
				"name": "Policy 2",
				"statements": [{"id":"s-1","effect":"Deny","actions":["delete"],"resources":["resource:test:sensitive/*"]}],
				"created_at": "2023-05-01T10:00:00Z"
			}
		]
	}`

	policies, err := policy.FromJSONList(jsonStr)
	if err != nil {
		t.Fatalf("FromJSONList failed: %v", err)
	}
	if len(policies) != 2 || policies[0].ID != "policy-1" || policies[1].ID != "policy-2" {
		t.Errorf("incorrect list: %+v", policies)
	}
}

func TestToJSONList(t *testing.T) {
	policyFactory := factory.NewPolicyFactory()

	s1, _ := policyFactory.CreateStatement("s-1", policy.Allow, []policy.Action{"read"}, []policy.Resource{"resource:test:*"})
	p1, _ := policyFactory.CreatePolicy("policy-1", "Policy 1", s1)

	s2, _ := policyFactory.CreateStatement("s-1", policy.Deny, []policy.Action{"delete"}, []policy.Resource{"resource:test:sensitive/*"})
	p2, _ := policyFactory.CreatePolicy("policy-2", "Policy 2", s2)

	jsonStr, err := policy.ToJSONList([]policy.Policy{p1, p2})
	if err != nil {
		t.Fatalf("ToJSONList failed: %v", err)
	}
	result, err := policy.FromJSONList(jsonStr)
	if err != nil {
		t.Fatalf("FromJSONList failed: %v", err)
	}
	if len(result) != 2 || result[0].ID != "policy-1" {
		t.Errorf("round-trip mismatch: %+v", result)
	}
}

func TestInvalidJSON(t *testing.T) {
	invalidJSON := `{
		version: "2023-01-01",
		"id": "test-policy",
		"created_at": "2023-05-01T10:00:00Z"
	}`
	if _, err := policy.FromJSON(invalidJSON); err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestMissingCreatedAt(t *testing.T) {
	invalidJSON := `{"version":"2023-01-01","id":"x","name":"x","statements":[]}`
	if _, err := policy.FromJSON(invalidJSON); err == nil {
		t.Error("expected error for missing created_at")
	}
}

func TestInvalidCreatedAtFormat(t *testing.T) {
	invalidJSON := `{"version":"2023-01-01","id":"x","name":"x","statements":[],"created_at":"2023/05/01 10:00:00"}`
	if _, err := policy.FromJSON(invalidJSON); err == nil {
		t.Error("expected error for invalid created_at format")
	}
}

func assertJSONField(t *testing.T, jsonObj map[string]interface{}, field string, expected interface{}) {
	t.Helper()
	value, exists := jsonObj[field]
	if !exists {
		t.Errorf("field '%s' not found", field)
		return
	}
	if value != expected {
		t.Errorf("field '%s': expected %v, got %v", field, expected, value)
	}
}
