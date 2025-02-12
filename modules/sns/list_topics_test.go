package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/utility"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockListTopics struct {
	tests.BaseSuite
}

func (mo mockOperations) ListTopics(input *common.ListTopicsInput) (output *common.ListTopicsOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.ListTopicsOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.ListTopicsOutput), args.Get(1).(error)
	}
}

func (mo mockOperations) CountTopic(input *common.CountTopicInput) (output *common.CountTopicOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.CountTopicOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.CountTopicOutput), args.Get(1).(error)
	}
}

func TestListTopicsSuite(t *testing.T) {
	s := &mockListTopics{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockListTopics) TestSuccess() {
	mockOp := mockOperations{}
	projectID := "MOCK_PROJECTID"

	// define ListTopics
	dbListTopicsOutput := &common.ListTopicsOutput{
		Topics: []common.TopicInfo{
			{
				ID:   "MOCK_TOPIC_ID_1",
				Name: "MOCK_TOPIC_1",
			},
			{
				ID:   "MOCK_TOPIC_ID_2",
				Name: "MOCK_TOPIC_2",
			},
		},
	}
	mockOp.On("ListTopics", &common.ListTopicsInput{ProjectID: projectID, Limit: cnt.SearchLimit}).Return(dbListTopicsOutput, nil)

	// define CountTopic
	mockOp.On("CountTopic", &common.CountTopicInput{ProjectID: &projectID}).Return(&common.CountTopicOutput{Count: 2}, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	results, err := s.ListTopics(&ListTopicsInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				ProjectID: projectID,
			},
		},
	})
	exptListTopics := &ListTopicsOutput{
		TopicName: []string{
			"MOCK_TOPIC_1", "MOCK_TOPIC_2",
		},
		NextToken: "",
	}
	assert.Equal(m.T(), exptListTopics, results)
	assert.Nil(m.T(), err)
}

func (m *mockListTopics) TestSuccessWithNextToken() {
	mockOp := mockOperations{}

	// define ListTopics, 假設有 110 筆資料, storage ListTopics 只會輸出前 100 筆
	topicInfoData := []common.TopicInfo{}
	for i := 1; i <= 100; i++ {
		topicInfoData = append(topicInfoData, common.TopicInfo{
			ID:   fmt.Sprintf("MOCK_TOPIC_ID_%d", i),
			Name: fmt.Sprintf("MOCK_TOPIC_NAME_%d", i),
		})
	}
	dbListTopicsOutput := &common.ListTopicsOutput{Topics: topicInfoData}
	mockOp.On("ListTopics", &common.ListTopicsInput{Limit: 100}).Return(dbListTopicsOutput, nil)

	// define CountTopic, 假設有 110 筆資料
	mockOp.On("CountTopic", mock.Anything).Return(&common.CountTopicOutput{Count: 110}, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	results, err := s.ListTopics(&ListTopicsInput{})
	topicNameData := []string{}
	for i := 1; i <= 100; i++ {
		topicNameData = append(topicNameData, fmt.Sprintf("MOCK_TOPIC_NAME_%d", i))
	}

	// generate the NextTokens
	nextTokenInput := &utility.NextToken{Offset: 100}
	b64, err := utility.NTMarshal(nextTokenInput)

	exptListTopics := &ListTopicsOutput{
		TopicName: topicNameData,
		NextToken: b64,
	}
	assert.Equal(m.T(), exptListTopics, results)
	assert.Nil(m.T(), err)
}

func (m *mockListTopics) TestErrorNextToken() {
	mockOp := mockOperations{}

	// define ListTopics, 假設有 110 筆資料, storage ListTopics 只會輸出前 100 筆
	topicInfoData := []common.TopicInfo{}
	for i := 1; i <= 100; i++ {
		topicInfoData = append(topicInfoData, common.TopicInfo{
			ID:   fmt.Sprintf("MOCK_TOPIC_ID_%d", i),
			Name: fmt.Sprintf("MOCK_TOPIC_NAME_%d", i),
		})
	}
	dbListTopicsOutput := &common.ListTopicsOutput{Topics: topicInfoData}
	mockOp.On("ListTopics", &common.ListTopicsInput{Limit: 100}).Return(dbListTopicsOutput, nil)

	// define CountTopic, 假設有 110 筆資料
	mockOp.On("CountTopic", &common.CountTopicInput{}).Return(&common.CountTopicOutput{Count: 110}, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	results, err := s.ListTopics(&ListTopicsInput{NextToken: "MOCK_ERROR_NEXT_TOKEN"})
	assert.Nil(m.T(), results)
	assert.Equal(m.T(), "illegal base64 data at input byte 4", err.Error())
}
