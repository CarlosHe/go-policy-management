package policy

import (
	"encoding/json"
	"errors"
	"time"
)

// MarshalJSON serializes the Policy using RFC3339 timestamps. UpdatedAt is
// omitted when zero. All other fields follow the JSON tags declared on the
// Policy struct.
func (p Policy) MarshalJSON() ([]byte, error) {
	type Alias Policy
	return json.Marshal(&struct {
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at,omitempty"`
		Alias
	}{
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
		UpdatedAt: func() string {
			if p.UpdatedAt.IsZero() {
				return ""
			}
			return p.UpdatedAt.Format(time.RFC3339)
		}(),
		Alias: Alias(p),
	})
}

// UnmarshalJSON decodes a Policy from its JSON representation, parsing
// CreatedAt and UpdatedAt as RFC3339. It returns an error when CreatedAt is
// missing or when either timestamp is not a valid RFC3339 string.
func (p *Policy) UnmarshalJSON(data []byte) error {
	type Alias Policy
	aux := &struct {
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at,omitempty"`
		*Alias
	}{
		Alias: (*Alias)(p),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if aux.CreatedAt == "" {
		return errors.New("created_at is required")
	}
	createdAt, err := time.Parse(time.RFC3339, aux.CreatedAt)
	if err != nil {
		return errors.New("invalid created_at format, must be RFC3339")
	}
	p.CreatedAt = createdAt

	if aux.UpdatedAt != "" {
		updatedAt, err := time.Parse(time.RFC3339, aux.UpdatedAt)
		if err != nil {
			return errors.New("invalid updated_at format, must be RFC3339")
		}
		p.UpdatedAt = updatedAt
	}

	return nil
}

// FromJSON parses a single Policy from its JSON representation.
func FromJSON(jsonStr string) (Policy, error) {
	var p Policy
	err := json.Unmarshal([]byte(jsonStr), &p)
	return p, err
}

// FromJSONArray parses a plain JSON array of policies (i.e. `[ {...}, {...} ]`).
// To parse the object form `{"policies": [...]}`, use [FromJSONList] from
// json_list.go.
func FromJSONArray(jsonStr string) ([]Policy, error) {
	var p []Policy
	err := json.Unmarshal([]byte(jsonStr), &p)
	return p, err
}

// ToJSON returns the compact JSON representation of the Policy.
func (p Policy) ToJSON() (string, error) {
	bytes, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// ToJSONIndent returns the indented (two-space) JSON representation of the
// Policy, suitable for human consumption.
func (p Policy) ToJSONIndent() (string, error) {
	bytes, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
