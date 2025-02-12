package arn

import (
	cnt "SimpleNotificationService/constants"
	"errors"
	"fmt"
	"regexp"
)

const _topicArnFmt = "^(?P<arn>%s):(?P<partition>%s):(?P<service>%s):(?P<region>%s):(?P<project_id>[a-zA-Z0-9-_]+):(?P<topic_name>[a-zA-Z0-9-_]+)"

var _topicRegex *regexp.Regexp

type TopicArn struct {
	Arn       string
	Partition string
	Region    string
	Service   string
	ProjectID string
	TopicName string
}

func ParseTopicArn(topicArn string) (arn *TopicArn, err error) {
	// Topic ARN input example : "arn:aws:sns:default:698519295917:My-Topic"
	if _topicRegex == nil {
		_topicRegex = regexp.MustCompile(fmt.Sprintf(_topicArnFmt+"$", _prefix, _partition, _service, _region))
	}

	arn = &TopicArn{}
	match := _topicRegex.FindStringSubmatch(topicArn)

	if len(_topicRegex.FindStringSubmatch(topicArn)) == 0 {
		return arn, errors.New(cnt.ArnFormatErr + ", Arn:" + topicArn)
	}

	for i, name := range _topicRegex.SubexpNames() {

		if i > 0 && i <= len(match) {
			switch name {
			case "arn":
				arn.Arn = match[i]
			case "partition":
				arn.Partition = match[i]
			case "service":
				arn.Service = match[i]
			case "region":
				arn.Region = match[i]
			case "project_id":
				arn.ProjectID = match[i]
			case "topic_name":
				arn.TopicName = match[i]
			}
		}
	}

	return arn, nil
}
