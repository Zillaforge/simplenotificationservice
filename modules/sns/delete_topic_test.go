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

type mockDeleteTopic struct {
	tests.BaseSuite
}

type mockOperations struct {
	mock.Mock
	common.Operations
	mqOps.RMQFuncs
}

func (mo mockOperations) DeleteTopic(input *common.DeleteTopicInput) (output *common.DeleteTopicOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.DeleteTopicOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.DeleteTopicOutput), args.Get(1).(error)
	}
}

func TestDeleteTopicSuite(t *testing.T) {
	s := &mockDeleteTopic{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockDeleteTopic) TestSuccessDelete() {
	mockOp := mockOperations{}
	mockOp.On("DeleteTopic", mock.Anything).Return(&common.DeleteTopicOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	assert.Nil(m.T(), s.DeleteTopic(&DeleteTopicInput{}))
}

func (m *mockDeleteTopic) TestFailedDelete() {
	mockOp := mockOperations{}
	mockOp.On("DeleteTopic", mock.Anything).Return(nil, errors.New(""))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	assert.NotNil(m.T(), s.DeleteTopic(&DeleteTopicInput{}))
}
