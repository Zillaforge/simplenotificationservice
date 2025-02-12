package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"

	"go.uber.org/zap"
)

type (
	SetSubscriptionAttributesInput struct {
		InputBase
		SubscriptionID string
		TopicName      string
		AttributeName  string
		AttributeValue interface{}
		_              struct{}
	}
)

func (s *SNS) SetSubscriptionAttributes(input *SetSubscriptionAttributesInput) (err error) {
	zap.L().With(zap.String(cnt.ModuleSNS, "SetSubscriptionAttributes"), zap.Any("SetSubscriptionAttributesInput input: ", input), zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Debug(cnt.ModuleWork)

	data := make(map[string]interface{})
	data[input.AttributeName] = input.AttributeValue

	zap.L().With(zap.String(cnt.ModuleSNS, "SetSubscriptionAttributes"), zap.Any("input.SubscriptionID ", input.SubscriptionID), zap.Any("data ", data)).Debug(cnt.ModuleWork)

	// check subscription exist
	checkSubscriptionInput := &common.CheckSubscriptionInput{
		ID: &input.SubscriptionID,
	}
	output, err := storage.Use().CheckSubscription(checkSubscriptionInput)

	if err != nil {
		zap.L().With(zap.String("SetSubscriptionAttributes", "storage.Use().CheckSubscription(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("CheckSubscriptionInput", checkSubscriptionInput)).Error(err.Error())
		return err
	} else if !output.Exist {
		errMesage := "subscription is not exist"
		zap.L().With(zap.String("SetSubscriptionAttributes", "storage.Use().CheckSubscription(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", checkSubscriptionInput)).Error(errMesage)
		return errors.New(errMesage)
	}
	zap.L().With(zap.String(cnt.ModuleSNS, "SetSubscriptionAttributes"), zap.Any("output ", output)).Debug(cnt.ModuleWork)

	// check topic exist
	checkTopicInput := &common.CheckTopicInput{
		ProjectID: &input.BaseInfo.ProjectID,
		Name:      &input.TopicName,
	}

	checkTopicoOutput, err := storage.Use().CheckTopic(checkTopicInput)

	if err != nil {
		zap.L().With(zap.String("SetSubscriptionAttributes", "storage.Use().CheckTopic(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("CheckTopic", checkTopicInput)).Error(err.Error())
		return err
	} else if !checkTopicoOutput.Exist {
		errMesage := "topic is not exist"

		zap.L().With(zap.String("SetSubscriptionAttributes", "storage.Use().CheckTopic(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", checkTopicInput)).Error(errMesage)
		return errors.New(errMesage)
	}

	_, err = storage.Use().UpdateSubscription(&common.UpdateSubscriptionInput{
		ID:   &input.SubscriptionID,
		Data: &data,
	})
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().UpdateSubscription(...)"),
			zap.String("input.SubscriptionID ", input.SubscriptionID),
			zap.Any("data ", data),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Error(err.Error())
		return err
	}

	return nil
}
