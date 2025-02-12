package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/utility"
	"errors"

	"go.uber.org/zap"
)

type (
	// ListSubscriptionsByTopicInput ...
	ListSubscriptionsByTopicInput struct {
		InputBase
		NextToken string
		TopicName string
		_         struct{}
	}
	// ListSubscriptionsByTopicOutput ...
	ListSubscriptionsByTopicOutput struct {
		Member    []Subscription
		NextToken string
		_         struct{}
	}
)

// ListSubscriptionsByTopic ...
func (s *SNS) ListSubscriptionsByTopic(input *ListSubscriptionsByTopicInput) (output *ListSubscriptionsByTopicOutput, err error) {
	zap.L().With(zap.String("module", "ListSubscriptionsByTopic"), zap.Any("ListSubscriptionsByTopicInput", input), zap.String("requestID", input.InputBase.BaseInfo.RequestID)).Debug(cnt.ModuleWork)
	// check topic exist in project with topic name
	getTopicInput := &common.GetTopicInput{
		ProjectID: &input.BaseInfo.ProjectID,
		Name:      &input.TopicName,
	}
	topicInfo, err := storage.Use().GetTopic(getTopicInput)
	if err != nil {
		zap.L().With(zap.String("ListSubscriptionsByTopic", "storage GetTopic"), zap.Any("GetTopicInput", getTopicInput), zap.String("requestID", input.InputBase.BaseInfo.RequestID)).Error(err.Error())
		return nil, err
	}
	// topic id is no data,topic not exist
	if topicInfo == nil {
		errMesage := "topic is not exist"
		zap.L().With(zap.String("ListSubscriptionsByTopic", "storage GetTopic"), zap.Any("GetTopicInput", getTopicInput), zap.String("requestID", input.InputBase.BaseInfo.RequestID)).Error(errMesage)
		return nil, errors.New(errMesage)
	}
	token := utility.NextToken{}
	// check nextToken exist
	if input.NextToken != "" {
		// Unmarshal nextToken and get the Offset
		utility.NTUnmarshal(input.NextToken, &token)
	}
	// count subScriptions by topic_id
	countSubscriptionInput := &common.CountSubscriptionInput{TopicID: &topicInfo.ID}
	count, err := storage.Use().CountSubscription(countSubscriptionInput)
	if err != nil {
		zap.L().With(zap.String("ListSubscriptionsByTopic", "storage CountSubscription"), zap.Any("countSubscriptionInput", countSubscriptionInput), zap.String("requestID", input.InputBase.BaseInfo.RequestID)).Error(err.Error())
		return nil, err
	}
	// list subScriptions by topic_id and set the default limit is 100
	listSubscriptionsInput := &common.ListSubscriptionsInput{TopicID: &topicInfo.ID, Pagination: &common.Pagination{Limit: 100, Offset: token.Offset}}
	subScriptions, err := storage.Use().ListSubscriptions(listSubscriptionsInput)
	if err != nil {
		zap.L().With(zap.String("ListSubscriptionsByTopic", "storage ListSubscriptions"), zap.Any("listSubscriptionsInput", listSubscriptionsInput), zap.String("requestID", input.InputBase.BaseInfo.RequestID)).Error(err.Error())
		return nil, err
	}
	// generate output data
	output = &ListSubscriptionsByTopicOutput{}
	for _, d := range subScriptions.Subscriptions {
		output.Member = append(output.Member, Subscription{
			TopicID:        d.TopicID,
			SubscriptionID: d.ID,
			Endpoint:       d.Endpoint,
			Protocol:       d.Protocol,
			Owner:          d.Creator,
		})
	}
	// if the offset + default (100) is smaller than count and generate the NextToken
	if int(count.Count) > (token.Offset + 100) {
		// offset add 100 and regenerate next token
		nextTokenInput := &utility.NextToken{Offset: token.Offset + 100}
		b64, err := utility.NTMarshal(nextTokenInput)
		if err != nil {
			zap.L().With(zap.String("ListSubscriptionsByTopic", "marshal nextToken"), zap.Any("NextToken Input", nextTokenInput), zap.String("requestID", input.InputBase.BaseInfo.RequestID)).Error(err.Error())
			return nil, err
		}
		// set response NextToken
		output.NextToken = b64
	}
	return output, nil
}
