package common

// CountSubscriptionStatusInput ...
type CountSubscriptionStatusInput struct {
	TopicID *string
}

// CountSubscriptionStatusOutput ...
type CountSubscriptionStatusOutput struct {
	CountConfirmed int64
	CountDeleted   int64
	CountPending   int64
}
