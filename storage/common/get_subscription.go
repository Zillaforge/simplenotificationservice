package common

import (
	"time"

	"gorm.io/datatypes"
)

// GetSubscriptionInput ...
type GetSubscriptionInput struct {
	ID       *string
	TopicID  *string
	Protocol *string
	Endpoint *string
	_        struct{}
}

// GetSubscriptionOutput ...
type GetSubscriptionOutput struct {
	ID                        string
	TopicID                   string
	Protocol                  string
	Endpoint                  string
	FilterPolicy              datatypes.JSON
	DeliveryPolicy            datatypes.JSON
	RedrivePolicy             datatypes.JSON
	RawMessageDelivery        bool
	Pending                   bool
	Deleted                   bool
	Confirmed                 bool
	AuthenticateOnUnsubscribe bool
	Creator                   string
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
	_                         struct{}
}
