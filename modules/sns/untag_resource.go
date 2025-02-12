package sns

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"encoding/json"
	"errors"
	"fmt"

	"go.uber.org/zap"
)

type (
	UntagResourceInput struct {
		InputBase
		TopicName string
		TagKeys   []ctl.TagKeyEntity
		_         struct{}
	}
)

func (s *SNS) UntagResource(input *UntagResourceInput) (err error) {

	projectID := input.InputBase.BaseInfo.ProjectID
	requestID := input.InputBase.BaseInfo.RequestID

	zap.L().With(
		zap.String(cnt.ModuleSNS, "UntagResource"),
		zap.String(cnt.RequestID, requestID),
		zap.Any("input", input),
	).Debug(cnt.ModuleWork)

	getTopicInput := &common.GetTopicInput{
		ProjectID: &projectID,
		Name:      &input.TopicName,
	}
	topicInfo, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getTopicInput", getTopicInput),
		).Error(err.Error())
		return err
	}
	// topic id is no data, topic not exist
	if topicInfo == nil {
		topicNotFoundErr := fmt.Errorf(_topicNotExistError, *getTopicInput.Name, *getTopicInput.ProjectID)
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getTopicInput", getTopicInput),
		).Error(topicNotFoundErr.Error())
		return topicNotFoundErr
	}

	oldTagKeys := make(map[string]string)
	if err = json.Unmarshal(topicInfo.Tag, &oldTagKeys); err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "json.Unmarshal(...)"), zap.String(cnt.RequestID, requestID), zap.Any("topicInfo.Tag", topicInfo.Tag)).Error(_jsonUnmarshalErr)
		return errors.New(_jsonUnmarshalErr)
	}

	for _, tag := range input.TagKeys {
		delete(oldTagKeys, tag.Key)
	}

	// 將 Tags 由 Maps 轉成 Bytes
	tagsBytes, err := json.Marshal(oldTagKeys)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", oldTagKeys),
		).Error(_jsonUnmarshalErr)
		return errors.New(_jsonUnmarshalErr)
	}

	// call storage UpdateTopic
	_, err = storage.Use().UpdateTopic(&common.UpdateTopicInput{
		Name:      &input.TopicName,
		ProjectID: &projectID,
		Data:      &map[string]interface{}{"tag": tagsBytes},
	})
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().UpdateTopic(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", oldTagKeys),
		).Error(err.Error())
		return err
	}
	return
}
