package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"

	"go.uber.org/zap"
)

type (
	SetTopicAttributesInput struct {
		InputBase
		TopicName      string
		AttributeName  string
		AttributeValue interface{}
		_              struct{}
	}
)

func (s *SNS) SetTopicAttributes(input *SetTopicAttributesInput) (err error) {
	zap.L().With(
		zap.String(cnt.ModuleSNS, "SetTopicAttributes"),
		zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Debug(cnt.ModuleWork)

	attrName := input.AttributeName
	attrValue := input.AttributeValue

	data := make(map[string]interface{})
	data[attrName] = attrValue

	_, err = storage.Use().UpdateTopic(&common.UpdateTopicInput{
		Name:      &input.TopicName,
		ProjectID: &input.BaseInfo.ProjectID,
		Data:      &data,
	})
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().UpdateTopic"),
			zap.Any(attrName, attrValue),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Error(err.Error())
		return err
	}

	return nil
}
