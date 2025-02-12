package sns

import (
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockRetryConfirm struct {
	tests.BaseSuite
}

func TestRetryConfirmSuite(t *testing.T) {
	s := &mockRetryConfirm{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockRetryConfirm) TestTopicNotExist() {
	mockProjectID := "MOCK_PROJECT_ID"
	mockTopicName := "MOCK_TOPIC_NAME"
	mockEndpoint := "MOCK_ENDPOINT"
	mockProtocol := "MOCK_PROTOCOL"
	errMessage := errors.New("topic name 'MOCK_TOPIC_NAME' does not exist in projectID 'MOCK_PROJECT_ID'")

	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(nil, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}
	data, err := s.RetryConfirm(&RetryConfirmInput{InputBase: inputbase, TopicName: mockTopicName, Endpoint: mockEndpoint, Protocol: mockProtocol})
	assert.Nil(m.T(), data)
	assert.Equal(m.T(), err, errMessage)
}
func (m *mockRetryConfirm) TestGetTopicError() {
	mockProjectID := "MOCK_PROJECT_ID"
	mockTopicName := "MOCK_TOPIC_NAME"
	mockEndpoint := "MOCK_ENDPOINT"
	mockProtocol := "MOCK_PROTOCOL"
	errMessage := errors.New("get topic occur error")

	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(nil, errMessage)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}
	data, err := s.RetryConfirm(&RetryConfirmInput{InputBase: inputbase, TopicName: mockTopicName, Endpoint: mockEndpoint, Protocol: mockProtocol})
	assert.Nil(m.T(), data)
	assert.Equal(m.T(), err, errMessage)
}

func (m *mockRetryConfirm) TestSubscriptionNotExist() {
	mockProjectID := "MOCK_PROJECT_ID"
	mockTopicName := "MOCK_TOPIC_NAME"
	mockEndpoint := "MOCK_ENDPOINT"
	mockProtocol := "MOCK_PROTOCOL"
	errMessage := errors.New("subscription is not exist")

	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	mockOp.On("GetSubscription", mock.Anything).Return(nil, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}
	data, err := s.RetryConfirm(&RetryConfirmInput{InputBase: inputbase, TopicName: mockTopicName, Endpoint: mockEndpoint, Protocol: mockProtocol})
	assert.Nil(m.T(), data)
	assert.Equal(m.T(), err, errMessage)
}

func (m *mockRetryConfirm) TestGetSubscriptionError() {
	mockProjectID := "MOCK_PROJECT_ID"
	mockTopicName := "MOCK_TOPIC_NAME"
	mockEndpoint := "MOCK_ENDPOINT"
	mockProtocol := "MOCK_PROTOCOL"
	errMessage := errors.New("get subscription occur error")

	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	mockOp.On("GetSubscription", mock.Anything).Return(nil, errMessage)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}
	data, err := s.RetryConfirm(&RetryConfirmInput{InputBase: inputbase, TopicName: mockTopicName, Endpoint: mockEndpoint, Protocol: mockProtocol})
	assert.Nil(m.T(), data)
	assert.Equal(m.T(), err, errMessage)
}

func (m *mockRetryConfirm) TestSubscriptionStatusNotConfirmed() {
	mockProjectID := "MOCK_PROJECT_ID"
	mockTopicName := "MOCK_TOPIC_NAME"
	mockEndpoint := "MOCK_ENDPOINT"
	mockProtocol := "MOCK_PROTOCOL"

	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	mockOp.On("GetSubscription", mock.Anything).Return(&common.GetSubscriptionOutput{Confirmed: true}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}
	data, err := s.RetryConfirm(&RetryConfirmInput{InputBase: inputbase, TopicName: mockTopicName, Endpoint: mockEndpoint, Protocol: mockProtocol})
	assert.Nil(m.T(), data)
	assert.Equal(m.T(), err, errors.New("subscription is already confirm"))
}

func (m *mockRetryConfirm) TestSuccess() {
	mockProjectID := "MOCK_PROJECT_ID"
	mockTopicName := "MOCK_TOPIC_NAME"
	mockEndpoint := "MOCK_ENDPOINT"
	mockProtocol := "MOCK_PROTOCOL"
	mockSubscriptionID := "MOCK_SUBSCRIPTION_ID"
	mockTopicID := "MOCK_TOPIC_ID"
	mockRequestID := "MOCK_REQUEST_ID"
	mockOp := mockOperations{}

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(&common.GetTopicOutput{ID: mockTopicID}, nil)
	mockOp.On("GetSubscription", &common.GetSubscriptionInput{TopicID: &mockTopicID, Protocol: &mockProtocol, Endpoint: &mockEndpoint}).Return(&common.GetSubscriptionOutput{Confirmed: false, ID: mockSubscriptionID, TopicID: mockTopicID}, nil)
	mockOp.On("SendConfirmMessage", &mqOps.SendConfirmMessageInput{Header: &mqOps.SendConfirmMessageHeader{TopicID: mockTopicID, SubscriptionID: mockSubscriptionID, RequestID: mockRequestID}}).Return(&mqOps.SNSResponse{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	mqOps.ReplaceGlobals(mockOp)

	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID, RequestID: mockRequestID}}
	data, err := s.RetryConfirm(&RetryConfirmInput{InputBase: inputbase, TopicName: mockTopicName, Endpoint: mockEndpoint, Protocol: mockProtocol})
	assert.Nil(m.T(), err)
	assert.Equal(m.T(), data.SubscriptionID, mockSubscriptionID)
}

func (m *mockRetryConfirm) TestSendConfirmMessageError() {
	mockProjectID := "MOCK_PROJECT_ID"
	mockTopicName := "MOCK_TOPIC_NAME"
	mockEndpoint := "MOCK_ENDPOINT"
	mockProtocol := "MOCK_PROTOCOL"
	errMessage := errors.New("SendConfirmMessage occur error")

	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{}, nil)
	mockOp.On("GetSubscription", mock.Anything).Return(&common.GetSubscriptionOutput{Confirmed: false}, nil)
	mockOp.On("SendConfirmMessage", mock.Anything).Return(nil, errMessage)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	mqOps.ReplaceGlobals(mockOp)

	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID, RequestID: mockRequestID}}
	data, err := s.RetryConfirm(&RetryConfirmInput{InputBase: inputbase, TopicName: mockTopicName, Endpoint: mockEndpoint, Protocol: mockProtocol})
	assert.Nil(m.T(), data)
	assert.Equal(m.T(), err, errMessage)
}
