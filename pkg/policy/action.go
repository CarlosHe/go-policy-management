package policy

type Action string

type Resource string

type Effect string

const (
	Allow Effect = "Allow"
	Deny  Effect = "Deny"
)
