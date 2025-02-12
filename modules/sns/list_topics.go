package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/utility"

	"go.uber.org/zap"
)

type (
	ListTopicsInput struct {
		InputBase
		NextToken string
		_         struct{}
	}

	ListTopicsOutput struct {
		TopicName []string
		NextToken string
		_         struct{}
	}
)

func (s *SNS) ListTopics(input *ListTopicsInput) (output *ListTopicsOutput, err error) {
	requestID := input.BaseInfo.RequestID
	projectID := input.BaseInfo.ProjectID

	zap.L().With(zap.String("sns modules", "ListTopics"), zap.String("RequestID", requestID)).Debug(cnt.ModuleWork)

	// check nextToken exist
	token := utility.NextToken{}
	if input.NextToken != "" {
		// Unmarshal nextToken and get the Offset
		if err := utility.NTUnmarshal(input.NextToken, &token); err != nil {
			zap.L().With(zap.String("sns modules", "NTUnmarshal"), zap.Any("NextToken Input", input.NextToken), zap.String("RequestID", requestID)).Error(err.Error())
			return nil, err
		}
	}

	// call storage count topics
	countResult, err := storage.Use().CountTopic(&common.CountTopicInput{
		ProjectID: &projectID,
	})
	if err != nil {
		zap.L().With(zap.String("sns modules", "CountTopic"), zap.Any("ProjectID", projectID), zap.String("RequestID", requestID)).Error(err.Error())
		return nil, err
	}

	// call storage list topics
	listTopicsInput := &common.ListTopicsInput{
		ProjectID: projectID,
		Limit:     cnt.SearchLimit,
		Offset:    token.Offset,
	}
	listResults, err := storage.Use().ListTopics(listTopicsInput)
	if err != nil {
		zap.L().With(zap.String("sns modules", "ListTopics"), zap.Any("listTopicsInput", listTopicsInput), zap.String("RequestID", requestID)).Error(err.Error())
		return nil, err
	}

	// init output
	output = &ListTopicsOutput{}

	// generate output data
	for _, data := range listResults.Topics {
		output.TopicName = append(output.TopicName, data.Name)
	}

	// if the offset + default (100) is smaller than count and generate the NextToken
	if int(countResult.Count) > (token.Offset + cnt.SearchLimit) {
		// offset add 100 and regenerate next token
		nextTokenInput := &utility.NextToken{Offset: token.Offset + cnt.SearchLimit}
		b64, err := utility.NTMarshal(nextTokenInput)
		if err != nil {
			zap.L().With(zap.String("sns modules", "NTMarshal"), zap.Any("NextToken Input", nextTokenInput), zap.String("requestID", requestID)).Error(err.Error())
			return nil, err
		}

		// set response NextToken
		output.NextToken = b64
	}

	return output, nil
}
