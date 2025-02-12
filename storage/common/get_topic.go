package common

import (
	"time"

	"gorm.io/datatypes"
)

// GetTopicInput ...
type GetTopicInput struct {
	ProjectID *string
	Name      *string
	ID        *string
	_         struct{}
}

// GetTopicOutput ...
type GetTopicOutput struct {
	ID             string
	Name           string
	Creator        string
	ProjectID      string
	Tag            datatypes.JSON
	KmsMasterKeyID string
	DisplayName    string
	DeliveryPolicy datatypes.JSON
	Policy         datatypes.JSON
	Certificate    string
	PrivateKey     string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	_              struct{}
}
