package common

import (
	"time"

	"gorm.io/datatypes"
)

// ListSubscriptionsInput ...
type ListSubscriptionsInput struct {
	TopicID    *string
	Confirmed  *bool
	Pagination *Pagination
}

// Pagination ...
type Pagination struct {
	Limit  int
	Offset int
}

// ListSubscriptionsOutput ...
type ListSubscriptionsOutput struct {
	Subscriptions []SubscriptionInfo
}

// SubscriptionInfo ...
type SubscriptionInfo struct {
	ID                 string
	TopicID            string
	Protocol           string
	Endpoint           string
	FilterPolicy       datatypes.JSON
	DeliveryPolicy     datatypes.JSON
	RedrivePolicy      datatypes.JSON
	RawMessageDelivery bool
	Pending            bool
	Deleted            bool
	Confirmed          bool
	Creator            string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
