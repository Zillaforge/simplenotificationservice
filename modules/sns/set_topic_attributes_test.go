package sns

import (
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockSetTopicAttributes struct {
	tests.BaseSuite
}

func TestSetTopicAttributes(t *testing.T) {
	s := &mockSetTopicAttributes{}
	s.Origin = s
	suite.Run(t, s)
}

func (mo mockOperations) UpdateTopic(input *common.UpdateTopicInput) (output *common.UpdateTopicOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.UpdateTopicOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.UpdateTopicOutput), args.Get(1).(error)
	}
}

func (m *mockSetTopicAttributes) TestSuccessSetTopicAttributes() {
	mockOp := mockOperations{}
	mockOp.On("UpdateTopic", mock.Anything).Return(&common.UpdateTopicOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	assert.Nil(m.T(), s.SetTopicAttributes(&SetTopicAttributesInput{}))
}

func (m *mockSetTopicAttributes) TestFailSetTopicAttributes() {
	mockOp := mockOperations{}
	mockOp.On("UpdateTopic", mock.Anything).Return(nil, errors.New(""))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	assert.NotNil(m.T(), s.SetTopicAttributes(&SetTopicAttributesInput{}))
}
