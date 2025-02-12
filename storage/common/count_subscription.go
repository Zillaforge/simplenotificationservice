package common

// CountSubscriptionInput ...
type CountSubscriptionInput struct {
	TopicID *string
}

// CountSubscriptionOutput ...
type CountSubscriptionOutput struct {
	Count int64
}
