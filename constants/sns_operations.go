package constants

import "regexp"

// SNSOperationType ...
type SNSOperationType string

const (
	// SNSOperationKey ...
	SNSOperationKey = "SNSOperationKey"

	// SNS Topic Operations
	OpCreateTopic        string = "CreateTopic"
	OpDeleteTopic        string = "DeleteTopic"
	OpGetTopicAttributes string = "GetTopicAttributes"
	OpSetTopicAttributes string = "SetTopicAttributes"
	OpListTopics         string = "ListTopics"

	// SNS Subscription Operations
	OpSubscribe                 string = "Subscribe"
	OpConfirmSubscription       string = "ConfirmSubscription"
	OpListSubscriptions         string = "ListSubscriptions"
	OpListSubscriptionsByTopic  string = "ListSubscriptionsByTopic"
	OpSetSubscriptionAttributes string = "SetSubscriptionAttributes"
	OpGetSubscriptionAttributes string = "GetSubscriptionAttributes"
	OpUnsubscribe               string = "Unsubscribe"

	// SNS Tag Operations & Others
	OpTagResource           string = "TagResource"
	OpUntagResource         string = "UntagResource"
	OpListTagsForResource   string = "ListTagsForResource"
	OpPublish               string = "Publish"
	OpDownloadCertification string = "DownloadCertification"
	OpRetryConfirm          string = "RetryConfirm"
)

var (
	OpDownloadCertificationPathRegex = regexp.MustCompile(`^/SimpleNotificationService-(?P<CertFilename>[0-9a-f]{32}).pem$`)
)
