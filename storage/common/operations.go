package common

// Operations defines a set of custom-functions
type Operations interface {
	ListMigrations() (migrations []*Migration, err error)

	// About Topic Operations
	CheckTopic(input *CheckTopicInput) (output *CheckTopicOutput, err error)
	CountTopic(input *CountTopicInput) (output *CountTopicOutput, err error)

	// About Subscription Operations
	CheckSubscription(input *CheckSubscriptionInput) (output *CheckSubscriptionOutput, err error)
	CountSubscription(input *CountSubscriptionInput) (output *CountSubscriptionOutput, err error)
	CreateSubscription(input *CreateSubscriptionInput) (output *CreateSubscriptionOutput, err error)
	DeleteSubscription(input *DeleteSubscriptionInput) (output *DeleteSubscriptionOutput, err error)
	GetSubscription(input *GetSubscriptionInput) (output *GetSubscriptionOutput, err error)
	ListSubscriptions(input *ListSubscriptionsInput) (output *ListSubscriptionsOutput, err error)
	UpdateSubscription(input *UpdateSubscriptionInput) (output *UpdateSubscriptionOutput, err error)
	CreateTopic(input *CreateTopicInput) (output *CreateTopicOutput, err error)
	DeleteTopic(input *DeleteTopicInput) (output *DeleteTopicOutput, err error)
	GetTopicJoinSubscription(input *GetTopicJoinSubscriptionInput) (output *GetTopicJoinSubscriptionOutput, err error)
	ListTopicJoinSubscription(input *ListTopicJoinSubscriptionInput) (output *ListTopicJoinSubscriptionOutput, err error)
	CountTopicJoinSubscription(input *CountTopicJoinSubscriptionInput) (output *CountTopicJoinSubscriptionOutput, err error)
	GetTopic(input *GetTopicInput) (output *GetTopicOutput, err error)
	ListTopics(input *ListTopicsInput) (output *ListTopicsOutput, err error)
	UpdateTopic(input *UpdateTopicInput) (output *UpdateTopicOutput, err error)
	CountSubscriptionStatus(input *CountSubscriptionStatusInput) (output *CountSubscriptionStatusOutput, err error)
}
