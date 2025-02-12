package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/utility"

	"go.uber.org/zap"
)

type (
	// ListSubscriptionsInput ...
	ListSubscriptionsInput struct {
		InputBase
		NextToken string
		_         struct{}
	}
	// ListSubscriptionsOutput ...
	ListSubscriptionsOutput struct {
		Member    []TopicJoinSubscriptions
		NextToken string
		_         struct{}
	}
	// TopicJoinSubscriptions ...
	TopicJoinSubscriptions struct {
		ID             string
		TopicName      string
		ProjectID      string
		SubscriptionID string
		Protocol       string
		Endpoint       string
		Pending        bool
		Deleted        bool
		Confirmed      bool
		Creator        string
	}
)

// ListSubscriptions ...
func (s *SNS) ListSubscriptions(input *ListSubscriptionsInput) (output *ListSubscriptionsOutput, err error) {
	zap.L().With(zap.String(cnt.ModuleSNS, "ListSubscriptions"), zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID), zap.Any("ListSubscriptionsInput", input)).Debug(cnt.ModuleWork)
	token := utility.NextToken{}
	// check nextToken exist
	if input.NextToken != "" {
		// Unmarshal nextToken and get the Offset
		utility.NTUnmarshal(input.NextToken, &token)
	}
	// list topic join subscription by project_id
	listTopicJoinSubscriptionInput := &common.ListTopicJoinSubscriptionInput{ProjectID: &input.BaseInfo.ProjectID, Pagination: &common.Pagination{Limit: cnt.SearchLimit, Offset: token.Offset}}
	topicJoinSubscriptions, err := storage.Use().ListTopicJoinSubscription(listTopicJoinSubscriptionInput)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().ListTopicJoinSubscription(...)"), zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID), zap.Any("listTopicJoinSubscriptionInput", listTopicJoinSubscriptionInput)).Error(err.Error())
		return nil, err
	}
	// count topic join subscription by project_id
	countTopicJoinSubscriptionInput := &common.CountTopicJoinSubscriptionInput{ProjectID: &input.BaseInfo.ProjectID}
	count, err := storage.Use().CountTopicJoinSubscription(countTopicJoinSubscriptionInput)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "storage.Use().CountTopicJoinSubscription(...)"), zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID), zap.Any("countTopicJoinSubscriptionInput", countTopicJoinSubscriptionInput)).Error(err.Error())
		return nil, err
	}
	// generate output data
	output = &ListSubscriptionsOutput{}
	for _, d := range topicJoinSubscriptions.TopicJoinSubscriptionInfos {
		output.Member = append(output.Member, TopicJoinSubscriptions{
			ID:             d.ID,
			TopicName:      d.TopicName,
			ProjectID:      d.ProjectID,
			SubscriptionID: d.SubscriptionID,
			Protocol:       d.Protocol,
			Endpoint:       d.Endpoint,
			Pending:        d.Pending,
			Deleted:        d.Deleted,
			Confirmed:      d.Confirmed,
			Creator:        d.Creator,
		})
	}
	// if the offset + default (100) is smaller than count and generate the NextToken
	if int(count.Count) > (token.Offset + cnt.SearchLimit) {
		// offset add 100 and regenerate next token
		nextTokenInput := &utility.NextToken{Offset: token.Offset + cnt.SearchLimit}
		b64, err := utility.NTMarshal(nextTokenInput)
		if err != nil {
			zap.L().With(zap.String(cnt.ModuleSNS, "utility.NTMarshal"), zap.String(cnt.RequestID, input.InputBase.BaseInfo.RequestID), zap.Any("nextTokenInput", nextTokenInput)).Error(err.Error())
			return nil, err
		}
		// set response NextToken
		output.NextToken = b64
	}
	return output, nil
}
