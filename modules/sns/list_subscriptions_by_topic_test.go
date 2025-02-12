package sns

import (
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockListSubscriptionsByTopic struct {
	tests.BaseSuite
}

func (mo mockOperations) CountSubscription(input *common.CountSubscriptionInput) (output *common.CountSubscriptionOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.CountSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.CountSubscriptionOutput), args.Get(1).(error)
	}
}

func (mo mockOperations) ListSubscriptions(input *common.ListSubscriptionsInput) (output *common.ListSubscriptionsOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.ListSubscriptionsOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.ListSubscriptionsOutput), args.Get(1).(error)
	}
}

func TestListSubscriptionsByTopicSuite(t *testing.T) {
	s := &mockListSubscriptionsByTopic{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockListSubscriptionsByTopic) TestTopicNotExist() {
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(nil, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	_, err := s.ListSubscriptionsByTopic(&ListSubscriptionsByTopicInput{})
	assert.EqualError(m.T(), err, "topic is not exist")
}

func (m *mockListSubscriptionsByTopic) TestSubscriptionsCountLessThan100() {
	topicID := "MOCK_TOPIC_ID"
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{ID: topicID}, nil)
	mockOp.On("CountSubscription", mock.Anything).Return(&common.CountSubscriptionOutput{Count: 50}, nil)
	mockOp.On("ListSubscriptions", &common.ListSubscriptionsInput{TopicID: &topicID, Pagination: &common.Pagination{Limit: 100, Offset: 0}}).Return(&common.ListSubscriptionsOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	data, err := s.ListSubscriptionsByTopic(&ListSubscriptionsByTopicInput{})
	assert.Nil(m.T(), err)
	// check if the total number of subscriptions is less than 100, the nextToken is empty
	assert.Equal(m.T(), "", data.NextToken)
}

func (m *mockListSubscriptionsByTopic) TestSubscriptionsCountOverOffsetPlus100() {
	mockOp := mockOperations{}
	topicID := "MOCK_TOPIC_ID"
	nextToken := "NP+BAwEBCU5leHRUb2tlbgH/ggABAgEGT2Zmc2V0AQQAAQ1Vbml4VGltZXN0YW1wAQQAAAAG/4IB/8gA"
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{ID: topicID}, nil)
	mockOp.On("CountSubscription", &common.CountSubscriptionInput{TopicID: &topicID}).Return(&common.CountSubscriptionOutput{Count: 220}, nil)
	mockOp.On("ListSubscriptions", &common.ListSubscriptionsInput{TopicID: &topicID, Pagination: &common.Pagination{Limit: 100, Offset: 100}}).Return(&common.ListSubscriptionsOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	data, err := s.ListSubscriptionsByTopic(&ListSubscriptionsByTopicInput{NextToken: nextToken})
	assert.Nil(m.T(), err)
	// check if the total number of subscriptions is grater than offset+100, the nextToken is not empty
	assert.NotEmpty(m.T(), data.NextToken)
}

func (m *mockListSubscriptionsByTopic) TestStorageGetTopicError() {
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(nil, errors.New("Storage Get Topic Error"))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	_, err := s.ListSubscriptionsByTopic(&ListSubscriptionsByTopicInput{})
	assert.EqualError(m.T(), err, "Storage Get Topic Error")
}

func (m *mockListSubscriptionsByTopic) TestStorageCountSubscriptionError() {
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{}, nil)
	mockOp.On("CountSubscription", mock.Anything).Return(nil, errors.New("Storage Count Subscription Error"))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	_, err := s.ListSubscriptionsByTopic(&ListSubscriptionsByTopicInput{})
	assert.EqualError(m.T(), err, "Storage Count Subscription Error")
}

func (m *mockListSubscriptionsByTopic) TestStorageListSubscriptionsError() {
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{}, nil)
	mockOp.On("CountSubscription", mock.Anything).Return(&common.CountSubscriptionOutput{}, nil)
	mockOp.On("ListSubscriptions", mock.Anything).Return(nil, errors.New("Storage List Subscriptions Error"))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	_, err := s.ListSubscriptionsByTopic(&ListSubscriptionsByTopicInput{})
	assert.EqualError(m.T(), err, "Storage List Subscriptions Error")
}

func (m *mockListSubscriptionsByTopic) TestStorageListSubscriptionsByTopicOutput() {
	mockOp := mockOperations{}
	projectID := "MOCK_PROJECT_ID"
	name := "testTopic"
	topicID := "MOCK_TOPIC_ID"
	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &projectID, Name: &name}).Return(&common.GetTopicOutput{ID: topicID}, nil)
	mockOp.On("CountSubscription", &common.CountSubscriptionInput{TopicID: &topicID}).Return(&common.CountSubscriptionOutput{Count: 1}, nil)
	output := &common.ListSubscriptionsOutput{}
	output.Subscriptions = append(output.Subscriptions, common.SubscriptionInfo{
		TopicID:  topicID,
		ID:       "MOCK_SUBSCRIPTION_ID",
		Endpoint: "MOCK_ENDPOINT",
		Protocol: "MOCK_PROTOCOL",
		Creator:  "MOCK_OWNER",
	})
	mockOp.On("ListSubscriptions", &common.ListSubscriptionsInput{TopicID: &topicID, Pagination: &common.Pagination{Limit: 100, Offset: 0}}).Return(output, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: projectID}}
	data, err := s.ListSubscriptionsByTopic(&ListSubscriptionsByTopicInput{InputBase: inputbase, TopicName: name})
	assert.Nil(m.T(), err)
	assert.Equal(m.T(), 1, len(data.Member))
	assert.Equal(m.T(), data.Member[0].TopicID, "MOCK_TOPIC_ID")
	assert.Equal(m.T(), data.Member[0].SubscriptionID, "MOCK_SUBSCRIPTION_ID")
	assert.Equal(m.T(), data.Member[0].Endpoint, "MOCK_ENDPOINT")
	assert.Equal(m.T(), data.Member[0].Protocol, "MOCK_PROTOCOL")
	assert.Equal(m.T(), data.Member[0].Owner, "MOCK_OWNER")
}
