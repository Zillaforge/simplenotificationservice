package sns

import (
	cnt "SimpleNotificationService/constants"
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage"
	storComm "SimpleNotificationService/storage/common"
	"errors"

	"go.uber.org/zap"
)

type (
	PublishInput struct {
		InputBase
		TopicName        string
		Message          string
		MsgAttrsStr      string
		Subject          string
		MessageStructure string
		_                struct{}
	}

	PublishOutput struct {
		MessageId string
	}
)

func (s *SNS) Publish(input *PublishInput) (output *PublishOutput, err error) {
	zap.L().With(zap.String(cnt.ModuleSNS, "Publish"), zap.Any("input", input), zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Debug(cnt.ModuleWork)

	getTopicInput := &storComm.GetTopicInput{
		Name:      &input.TopicName,
		ProjectID: &input.BaseInfo.ProjectID,
	}
	topicInfo, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(zap.String("sns.Publish", "storage.Use.GetTopic(...)"), zap.Any("GetTopicInput", getTopicInput), zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Error(err.Error())
		return nil, err
	}
	// topic id is no data,topic not exist
	if topicInfo == nil {
		errMesage := "topic is not exist"
		zap.L().With(zap.String("sns.Publish", "storage.Use.GetTopic(...)"), zap.Any("getTopicInput", getTopicInput), zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Error(errMesage)
		return nil, errors.New(errMesage)
	}

	snsMsg := &mqOps.SendMessageInput{
		Header: &mqOps.SendMessageHeader{
			TopicID:          topicInfo.ID,
			EmailSubject:     input.Subject,
			MessageStructure: input.MessageStructure,
			SenderID:         input.BaseInfo.UserID,
			MsgAttrsStr:      input.MsgAttrsStr,
			RequestID:        input.BaseInfo.RequestID,
		},
		Body: []byte(input.Message),
	}
	res, err := mqOps.SendMessage(snsMsg)
	if err != nil {
		zap.L().With(zap.String("sns.Publish", "mqOps.SendMessage(...)"), zap.Any("sns message", snsMsg), zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Error(err.Error())
		return nil, err
	}

	output = &PublishOutput{
		MessageId: res.MessageID,
	}

	return output, err
}
