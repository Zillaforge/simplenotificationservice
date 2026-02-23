package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/utility"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/mviper"
)

type (
	CreateTopicInput struct {
		InputBase
		TopicName  string
		Tags       []byte
		Attributes struct {
			DeliveryPolicy *string `validate:"topic_delivery_policy"`
			DisplayName    *string
			Policy         *string `validate:"policy"`
			KmsMasterKeyId *string
		}
		_ struct{}
	}

	CreateTopicOutput struct {
		TopicName string
		_         struct{}
	}
)

const _topicExistError string = "%s topic already exists in %s project"

func (s *SNS) CreateTopic(input *CreateTopicInput) (output *CreateTopicOutput, err error) {
	zap.L().With(zap.String(cnt.ModuleSNS, "CreateTopic"), zap.String(cnt.RequestID, input.BaseInfo.RequestID)).Debug(cnt.ModuleWork)
	// Todo: Check user quota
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
	if checkTopicResp.Exist {
		return nil, fmt.Errorf(_topicExistError, input.TopicName, input.BaseInfo.ProjectID)
	}
	private, _, certificate := utility.GenX509(
		mviper.GetString("simple_notification_service.sns_certificate.common_name"),
		mviper.GetString("simple_notification_service.sns_certificate.organization"),
		mviper.GetString("simple_notification_service.sns_certificate.country"),
	)
	createTopicInput := &common.CreateTopicInput{
		Name:           input.TopicName,
		Creator:        input.BaseInfo.UserID,
		ProjectID:      input.BaseInfo.ProjectID,
		Tag:            input.Tags,
		KmsMasterKeyID: input.Attributes.KmsMasterKeyId,
		DisplayName:    input.Attributes.DisplayName,
		Certificate:    certificate,
		PrivateKey:     private,
		DeliveryPolicy: input.stringToMarshal(input.Attributes.DeliveryPolicy),
		Policy:         input.stringToMarshal(input.Attributes.Policy),
	}
	if _, err = storage.Use().CreateTopic(createTopicInput); err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().CreateTopic(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", createTopicInput),
		).Error(err.Error())
		return nil, err
	}
	return &CreateTopicOutput{
		TopicName: input.TopicName,
	}, nil
}

func (s *CreateTopicInput) stringToMarshal(val *string) []byte {
	if val != nil {
		jsonMap := make(map[string]interface{})
		if err := json.Unmarshal([]byte(*val), &jsonMap); err != nil {
			// ToDo: define error message
			zap.L().With(
				zap.String(cnt.Controller, "json.Unmarshal(...)"),
				zap.String(cnt.RequestID, s.InputBase.BaseInfo.RequestID),
				zap.Any("input", val),
			).Error(err.Error())
			return nil
		}
		output, err := json.Marshal(jsonMap)
		if err != nil {
			// ToDo: define error message
			zap.L().With(
				zap.String(cnt.Controller, "json.Marshal(...)"),
				zap.String(cnt.RequestID, s.InputBase.BaseInfo.RequestID),
				zap.Any("input", jsonMap),
			).Error(err.Error())
			return nil
		}
		return output
	}
	return nil
}
