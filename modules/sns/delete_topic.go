package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"

	"go.uber.org/zap"
)

type (
	DeleteTopicInput struct {
		InputBase
		TopicName string
		_         struct{}
	}
)

func (s *SNS) DeleteTopic(input *DeleteTopicInput) (err error) {
	zap.L().With(zap.String(cnt.ModuleSNS, "DeleteTopic"), zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Debug(cnt.ModuleWork)
	deleteTopicInput := &common.DeleteTopicInput{
		Name:      input.TopicName,
		ProjectID: input.BaseInfo.ProjectID,
	}
	if _, err = storage.Use().DeleteTopic(deleteTopicInput); err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().DeleteTopic(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", deleteTopicInput),
		).Error(err.Error())
		return err
	}
	return nil
}
