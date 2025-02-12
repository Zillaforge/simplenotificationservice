package common

import (
	"time"
)

// ListTopicsInput ...
type ListTopicsInput struct {
	ProjectID string
	Limit     int
	Offset    int
}

// ListTopicOutput ...
type ListTopicsOutput struct {
	Topics []TopicInfo
}

type TopicInfo struct {
	ID             string
	Name           string
	Creator        string
	ProjectID      string
	Tag            string
	KmsMasterKeyID string
	DisplayName    string
	Certificate    string
	PrivateKey     string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	_              struct{}
}
