package arn

import (
	cnt "SimpleNotificationService/constants"
	"errors"
	"fmt"
	"regexp"
)

const _subArnFmt = "(?P<subscription_id>[a-zA-Z0-9-_]+)"

var _subArnRegex *regexp.Regexp

type SubscriptionArn struct {
	TopicArn
	SubscriptionID string
}

func ParseSubscriptionArn(subscriptionArn string) (arn *SubscriptionArn, err error) {
	// Subscription ARN input example : "arn:aws:sns:default:698519295917:My-Topic:6b0e71bd-7e97-4d97-80ce-4a0994e55286"
	if _subArnRegex == nil {
		_subArnRegex = regexp.MustCompile(fmt.Sprintf(_topicArnFmt+":"+_subArnFmt+"$",
			_prefix, _partition, _service, _region))
	}

	arn = &SubscriptionArn{}
	match := _subArnRegex.FindStringSubmatch(subscriptionArn)

	if len(_subArnRegex.FindStringSubmatch(subscriptionArn)) == 0 {
		return arn, errors.New(cnt.ArnFormatErr + ", ARN:" + subscriptionArn)
	}

	for i, name := range _subArnRegex.SubexpNames() {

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
			case "subscription_id":
				arn.SubscriptionID = match[i]
			}
		}
	}

	return arn, nil
}
