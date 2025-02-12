package sns

import (
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockListSubscriptions struct {
	tests.BaseSuite
}

func TestListSubscriptionsSuite(t *testing.T) {
	s := &mockListSubscriptions{}
	s.Origin = s
	suite.Run(t, s)
}

func (mo mockOperations) CountTopicJoinSubscription(input *common.CountTopicJoinSubscriptionInput) (output *common.CountTopicJoinSubscriptionOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.CountTopicJoinSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.CountTopicJoinSubscriptionOutput), args.Get(1).(error)
	}
}

func (mo mockOperations) ListTopicJoinSubscription(input *common.ListTopicJoinSubscriptionInput) (output *common.ListTopicJoinSubscriptionOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.ListTopicJoinSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.ListTopicJoinSubscriptionOutput), args.Get(1).(error)
	}
}
func (m *mockListSubscriptions) TestSubscriptionsCountLessThan100() {
	mockOp := mockOperations{}
	projectID := "14735dfa-5553-46cc-b4bd-405e711b223f"
	// mock storage CountTopicJoinSubscription
	mockOp.On("CountTopicJoinSubscription", &common.CountTopicJoinSubscriptionInput{ProjectID: &projectID}).Return(&common.CountTopicJoinSubscriptionOutput{Count: 50}, nil)
	// mock storage ListTopicJoinSubscription
	mockOp.On("ListTopicJoinSubscription", &common.ListTopicJoinSubscriptionInput{ProjectID: &projectID, Pagination: &common.Pagination{Limit: 100, Offset: 0}}).Return(&common.ListTopicJoinSubscriptionOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: projectID}}
	data, err := s.ListSubscriptions(&ListSubscriptionsInput{InputBase: inputbase})
	// check if the total number of subscriptions is less than 100, the nextToken is empty
	assert.Nil(m.T(), err)
	assert.Equal(m.T(), "", data.NextToken)
}

func (m *mockListSubscriptions) TestSubscriptionsCountOverOffsetPlus100() {
	mockOp := mockOperations{}
	projectID := "14735dfa-5553-46cc-b4bd-405e711b223f"
	// offset is 100
	nextToken := "NP+BAwEBCU5leHRUb2tlbgH/ggABAgEGT2Zmc2V0AQQAAQ1Vbml4VGltZXN0YW1wAQQAAAAG/4IB/8gA"
	// mock storage CountTopicJoinSubscription
	mockOp.On("CountTopicJoinSubscription", &common.CountTopicJoinSubscriptionInput{ProjectID: &projectID}).Return(&common.CountTopicJoinSubscriptionOutput{Count: 220}, nil)
	// mock storage ListTopicJoinSubscription
	mockOp.On("ListTopicJoinSubscription", &common.ListTopicJoinSubscriptionInput{ProjectID: &projectID, Pagination: &common.Pagination{Limit: 100, Offset: 0}}).Return(&common.ListTopicJoinSubscriptionOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: projectID}}
	data, err := s.ListSubscriptions(&ListSubscriptionsInput{InputBase: inputbase})
	// check if the total number of subscriptions is less than 100, the nextToken is empty
	assert.Nil(m.T(), err)
	assert.Equal(m.T(), nextToken, data.NextToken)
}

func (m *mockListSubscriptions) TestSuccess() {
	mockOp := mockOperations{}
	projectID := "14735dfa-5553-46cc-b4bd-405e711b223f"
	// offset is 100
	inputNextToken := "NP+BAwEBCU5leHRUb2tlbgH/ggABAgEGT2Zmc2V0AQQAAQ1Vbml4VGltZXN0YW1wAQQAAAAG/4IB/8gA"
	// offset is 200
	outputNextToken := "NP+BAwEBCU5leHRUb2tlbgH/ggABAgEGT2Zmc2V0AQQAAQ1Vbml4VGltZXN0YW1wAQQAAAAH/4IB/gGQAA=="
	// set topic join subscription output
	listTopicJoinSubscriptionOutput := &common.ListTopicJoinSubscriptionOutput{}
	for i := 0; i < 100; i++ {
		topicJoinSubscriptionInfo := common.TopicJoinSubscriptionInfo{
			ID:             fmt.Sprintf("MOCK_TOPIC_ID_%d", i),
			TopicName:      fmt.Sprintf("MOCK_TOPIC_NAME_%d", i),
			ProjectID:      projectID,
			SubscriptionID: fmt.Sprintf("MOCK_Subscription_%d", i),
		}
		listTopicJoinSubscriptionOutput.TopicJoinSubscriptionInfos = append(listTopicJoinSubscriptionOutput.TopicJoinSubscriptionInfos, topicJoinSubscriptionInfo)
	}
	// mock storage CountTopicJoinSubscription
	mockOp.On("CountTopicJoinSubscription", &common.CountTopicJoinSubscriptionInput{ProjectID: &projectID}).Return(&common.CountTopicJoinSubscriptionOutput{Count: 220}, nil)
	// mock storage ListTopicJoinSubscription
	mockOp.On("ListTopicJoinSubscription", &common.ListTopicJoinSubscriptionInput{ProjectID: &projectID, Pagination: &common.Pagination{Limit: 100, Offset: 100}}).Return(listTopicJoinSubscriptionOutput, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: projectID}}
	data, err := s.ListSubscriptions(&ListSubscriptionsInput{InputBase: inputbase, NextToken: inputNextToken})
	assert.Nil(m.T(), err)
	assert.Equal(m.T(), outputNextToken, data.NextToken)
	assert.Equal(m.T(), 100, len(data.Member))
}

func (m *mockListSubscriptions) TestStorageListTopicJoinSubscriptionError() {
	mockOp := mockOperations{}
	// mock storage ListTopicJoinSubscription
	mockOp.On("ListTopicJoinSubscription", mock.Anything).Return(nil, errors.New("Storage ListTopicJoinSubscription ERROR"))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	_, err := s.ListSubscriptions(&ListSubscriptionsInput{})
	// check if the total number of subscriptions is less than 100, the nextToken is empty
	assert.NotEmpty(m.T(), err)
	assert.Equal(m.T(), errors.New("Storage ListTopicJoinSubscription ERROR"), err)
}

func (m *mockListSubscriptions) TestCountTopicJoinSubscriptionError() {
	mockOp := mockOperations{}
	// mock storage ListTopicJoinSubscription
	mockOp.On("ListTopicJoinSubscription", mock.Anything).Return(&common.ListTopicJoinSubscriptionOutput{}, nil)
	mockOp.On("CountTopicJoinSubscription", mock.Anything).Return(nil, errors.New("Storage CountTopicJoinSubscription ERROR"))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	_, err := s.ListSubscriptions(&ListSubscriptionsInput{})
	// check if the total number of subscriptions is less than 100, the nextToken is empty
	assert.NotEmpty(m.T(), err)
	assert.Equal(m.T(), errors.New("Storage CountTopicJoinSubscription ERROR"), err)
}
