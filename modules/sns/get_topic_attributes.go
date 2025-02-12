package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/deliverypolicy"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/utility/arn"
	"errors"
	"strconv"

	"go.uber.org/zap"
	"gorm.io/datatypes"
)

type (
	GetTopicAttributesInput struct {
		InputBase
		TopicName string
		_         struct{}
	}

	GetTopicAttributesOutput struct {
		TopicName  string
		Attributes AttributesInfo
		_          struct{}
	}

	AttributesInfo struct {
		DeliveryPolicy          *string // basic attributes
		DisplayName             string
		Owner                   string
		Policy                  string
		SubscriptionsConfirmed  string
		SubscriptionsDeleted    string
		SubscriptionsPending    string
		TopicArn                string
		EffectiveDeliveryPolicy string
		KmsMasterKeyId          *string // for server-side-encryption
	}
)

func (s *SNS) GetTopicAttributes(input *GetTopicAttributesInput) (output *GetTopicAttributesOutput, err error) {
	projectID := input.BaseInfo.ProjectID
	requestID := input.BaseInfo.RequestID

	zap.L().With(zap.String(cnt.ModuleSNS, "GetTopicAttributes"), zap.Any("input", input), zap.String("RequestID", requestID)).Debug(cnt.ModuleWork)

	// call storage GetTopic
	getTopicInput := &common.GetTopicInput{
		ProjectID: &projectID,
		Name:      &input.TopicName,
	}
	getTopicResult, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(zap.String("sns.GetTopicAttributes", "storage.Use.GetTopic(...)"), zap.Any("getTopicInput", getTopicInput), zap.String("RequestID", requestID)).Error(err.Error())
		return nil, err
	}
	// topic id is no data, topic not exist
	if getTopicResult == nil {
		errMesage := "topic is not exist"
		zap.L().With(zap.String("sns.GetTopicAttributes", "storage.Use.GetTopic(...)"), zap.Any("getTopicInput", getTopicInput), zap.String("requestID", requestID)).Error(errMesage)
		return nil, errors.New(errMesage)
	}

	// call storage CountSubscriptionStatus
	countSubscriptionStatusResult, err := storage.Use().CountSubscriptionStatus(&common.CountSubscriptionStatusInput{
		TopicID: &getTopicResult.ID,
	})
	if err != nil {
		zap.L().With(zap.String("sns.GetTopicAttributes", "storage.Use.CountSubscriptionStatus(...)"), zap.Any("getTopicResult", getTopicResult), zap.String("RequestID", requestID)).Error(err.Error())
		return nil, err
	}

	// generate output data
	getTopicDeliveryPolicyResult, err := getTopicDeliveryPolicy(getTopicResult.DeliveryPolicy)
	if err != nil {
		zap.L().With(zap.String("sns.GetTopicAttributes", "getTopicDeliveryPolicy"), zap.Any("getTopicResult.DeliveryPolicy", getTopicResult.DeliveryPolicy), zap.String("RequestID", requestID)).Error(err.Error())
		return nil, err
	}

	topicDP := &deliverypolicy.TopicDeliveryPolicy{}
	getTopicEffectiveDeliveryPolicyResult, err := topicDP.GetTopicEffectiveDeliveryPolicy(getTopicResult.DeliveryPolicy.String())
	if err != nil {
		zap.L().With(zap.String("sns.GetTopicAttributes", "getTopicEffectiveDeliveryPolicy"), zap.Any("getTopicResult.DeliveryPolicy", getTopicResult.DeliveryPolicy), zap.String("RequestID", requestID)).Error(err.Error())
		return nil, err
	}

	attributesInfo := AttributesInfo{
		DeliveryPolicy:          getTopicDeliveryPolicyResult, // 當 user 有自行設定時，才會出現
		DisplayName:             getTopicResult.DisplayName,
		Owner:                   getTopicResult.Creator,
		Policy:                  string(getTopicResult.Policy),
		SubscriptionsConfirmed:  strconv.Itoa(int(countSubscriptionStatusResult.CountConfirmed)),
		SubscriptionsDeleted:    strconv.Itoa(int(countSubscriptionStatusResult.CountDeleted)),
		SubscriptionsPending:    strconv.Itoa(int(countSubscriptionStatusResult.CountPending)),
		TopicArn:                arn.NewTopicArn(projectID, input.TopicName),
		EffectiveDeliveryPolicy: getTopicEffectiveDeliveryPolicyResult, // 當 user 沒有設定 DeliveryPolicy 欄位時，使用預設值 policy.topic_delivery_policy
		KmsMasterKeyId:          &getTopicResult.KmsMasterKeyID,
	}

	output = &GetTopicAttributesOutput{
		TopicName:  getTopicResult.Name,
		Attributes: attributesInfo,
	}
	return output, nil
}

/*
  getTopicDeliveryPolicy
  - 若字串為 {}，則表示 user 沒有設定 DeliveryPolicy，回傳 nil
  - 若長度小於2，表示格式不正確，回傳 err
  - 其餘則表示 user 有設定 DeliveryPolicy，回傳 DB 欄位 DeliveryPolicy
*/
func getTopicDeliveryPolicy(deliveryPolicyInfo datatypes.JSON) (result *string, err error) {
	checkData := string(deliveryPolicyInfo)
	if checkData == "{}" {
		return nil, nil
	} else if len(checkData) < 2 {
		return nil, errors.New(cnt.DeliveryPolicyErr)
	}
	return &checkData, nil
}
