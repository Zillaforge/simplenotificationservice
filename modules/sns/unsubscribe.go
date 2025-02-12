package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"fmt"
	"strings"

	"go.uber.org/zap"
)

type (
	UnsubscribeInput struct {
		InputBase
		SubscriptionID string
		TopicName      string
		_              struct{}
	}
)

func (s *SNS) Unsubscribe(input *UnsubscribeInput) (err error) {
	requestID := input.InputBase.BaseInfo.RequestID

	zap.L().With(
		zap.String(cnt.ModuleSNS, "Unsubscribe"),
		zap.String(cnt.RequestID, requestID),
		zap.Any("input", input),
	).Debug(cnt.ModuleWork)

	// call storage GetTopic
	getTopicInput := &common.GetTopicInput{
		ProjectID: &input.BaseInfo.ProjectID,
		Name:      &input.TopicName,
	}

	getTopicOutput, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"), zap.String(cnt.RequestID, requestID), zap.Any("getTopicInput", getTopicInput)).Error(err.Error())
		return err
	}
	// topic id is no data, topic not exist
	if getTopicOutput == nil {
		topicNotFoundErr := fmt.Errorf(_topicNotExistError, input.TopicName, input.BaseInfo.ProjectID)
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"), zap.String(cnt.RequestID, requestID), zap.Any("getTopicInput", getTopicInput)).Error(topicNotFoundErr.Error())
		return topicNotFoundErr
	}

	// call storage GetSubscription
	getSubscriptionInput := &common.GetSubscriptionInput{
		ID:      &input.SubscriptionID,
		TopicID: &getTopicOutput.ID,
	}
	subscription, err := storage.Use().GetSubscription(getSubscriptionInput)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetSubscription(...)"), zap.String(cnt.RequestID, requestID), zap.Any("getSubscriptionInput", getSubscriptionInput)).Error(err.Error())
		return err
	}
	// subscription not found
	if subscription == nil {
		errMessage := fmt.Errorf(_subscriptionNotFoundErrMessage, input.SubscriptionID, input.TopicName)
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetSubscription(...)"), zap.String(cnt.RequestID, requestID), zap.String("SubscriptionID", input.SubscriptionID)).Error(errMessage.Error())
		return errMessage
	}

	// check subscription status
	if subscription.Pending {
		zap.L().With(zap.String(cnt.ModuleSNS, "check subscription confirmed status"), zap.String(cnt.RequestID, requestID), zap.String("SubscriptionID", input.SubscriptionID), zap.Bool("subscription.Confirmed", subscription.Confirmed)).Error(_unsubscribePendingConfirmationErr)
		return errors.New(_unsubscribePendingConfirmationErr)
	}

	if _, err := storage.Use().DeleteSubscription(&common.DeleteSubscriptionInput{
		ID: input.SubscriptionID}); err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().DeleteSubscription(....)"),
			zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID),
			zap.String("input", input.SubscriptionID),
		).Error(err.Error())
		return fmt.Errorf(strings.ToLower("The server encountered an internal error, please contact the server administrator"))
	}

	return
}
