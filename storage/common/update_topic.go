package common

// UpdateTopicInput ...
type UpdateTopicInput struct {
	Name      *string
	ProjectID *string
	Data      *map[string]interface{}
	_         struct{}
}

// UpdateTopicOutput ...
type UpdateTopicOutput struct {
	_ struct{}
}
