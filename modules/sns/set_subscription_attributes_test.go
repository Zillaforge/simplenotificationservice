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

type mockSetSubscriptionAttributes struct {
	tests.BaseSuite
}

func TestSetSubscriptionAttributes(t *testing.T) {
	s := &mockSetSubscriptionAttributes{}
	s.Origin = s
	suite.Run(t, s)
}

func (mo mockOperations) UpdateSubscription(input *common.UpdateSubscriptionInput) (output *common.UpdateSubscriptionOutput, err error) {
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

func (m *mockSetSubscriptionAttributes) TestSuccessSetSubscriptionAttributes() {
	mockOp := mockOperations{}

	mockOp.On("CheckSubscription", mock.Anything).Return(&common.CheckSubscriptionOutput{
		Exist: true,
	}, nil)

	mockOp.On("CheckTopic", mock.Anything).Return(&common.CheckTopicOutput{
		Exist: true,
	}, nil)

	mockOp.On("UpdateSubscription", mock.Anything).Return(&common.UpdateSubscriptionOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	assert.Nil(m.T(), s.SetSubscriptionAttributes(&SetSubscriptionAttributesInput{}))
}

func (m *mockSetSubscriptionAttributes) TestFailSetSubscriptionAttributes() {
	mockOp := mockOperations{}

	mockOp.On("CheckSubscription", mock.Anything).Return(&common.CheckSubscriptionOutput{
		Exist: true,
	}, nil)

	mockOp.On("CheckTopic", mock.Anything).Return(&common.CheckTopicOutput{
		Exist: true,
	}, nil)

	mockOp.On("UpdateSubscription", mock.Anything).Return(nil, errors.New(""))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	assert.NotNil(m.T(), s.SetSubscriptionAttributes(&SetSubscriptionAttributesInput{}))
}
