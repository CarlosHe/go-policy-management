package policy

import "encoding/json"

type PolicyList struct {
	Policies []Policy `json:"policies"`
}

func FromJSONList(jsonStr string) ([]Policy, error) {
	var pl PolicyList
	err := json.Unmarshal([]byte(jsonStr), &pl)
	return pl.Policies, err
}

func ToJSONList(policies []Policy) (string, error) {
	pl := PolicyList{Policies: policies}
	bytes, err := json.Marshal(pl)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func ToJSONListIndent(policies []Policy) (string, error) {
	pl := PolicyList{Policies: policies}
	bytes, err := json.MarshalIndent(pl, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
