package common

// CheckSubscriptionInput ...
type CheckSubscriptionInput struct {
	TopicID  *string
	Protocol *string
	Endpoint *string
	ID       *string
	_        struct{}
}

// CheckSubscriptionOutput ...
type CheckSubscriptionOutput struct {
	Exist bool
	_     struct{}
}
