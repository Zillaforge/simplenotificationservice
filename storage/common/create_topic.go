package common

import "gorm.io/datatypes"

// CreateTopicInput ...
type CreateTopicInput struct {
	ID             string
	Name           string
	Creator        string
	ProjectID      string
	Tag            datatypes.JSON
	KmsMasterKeyID *string
	DisplayName    *string
	Certificate    string
	PrivateKey     string
	DeliveryPolicy datatypes.JSON
	Policy         datatypes.JSON
	_              struct{}
}

// CreateTopicOutput ...
type CreateTopicOutput struct {
	_ struct{}
}
