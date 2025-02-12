package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"fmt"

	"go.uber.org/zap"
)

type (
	ConfirmSubscriptionInput struct {
		InputBase
		TopicID     string
		TopicName   string
		SubscribeID string
		_           struct{}
	}

	ConfirmSubscriptionOutput struct {
		SubscriptionID string
		_              struct{}
	}
)

func (s *SNS) ConfirmSubscription(input *ConfirmSubscriptionInput) (output *ConfirmSubscriptionOutput, err error) {

	zap.L().With(
		zap.String(cnt.ModuleSNS, "ConfirmSubscription"),
		zap.String(cnt.RequestID, input.BaseInfo.RequestID),
		zap.Any("input", input),
	).Debug(cnt.ModuleWork)

	checkTopicInput := &common.CheckTopicInput{
		ProjectID: &input.BaseInfo.ProjectID,
		Name:      &input.TopicName,
	}

	checkTopicResp, err := storage.Use().CheckTopic(checkTopicInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().CheckTopic(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", checkTopicInput),
		).Error(err.Error())
		return nil, err
	}

	if !checkTopicResp.Exist {
		return nil, fmt.Errorf("topic %s not exist in %s project", input.TopicName, input.BaseInfo.ProjectID)
	}

	getSubscription, err := storage.Use().GetSubscription(&common.GetSubscriptionInput{ID: &input.SubscribeID})
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().GetSubscription(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.String("subscriptionID", input.SubscribeID),
		).Debug(cnt.ModuleWork)
		return nil, err
	}

	// subscription id is no data,subscription not exist
	if getSubscription == nil {
		errMesage := "subscription is not exist"
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().GetSubscription(...)"),
			zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID),
			zap.String("subscriptionID", input.SubscribeID),
		).Error(errMesage)
		return nil, errors.New(errMesage)
	}
	if getSubscription.TopicID != input.TopicID {
		errMesage := "subscription topicID and input.topicID not match"
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().GetSubscription(...)"),
			zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID),
			zap.Any("subscriptionID.TopicID", getSubscription.TopicID),
			zap.Any("input.TopicID", input.TopicID),
		).Error(errMesage)
		return nil, errors.New(errMesage)
	}
	if getSubscription.Confirmed {
		errMesage := "subscription is confirmed"
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().GetSubscription(...)"),
			zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID),
			zap.String("subscriptionID", input.SubscribeID),
		).Error(errMesage)
		return nil, errors.New(errMesage)
	}

	if _, err := storage.Use().UpdateSubscription(&common.UpdateSubscriptionInput{
		ID: &input.SubscribeID,
		Data: &map[string]interface{}{
			"Pending":   false,
			"Confirmed": true,
			"Deleted":   false,
		},
	}); err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().UpdateSubscription(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", input),
		).Debug(cnt.ModuleWork)
		return nil, err
	}
	return &ConfirmSubscriptionOutput{SubscriptionID: getSubscription.ID}, nil
}
