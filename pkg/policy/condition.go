package policy

type ConditionOperator string

const (
	StringEquals              ConditionOperator = "StringEquals"
	StringNotEquals           ConditionOperator = "StringNotEquals"
	StringEqualsIgnoreCase    ConditionOperator = "StringEqualsIgnoreCase"
	StringNotEqualsIgnoreCase ConditionOperator = "StringNotEqualsIgnoreCase"
	StringLike                ConditionOperator = "StringLike"
	StringNotLike             ConditionOperator = "StringNotLike"

	NumericEquals            ConditionOperator = "NumericEquals"
	NumericNotEquals         ConditionOperator = "NumericNotEquals"
	NumericLessThan          ConditionOperator = "NumericLessThan"
	NumericLessThanEquals    ConditionOperator = "NumericLessThanEquals"
	NumericGreaterThan       ConditionOperator = "NumericGreaterThan"
	NumericGreaterThanEquals ConditionOperator = "NumericGreaterThanEquals"

	DateEquals            ConditionOperator = "DateEquals"
	DateNotEquals         ConditionOperator = "DateNotEquals"
	DateLessThan          ConditionOperator = "DateLessThan"
	DateLessThanEquals    ConditionOperator = "DateLessThanEquals"
	DateGreaterThan       ConditionOperator = "DateGreaterThan"
	DateGreaterThanEquals ConditionOperator = "DateGreaterThanEquals"

	Bool ConditionOperator = "Bool"
)

type ConditionKey string

type ConditionValue interface{}

type Condition struct {
	Operator ConditionOperator `json:"operator"`
	Key      ConditionKey      `json:"key"`
	Value    ConditionValue    `json:"value"`
}

func NewCondition(operator ConditionOperator, key ConditionKey, value ConditionValue) (Condition, error) {
	if operator == "" {
		return Condition{}, NewError(ErrCodeInvalidArgument, "condition operator is required")
	}
	if key == "" {
		return Condition{}, NewError(ErrCodeInvalidArgument, "condition key is required")
	}
	if value == nil {
		return Condition{}, NewError(ErrCodeInvalidArgument, "condition value cannot be nil")
	}
	return Condition{Operator: operator, Key: key, Value: value}, nil
}
