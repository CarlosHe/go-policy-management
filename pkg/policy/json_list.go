package policy

import "encoding/json"

// PolicyList is the envelope used to serialize a collection of policies as a
// single JSON object of the form `{"policies": [ ... ]}`. The envelope keeps
// room for future top-level metadata (e.g. pagination) without breaking
// callers.
type PolicyList struct {
	// Policies is the collection carried by the envelope.
	Policies []Policy `json:"policies"`
}

// FromJSONList parses a PolicyList envelope and returns the contained
// policies. To parse a plain JSON array, use [FromJSONArray].
func FromJSONList(jsonStr string) ([]Policy, error) {
	var pl PolicyList
	err := json.Unmarshal([]byte(jsonStr), &pl)
	return pl.Policies, err
}

// ToJSONList returns the compact JSON representation of the given policies
// wrapped in a [PolicyList] envelope.
func ToJSONList(policies []Policy) (string, error) {
	pl := PolicyList{Policies: policies}
	bytes, err := json.Marshal(pl)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// ToJSONListIndent returns the indented (two-space) JSON representation of
// the given policies wrapped in a [PolicyList] envelope.
func ToJSONListIndent(policies []Policy) (string, error) {
	pl := PolicyList{Policies: policies}
	bytes, err := json.MarshalIndent(pl, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
