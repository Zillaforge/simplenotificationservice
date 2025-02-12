package arn

import "strings"

var _prefix, _partition, _service, _region string

func Init(prefix, partition, service, region string) {
	_prefix = prefix
	_partition = partition
	_service = service
	_region = region
}

func NewTopicArn(projectID, topicName string) (topicArn string) {
	return strings.Join([]string{_prefix, _partition, _service, _region, projectID, topicName}, ":")
}

func NewSubscriptionArn(topicArn, subscriptionID string) (subscriptionArn string) {
	return strings.Join([]string{topicArn, subscriptionID}, ":")
}
