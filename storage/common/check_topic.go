package common

// CheckTopicInput ...
type CheckTopicInput struct {
	ProjectID *string
	Name      *string
	_         struct{}
}

// CheckTopicOutput ...
type CheckTopicOutput struct {
	Exist bool
	_     struct{}
}
