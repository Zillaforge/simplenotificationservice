package common

// ListTopicJoinSubscriptionInput ...
type ListTopicJoinSubscriptionInput struct {
	ProjectID  *string
	Pagination *Pagination
}

// ListTopicJoinSubscriptionOutput ...
type ListTopicJoinSubscriptionOutput struct {
	TopicJoinSubscriptionInfos []TopicJoinSubscriptionInfo
}

// TopicJoinSubscriptionInfo ...
type TopicJoinSubscriptionInfo struct {
	ID             string
	TopicName      string
	ProjectID      string
	SubscriptionID string
	Protocol       string
	Endpoint       string
	Pending        bool
	Deleted        bool
	Confirmed      bool
	Creator        string
}
