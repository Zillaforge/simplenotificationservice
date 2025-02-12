package sns

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
)

type (
	ListTagsForResourcesInput struct {
		InputBase
		TopicName string
		_         struct{}
	}

	ListTagsForResourcesOutput struct {
		Tags []ctl.TagEntity
		_    struct{}
	}
)

func (s *SNS) ListTagsForResources(input *ListTagsForResourcesInput) (output *ListTagsForResourcesOutput, err error) {
	zap.L().With(zap.String(cnt.ModuleSNS, "ListTagsForResources"),
		zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID)).Debug(cnt.ModuleWork)

	// List all tags of a specific topic
	getTopicInput := &common.GetTopicInput{
		ProjectID: &input.BaseInfo.ProjectID,
		Name:      &input.TopicName,
	}
	topicInfo, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"),
			zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID),
			zap.Any("GetTopicInput", getTopicInput)).Error(err.Error())
		return nil, err
	}
	if topicInfo == nil { // Topic does not exist
		topicNotFoundErr := fmt.Errorf(_topicNotExistError, *getTopicInput.Name, *getTopicInput.ProjectID)
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"),
			zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID),
			zap.Any("GetTopicInput", getTopicInput)).Error(topicNotFoundErr.Error())
		return nil, topicNotFoundErr
	}

	tags := []ctl.TagEntity{}
	if err := json.Unmarshal(topicInfo.Tag, &tags); err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID),
			zap.Any("topicInfo.Tag", topicInfo.Tag)).Error(err.Error())
		return nil, err
	}
	output = &ListTagsForResourcesOutput{
		Tags: tags,
	}
	return output, nil
}
