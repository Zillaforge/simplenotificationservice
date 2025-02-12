package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/deliverypolicy"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"strconv"

	"go.uber.org/zap"
)

type (
	GetSubscriptionAttributesInput struct {
		InputBase
		SubscriptionID string
		_              struct{}
	}

	GetSubscriptionAttributesOutput struct {
		Attributes struct {
			ConfirmationWasAuthenticated string
			DeliveryPolicy               string
			EffectiveDeliveryPolicy      string
			FilterPolicy                 string
			Owner                        string
			PendingConfirmation          string
			RawMessageDelivery           string
			RedrivePolicy                string
			SubscriptionID               string
			TopicName                    string
			Protocol                     string
			Endpoint                     string
		}
		_ struct{}
	}
)

func (s *SNS) GetSubscriptionAttributes(input *GetSubscriptionAttributesInput) (output *GetSubscriptionAttributesOutput, err error) {
	zap.L().With(zap.String(cnt.ModuleSNS, "GetSubscriptionAttributes"), zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Debug(cnt.ModuleWork)

	// Get Subscription Info
	getSubscriptionInput := &common.GetSubscriptionInput{
		ID: &input.SubscriptionID,
	}
	subscription, err := storage.Use().GetSubscription(getSubscriptionInput)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetSubscription(...)"), zap.String(cnt.RequestID, input.BaseInfo.RequestID), zap.Any("input", getSubscriptionInput)).Error(err.Error())
		return nil, err
	}
	if subscription == nil {
		errMessage := "subscription does not exist"
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetSubscription(...)"), zap.String(cnt.RequestID, input.BaseInfo.RequestID), zap.Any("input", getSubscriptionInput)).Error(errMessage)
		return nil, errors.New(errMessage)
	}

	// Get Topic Info (name and DeliveryPolicy)
	getTopicInput := &common.GetTopicInput{
		ProjectID: &input.BaseInfo.ProjectID,
		ID:        &subscription.TopicID,
	}
	topic, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"), zap.String(cnt.RequestID, input.BaseInfo.RequestID), zap.Any("input", getTopicInput)).Error(err.Error())
		return nil, err
	}
	if topic == nil {
		errMessage := "topic does not exist"
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"), zap.String(cnt.RequestID, input.BaseInfo.RequestID), zap.Any("input", getTopicInput)).Error(errMessage)
		return nil, errors.New(errMessage)
	}

	output = &GetSubscriptionAttributesOutput{}
	output.Attributes.ConfirmationWasAuthenticated = strconv.FormatBool(subscription.AuthenticateOnUnsubscribe)
	output.Attributes.PendingConfirmation = strconv.FormatBool(subscription.Pending)
	output.Attributes.DeliveryPolicy = subscription.DeliveryPolicy.String()
	output.Attributes.FilterPolicy = subscription.FilterPolicy.String()
	output.Attributes.Owner = subscription.Creator
	output.Attributes.RawMessageDelivery = strconv.FormatBool(subscription.RawMessageDelivery)
	output.Attributes.RedrivePolicy = subscription.RedrivePolicy.String()
	output.Attributes.SubscriptionID = subscription.ID
	output.Attributes.TopicName = topic.Name
	output.Attributes.Protocol = subscription.Protocol
	output.Attributes.Endpoint = subscription.Endpoint

	// EffectiveDeliveryPolicy 需要特別處理
	// 參考：http://10.78.26.44:30000/aes/simplenotificationservice/-/wikis/Delivery-Policy
	topicDP := &deliverypolicy.TopicDeliveryPolicy{}
	topicEffectiveDeliveryPolicy, err := topicDP.GetTopicEffectiveDeliveryPolicy(topic.DeliveryPolicy.String())
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "getTopicEffectiveDeliveryPolicy(...)"), zap.Any("input", topic.DeliveryPolicy.String())).Error(err.Error())
		return nil, err
	}
	subDP := &deliverypolicy.SubscriptionDeliveryPolicy{}
	subscriptionEffectiveDeliveryPolicy, err := subDP.GetSubscriptionEffectiveDeliveryPolicy(subscription.DeliveryPolicy.String(), topicEffectiveDeliveryPolicy)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "getSubscriptionEffectiveDeliveryPolicy(...)"),
			zap.Any("subscriptionDeliveryPolicy", subscription.DeliveryPolicy.String()),
			zap.Any("topicDeliveryPolicy", topicEffectiveDeliveryPolicy)).Error(err.Error())
		return nil, err
	}
	output.Attributes.EffectiveDeliveryPolicy = subscriptionEffectiveDeliveryPolicy

	return output, nil
}
