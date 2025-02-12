package sns

import (
	cnt "SimpleNotificationService/constants"
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"fmt"

	"go.uber.org/zap"
)

type (
	// RetryConfirmInput ...
	RetryConfirmInput struct {
		InputBase
		TopicName string
		Endpoint  string
		Protocol  string
		_         struct{}
	}
	// RetryConfirmOutput ...
	RetryConfirmOutput struct {
		SubscriptionID string
	}
)

// RetryConfirm ...
func (s *SNS) RetryConfirm(input *RetryConfirmInput) (output *RetryConfirmOutput, err error) {
	requestID := input.BaseInfo.RequestID
	zap.L().With(
		zap.String(cnt.ModuleSNS, "RetryConfirmSubscription"),
		zap.String(cnt.RequestID, requestID),
		zap.Any("RetryConfirmInput", input),
	).Debug(cnt.ModuleWork)
	// check topic exist and get topic information
	getTopicInput := &common.GetTopicInput{ProjectID: &input.BaseInfo.ProjectID, Name: &input.TopicName}
	getTopicResp, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use.GetTopic(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getTopicInput", getTopicInput),
		).Error(err.Error())
		return nil, err
	}
	// topic not found
	if getTopicResp == nil {
		errMesage := fmt.Errorf(_topicNotExistError, input.TopicName, input.BaseInfo.ProjectID).Error()
		zap.L().With(
			zap.String(cnt.ModuleSNS, "check topic is nil"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getTopicInput", getTopicInput),
		).Error(errMesage)
		return nil, errors.New(errMesage)
	}

	// check subscription exist and get subscription info (use TopicID,Protocol,Endpoint)
	getSubscriptionInput := &common.GetSubscriptionInput{TopicID: &getTopicResp.ID, Protocol: &input.Protocol, Endpoint: &input.Endpoint}
	getSubscriptionResp, err := storage.Use().GetSubscription(getSubscriptionInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use.GetSubscription(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getSubscriptionInput", getSubscriptionInput),
		).Error(err.Error())
		return nil, err
	}
	// subscription not found
	if getSubscriptionResp == nil {
		errMesage := "subscription is not exist"
		zap.L().With(
			zap.String(cnt.ModuleSNS, "check subscription is nil"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getTopicInput", getSubscriptionInput),
		).Error(errMesage)
		return nil, errors.New(errMesage)
	}
	// check subscription status is no confirm
	if getSubscriptionResp.Confirmed {
		errMesage := "subscription is already confirm"
		zap.L().With(
			zap.String(cnt.ModuleSNS, "check subscription confirm status"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getTopicInput", getSubscriptionInput),
		).Error(errMesage)
		return nil, errors.New(errMesage)
	}

	// send the confirm message
	sendConfirmMsgInput := &mqOps.SendConfirmMessageInput{
		Header: &mqOps.SendConfirmMessageHeader{
			TopicID:        getTopicResp.ID,
			SubscriptionID: getSubscriptionResp.ID,
			RequestID:      requestID,
		},
	}
	_, err = mqOps.SendConfirmMessage(sendConfirmMsgInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, " mqOps.SendConfirmMessage"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("sendConfirmMsgInput", sendConfirmMsgInput),
		).Error(err.Error())
		return nil, err
	}
	return &RetryConfirmOutput{SubscriptionID: getSubscriptionResp.ID}, nil
}
