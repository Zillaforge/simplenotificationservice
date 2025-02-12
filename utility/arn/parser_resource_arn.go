package arn

func ParseResourceArn(resourceArn string) (arn *TopicArn, err error) {
	return ParseTopicArn(resourceArn)
}
