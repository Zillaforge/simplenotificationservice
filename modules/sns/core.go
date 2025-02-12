package sns

var globalSNS SNSInterface = &SNS{}

type (
	SNSInterface interface {
		// Topics
		CreateTopic(input *CreateTopicInput) (output *CreateTopicOutput, err error)
		DeleteTopic(input *DeleteTopicInput) (err error)
		ListTopics(input *ListTopicsInput) (output *ListTopicsOutput, err error)
		SetTopicAttributes(input *SetTopicAttributesInput) (err error)
		GetTopicAttributes(input *GetTopicAttributesInput) (output *GetTopicAttributesOutput, err error)

		// Subscriptions
		Subscribe(input *SubscribeInput) (output *SubscribeOutput, err error)
		Unsubscribe(input *UnsubscribeInput) (err error)
		ConfirmSubscription(input *ConfirmSubscriptionInput) (output *ConfirmSubscriptionOutput, err error)
		ListSubscriptions(input *ListSubscriptionsInput) (output *ListSubscriptionsOutput, err error)
		ListSubscriptionsByTopic(input *ListSubscriptionsByTopicInput) (output *ListSubscriptionsByTopicOutput, err error)
		GetSubscriptionAttributes(input *GetSubscriptionAttributesInput) (output *GetSubscriptionAttributesOutput, err error)
		SetSubscriptionAttributes(input *SetSubscriptionAttributesInput) (err error)

		// Publish
		Publish(input *PublishInput) (output *PublishOutput, err error)

		// Resources
		TagResource(input *TagResourceInput) (err error)
		UntagResource(input *UntagResourceInput) (err error)
		ListTagsForResources(input *ListTagsForResourcesInput) (output *ListTagsForResourcesOutput, err error)

		// Others
		RetryConfirm(input *RetryConfirmInput) (output *RetryConfirmOutput, err error)
		DownloadCertification(input *DownloadCertificationInput) (output *DownloadCertificationOutput, err error)
	}
)
type SNS struct {
}

func ReplaceGlobal(instance SNSInterface) {
	globalSNS = instance
}

func CreateTopic(input *CreateTopicInput) (output *CreateTopicOutput, err error) {
	return globalSNS.CreateTopic(input)
}

func DeleteTopic(input *DeleteTopicInput) (err error) {
	return globalSNS.DeleteTopic(input)
}

func ListTopics(input *ListTopicsInput) (output *ListTopicsOutput, err error) {
	return globalSNS.ListTopics(input)
}

func SetTopicAttributes(input *SetTopicAttributesInput) (err error) {
	return globalSNS.SetTopicAttributes(input)
}

func GetTopicAttributes(input *GetTopicAttributesInput) (output *GetTopicAttributesOutput, err error) {
	return globalSNS.GetTopicAttributes(input)
}

func Subscribe(input *SubscribeInput) (output *SubscribeOutput, err error) {
	return globalSNS.Subscribe(input)
}

func Unsubscribe(input *UnsubscribeInput) (err error) {
	return globalSNS.Unsubscribe(input)
}

func ConfirmSubscription(input *ConfirmSubscriptionInput) (output *ConfirmSubscriptionOutput, err error) {
	return globalSNS.ConfirmSubscription(input)
}

func ListSubscriptions(input *ListSubscriptionsInput) (output *ListSubscriptionsOutput, err error) {
	return globalSNS.ListSubscriptions(input)
}

func ListSubscriptionsByTopic(input *ListSubscriptionsByTopicInput) (output *ListSubscriptionsByTopicOutput, err error) {
	return globalSNS.ListSubscriptionsByTopic(input)
}

func GetSubscriptionAttributes(input *GetSubscriptionAttributesInput) (output *GetSubscriptionAttributesOutput, err error) {
	return globalSNS.GetSubscriptionAttributes(input)
}

func SetSubscriptionAttributes(input *SetSubscriptionAttributesInput) (err error) {
	return globalSNS.SetSubscriptionAttributes(input)
}

func Publish(input *PublishInput) (output *PublishOutput, err error) {
	return globalSNS.Publish(input)
}

func TagResource(input *TagResourceInput) (err error) {
	return globalSNS.TagResource(input)
}

func UntagResource(input *UntagResourceInput) (err error) {
	return globalSNS.UntagResource(input)
}

func ListTagsForResources(input *ListTagsForResourcesInput) (output *ListTagsForResourcesOutput, err error) {
	return globalSNS.ListTagsForResources(input)
}

func RetryConfirm(input *RetryConfirmInput) (output *RetryConfirmOutput, err error) {
	return globalSNS.RetryConfirm(input)
}

func DownloadCertification(input *DownloadCertificationInput) (output *DownloadCertificationOutput, err error) {
	return globalSNS.DownloadCertification(input)
}
