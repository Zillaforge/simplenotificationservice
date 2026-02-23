package sns

import (
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockUnsubscribe struct {
	tests.BaseSuite

	topicID        string
	topicName      string
	projectID      string
	subscriptionID string
}

func TestUnsubscribeSuite(t *testing.T) {
	s := &mockUnsubscribe{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockUnsubscribe) SetupTest() {
	m.topicID = "MOCK_TOPIC_ID"
	m.topicName = "MOCK_TOPIC_NAME"
	m.projectID = "MOCK_PROJECT_ID"
	m.subscriptionID = "MOCK_SUBSCRIPTION_ID"
}

func (mo mockOperations) DeleteSubscription(input *common.DeleteSubscriptionInput) (output *common.DeleteSubscriptionOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.DeleteSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.DeleteSubscriptionOutput), args.Get(1).(error)
	}
}

func (m *mockUnsubscribe) TestSuccessUnsubscribe() {
	mockOp := mockOperations{}

	// define storage GetTopic
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{
		ID:        m.topicID,
		Name:      m.topicName,
		ProjectID: m.projectID,
	}, nil)

	// define storage GetSubscription
	mockOp.On("GetSubscription", &common.GetSubscriptionInput{
		ID:      &m.subscriptionID,
		TopicID: &m.topicID,
	}).Return(&common.GetSubscriptionOutput{
		ID:      m.subscriptionID,
		TopicID: m.topicID,
	}, nil)

	// define storage DeleteSubscription
	mockOp.On("DeleteSubscription", &common.DeleteSubscriptionInput{ID: m.subscriptionID}).Return(&common.DeleteSubscriptionOutput{}, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	assert.Nil(m.T(), s.Unsubscribe(&UnsubscribeInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				ProjectID: m.projectID,
			},
		},
		SubscriptionID: m.subscriptionID,
		TopicName:      m.topicName,
	}))
}

func (m *mockUnsubscribe) TestGetTopicFail() {
	mockOp := mockOperations{}

	// define storage GetTopic
	mockOp.On("GetTopic", mock.Anything).Return(nil, fmt.Errorf("storage function return error"))

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	err := s.Unsubscribe(&UnsubscribeInput{})
	assert.Equal(m.T(), "storage function return error", err.Error())
}

func (m *mockUnsubscribe) TestGetTopicNotFound() {
	mockOp := mockOperations{}

	// define storage GetTopic
	mockOp.On("GetTopic", mock.Anything).Return(nil, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	err := s.Unsubscribe(&UnsubscribeInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				ProjectID: m.projectID,
			},
		},
		SubscriptionID: m.subscriptionID,
		TopicName:      m.topicName,
	})
	assert.Equal(m.T(), fmt.Errorf(_topicNotExistError, m.topicName, m.projectID), err)
}

func (m *mockUnsubscribe) TestGetSubscriptionFail() {
	mockOp := mockOperations{}

	// define storage GetTopic
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{
		ID:        m.topicID,
		Name:      m.topicName,
		ProjectID: m.projectID,
	}, nil)

	// define storage GetSubscription
	mockOp.On("GetSubscription", &common.GetSubscriptionInput{
		ID:      &m.subscriptionID,
		TopicID: &m.topicID,
	}).Return(nil, fmt.Errorf("storage function return error"))

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	err := s.Unsubscribe(&UnsubscribeInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				ProjectID: m.projectID,
			},
		},
		SubscriptionID: m.subscriptionID,
		TopicName:      m.topicName,
	})
	assert.Equal(m.T(), "storage function return error", err.Error())
}

func (m *mockUnsubscribe) TestGetSubscriptionNotFound() {
	mockOp := mockOperations{}

	// define storage GetTopic
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{
		ID:        m.topicID,
		Name:      m.topicName,
		ProjectID: m.projectID,
	}, nil)

	// define storage GetSubscription
	mockOp.On("GetSubscription", &common.GetSubscriptionInput{ID: &m.subscriptionID, TopicID: &m.topicID}).Return(nil, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	err := s.Unsubscribe(&UnsubscribeInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				ProjectID: m.projectID,
			},
		},
		SubscriptionID: m.subscriptionID,
		TopicName:      m.topicName,
	})
	assert.Equal(m.T(), fmt.Errorf(_subscriptionNotFoundErrMessage, m.subscriptionID, m.topicName), err)
}

func (m *mockUnsubscribe) TestDeleteSubscriptionFail() {
	mockOp := mockOperations{}

	// define storage GetTopic
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{
		ID:        m.topicID,
		Name:      m.topicName,
		ProjectID: m.projectID,
	}, nil)

	// define storage GetSubscription
	mockOp.On("GetSubscription", &common.GetSubscriptionInput{
		ID:      &m.subscriptionID,
		TopicID: &m.topicID,
	}).Return(&common.GetSubscriptionOutput{
		ID:      m.subscriptionID,
		TopicID: m.topicID,
	}, nil)

	// define storage DeleteSubscription
	mockOp.On("DeleteSubscription", &common.DeleteSubscriptionInput{ID: m.subscriptionID}).Return(nil, fmt.Errorf("storage function return error"))

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	err := s.Unsubscribe(&UnsubscribeInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				ProjectID: m.projectID,
			},
		},
		SubscriptionID: m.subscriptionID,
		TopicName:      m.topicName,
	})
	assert.Equal(m.T(), strings.ToLower("The server encountered an internal error, please contact the server administrator"), err.Error())
}
