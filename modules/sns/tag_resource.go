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
	TagResourceInput struct {
		InputBase
		TopicName string
		Tags      []ctl.TagEntity
		_         struct{}
	}
)

func (s *SNS) TagResource(input *TagResourceInput) (err error) {
	requestID := input.BaseInfo.RequestID
	projectID := input.BaseInfo.ProjectID

	zap.L().With(zap.String(cnt.ModuleSNS, "TagResource"), zap.String(cnt.RequestID, requestID), zap.Any("input", input)).Debug(cnt.ModuleWork)

	// call storage GetTopic
	getTopicInput := &common.GetTopicInput{
		ProjectID: &projectID,
		Name:      &input.TopicName,
	}
	topicInfo, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"), zap.String(cnt.RequestID, requestID), zap.Any("getTopicInput", getTopicInput)).Error(err.Error())
		return err
	}
	// topic id is no data, topic not exist
	if topicInfo == nil {
		topicNotFoundErr := fmt.Errorf(_topicNotExistError, *getTopicInput.Name, *getTopicInput.ProjectID)
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"), zap.String(cnt.RequestID, requestID), zap.Any("getTopicInput", getTopicInput)).Error(topicNotFoundErr.Error())
		return topicNotFoundErr
	}

	// Unmarshal old tag
	oldTag := make(map[string]string)
	if err = json.Unmarshal(topicInfo.Tag, &oldTag); err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "json.Unmarshal(...)"), zap.String(cnt.RequestID, requestID), zap.Any("topicInfo.Tag", topicInfo.Tag)).Error(_jsonUnmarshalErr)
		return errors.New(_jsonUnmarshalErr)
	}

	// process input tag, TODO: check duplicated Key will move to controller
	newTag := make(map[string]string)
	for _, tag := range input.Tags {
		if newTag[tag.Key] == "" {
			newTag[tag.Key] = tag.Value
		} else {
			duplicatedKeysError := fmt.Errorf(_duplicatedKeysError)
			zap.L().With(zap.String(cnt.ModuleSNS, "process input tag"), zap.String(cnt.RequestID, requestID), zap.Any("input.Tags", input.Tags)).Error(duplicatedKeysError.Error())
			return duplicatedKeysError
		}
	}

	// combine oldTag, newTag
	updateTag := oldTag
	for key := range newTag {
		updateTag[key] = newTag[key]
	}

	// 將 Tags 由 Maps 轉成 Bytes
	tagsBytes, err := json.Marshal(updateTag)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "json.Marshal(...)"), zap.String(cnt.RequestID, requestID), zap.Any("updateTag", updateTag)).Error(_jsonUnmarshalErr)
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
			zap.String(cnt.ModuleSNS, "storage.Use().UpdateTopic(...)"), zap.String(cnt.RequestID, requestID), zap.Any("updateTag", updateTag)).Error(err.Error())
		return err
	}
	return
}
