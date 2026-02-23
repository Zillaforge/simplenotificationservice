package sns

import (
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockConfirmSubscription struct {
	tests.BaseSuite
}

func TestConfirmSubscriptionSuite(t *testing.T) {
	s := &mockConfirmSubscription{}
	s.Origin = s
	suite.Run(t, s)
}

func (mo mockOperations) UpdateSubscriptionTest(input *common.UpdateSubscriptionInput) (output *common.UpdateSubscriptionOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.UpdateSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.UpdateSubscriptionOutput), args.Get(1).(error)
	}
}

func (m *mockConfirmSubscription) TestSuccessConfirmSubscription() {
	mockOp := mockOperations{}

	topicID := "11111111-1111-1111-1111-111111111111"
	subscribeID := "11111111-1111-1111-1111-111111111111"

	mockOp.On("CheckTopic", mock.Anything).Return(&common.CheckTopicOutput{
		Exist: true,
	}, nil)
	mockOp.On("GetSubscription", mock.Anything).Return(&common.GetSubscriptionOutput{ID: subscribeID, TopicID: topicID, Confirmed: false}, nil)
	mockOp.On("UpdateSubscription", mock.Anything).Return(&common.UpdateSubscriptionOutput{}, nil)

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}

	data, err := s.ConfirmSubscription(&ConfirmSubscriptionInput{TopicID: topicID})
	assert.Nil(m.T(), err)

	assert.Equal(m.T(), subscribeID, data.SubscriptionID)
}

func (m *mockConfirmSubscription) TestCheckSubscriptionNotExist() {
	mockOp := mockOperations{}

	mockOp.On("CheckTopic", mock.Anything).Return(&common.CheckTopicOutput{
		Exist: true,
	}, nil)
	mockOp.On("GetSubscription", mock.Anything).Return(nil, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}

	_, err := s.ConfirmSubscription(&ConfirmSubscriptionInput{})
	assert.EqualError(m.T(), err, "subscription is not exist")
}

func (m *mockConfirmSubscription) TestSubscriptionAlreadyConfirmed() {
	mockOp := mockOperations{}
	topicID := "11111111-1111-1111-1111-111111111111"
	subscribeID := "11111111-1111-1111-1111-111111111111"
	mockOp.On("CheckTopic", mock.Anything).Return(&common.CheckTopicOutput{
		Exist: true,
	}, nil)
	mockOp.On("GetSubscription", mock.Anything).Return(&common.GetSubscriptionOutput{ID: subscribeID, TopicID: topicID, Confirmed: true}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}

	_, err := s.ConfirmSubscription(&ConfirmSubscriptionInput{TopicID: topicID})
	assert.EqualError(m.T(), err, "subscription is confirmed")
}

func (m *mockConfirmSubscription) TestTopicIDNotMatch() {
	mockOp := mockOperations{}
	topicID := "11111111-1111-1111-1111-111111111111"
	subscribeID := "11111111-1111-1111-1111-111111111111"
	mockOp.On("CheckTopic", mock.Anything).Return(&common.CheckTopicOutput{
		Exist: true,
	}, nil)
	mockOp.On("GetSubscription", mock.Anything).Return(&common.GetSubscriptionOutput{ID: subscribeID, TopicID: topicID, Confirmed: true}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}

	_, err := s.ConfirmSubscription(&ConfirmSubscriptionInput{TopicID: "topicID"})
	assert.EqualError(m.T(), err, "subscription topicID and input.topicID not match")
}
