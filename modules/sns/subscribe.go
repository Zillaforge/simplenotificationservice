package sns

import (
	cnt "SimpleNotificationService/constants"
	fp "SimpleNotificationService/modules/filterpolicy"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"encoding/json"
	"errors"
	"strconv"

	"go.uber.org/zap"
)

type (
	RedrivePolicyStruct struct {
		DeadLetterTargetArn string `json:"deadLetterTargetArn"`
	}
	SubscribeInput struct {
		InputBase
		TopicName  string
		Endpoint   string
		Protocol   string
		Attributes struct {
			DeliveryPolicy     *string `validate:"policy"`
			FilterPolicy       *string `validate:"policy"`
			RawMessageDelivery *string
			RedrivePolicy      *string `validate:"policy"`
		}
		_ struct{}
	}

	SubscribeOutput struct {
		SubscriptionID string
		_              struct{}
	}
)

func (s *SNS) Subscribe(input *SubscribeInput) (output *SubscribeOutput, err error) {

	var setVal bool

	zap.L().With(
		zap.String(cnt.ModuleSNS, "Subscribe"),
		zap.String(cnt.RequestID, input.BaseInfo.RequestID),
	).Debug(cnt.ModuleWork)

	getTopicInput := &common.GetTopicInput{
		ProjectID: &input.BaseInfo.ProjectID,
		Name:      &input.TopicName,
	}

	getTopicResp, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use.GetTopic(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("getTopicInput", getTopicInput),
		).Error(err.Error())
		return nil, err
	}

	if getTopicResp == nil {
		errMesage := "topic is not exist"
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use.GetTopic(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("getTopicInput", getTopicInput),
		).Error(errMesage)
		return nil, errors.New(errMesage)
	}

	if input.Attributes.RawMessageDelivery != nil {
		res, err := strconv.ParseBool(*input.Attributes.RawMessageDelivery)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Controller, "strconv.ParseBool(...)"),
				zap.String(cnt.RequestID, input.BaseInfo.RequestID),
				zap.Any("input", *input.Attributes.RawMessageDelivery),
			).Error(err.Error())
			return &SubscribeOutput{SubscriptionID: ""}, err
		}
		setVal = res
	}

	//TODO RawMessageDelivery Checker

	if err := input.vaildateFilterPolicy(); err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "input.vaildateFilterPolicy(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", input),
		).Error(err.Error())
		return &SubscribeOutput{SubscriptionID: ""}, err
	}

	checkSubscriptioninput := &common.CheckSubscriptionInput{
		TopicID:  &getTopicResp.ID,
		Protocol: &input.Protocol,
		Endpoint: &input.Endpoint,
	}

	exist, err := storage.Use().CheckSubscription(checkSubscriptioninput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().CheckSubscription(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", checkSubscriptioninput),
		).Error(err.Error())
		return &SubscribeOutput{SubscriptionID: ""}, err
	} else if exist.Exist {
		errMesage := "the subscription is exist"
		zap.L().With(
			zap.String(cnt.ModuleSNS, "input.checkSubscribeExist(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", checkSubscriptioninput),
		).Debug(errMesage)
		return &SubscribeOutput{SubscriptionID: ""}, errors.New(errMesage)
	}

	//ToDo checkQuotaLimition

	createSubscriptionInput := &common.CreateSubscriptionInput{
		TopicID:            getTopicResp.ID,
		Protocol:           input.Protocol,
		Endpoint:           input.Endpoint,
		FilterPolicy:       input.stringToMarshal(input.Attributes.FilterPolicy),
		DeliveryPolicy:     input.stringToMarshal(input.Attributes.DeliveryPolicy),
		RedrivePolicy:      input.stringToMarshal(input.Attributes.RedrivePolicy),
		RawMessageDelivery: &setVal,
		Pending:            true,
		Confirmed:          false,
		Deleted:            false,
		Creator:            input.BaseInfo.UserID,
	}

	createSubscription, err := storage.Use().CreateSubscription(createSubscriptionInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().CreateSubscription(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", createSubscriptionInput),
		).Error(err.Error())
		return &SubscribeOutput{SubscriptionID: ""}, err
	}

	sendMessageInput := msgOP.SendConfirmMessageHeader{
		RequestID:      input.BaseInfo.RequestID,
		TopicID:        getTopicResp.ID,
		SubscriptionID: createSubscription.ID,
	}

	_, err = msgOP.SendConfirmMessage(&msgOP.SendConfirmMessageInput{Header: &sendMessageInput})
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "msgOP.SendConfirmMessage(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", sendMessageInput),
		).Error(err.Error())
		return &SubscribeOutput{SubscriptionID: ""}, err
	}

	return &SubscribeOutput{SubscriptionID: createSubscription.ID}, nil
}

func (s *SubscribeInput) vaildateFilterPolicy() error {

	if s.Attributes.FilterPolicy != nil {
		//Check filter policy format
		if err := fp.CheckFormat(*s.Attributes.FilterPolicy); err != nil {
			zap.L().With(
				zap.String(cnt.ModuleSNS, "fp.CheckFormat(...)"),
				zap.String(cnt.RequestID, s.InputBase.BaseInfo.RequestID),
				zap.Any("input", *s.Attributes.FilterPolicy),
			).Error(err.Error())
			return err
		}
	}

	return nil
}

func (s *SubscribeInput) stringToMarshal(val *string) []byte {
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
