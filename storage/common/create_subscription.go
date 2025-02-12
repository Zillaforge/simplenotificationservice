package common

import "gorm.io/datatypes"

// CreateSubscriptionInput ...
type CreateSubscriptionInput struct {
	ID                 string
	TopicID            string
	Protocol           string
	Endpoint           string
	FilterPolicy       datatypes.JSON
	DeliveryPolicy     datatypes.JSON
	RedrivePolicy      datatypes.JSON
	RawMessageDelivery *bool
	Pending            bool
	Confirmed          bool
	Deleted            bool
	Creator            string
	_                  struct{}
}

// CreateSubscriptionOutput ...
type CreateSubscriptionOutput struct {
	ID string
	_  struct{}
}
