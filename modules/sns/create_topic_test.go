package sns

import (
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"github.com/Zillaforge/toolkits/mviper"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockCreateTopic struct {
	tests.BaseSuite
}

var (
	mockPID   string = "MOCK_PID"
	mockTName string = "MOCK_TNAME"
)

func TestCreateTopicSuite(t *testing.T) {
	s := &mockCreateTopic{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockCreateTopic) SetupSuite() {
	mviper.Set("simple_notification_service.sns_certificate.common_name", "MOCK_COMMON_NAME")
	mviper.Set("simple_notification_service.sns_certificate.organization", "MOCK_ORGANIZATION")
	mviper.Set("simple_notification_service.sns_certificate.country", "MOCK_COUNTRY")
}

func (m *mockCreateTopic) TestCreateTopicSuccessful() {
	mockOp := mockOperations{}
	mockOp.On("CheckTopic", mock.Anything).Return(&common.CheckTopicOutput{
		Exist: false,
	}, nil)
	mockOp.On("CreateTopic", mock.Anything).Return(&common.CreateTopicOutput{}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	output, err := s.CreateTopic(&CreateTopicInput{
		TopicName: mockTName,
	})
	m.NotNil(output)
	m.Equal(mockTName, output.TopicName)
	m.Nil(err)
}

func (m *mockCreateTopic) TestCheckTopicFailed() {
	mockOp := mockOperations{}
	mockOp.On("CheckTopic", mock.Anything).Return(nil, errors.New(""))
	mockOp.On("CreateTopic", mock.Anything).Return(nil, errors.New(""))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	output, err := s.CreateTopic(&CreateTopicInput{})
	m.Nil(output)
	m.NotNil(err)
	m.EqualError(err, "")
}

func (m *mockCreateTopic) TestCreateTopicFailed() {
	mockOp := mockOperations{}
	mockOp.On("CheckTopic", mock.Anything).Return(&common.CheckTopicOutput{
		Exist: false,
	}, nil)
	mockOp.On("CreateTopic", mock.Anything).Return(nil, errors.New(""))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	output, err := s.CreateTopic(&CreateTopicInput{})
	m.Nil(output)
	m.NotNil(err)
	m.EqualError(err, "")
}

func (m *mockCreateTopic) TestTopicAlreadyExists() {
	mockOp := mockOperations{}
	mockOp.On("CheckTopic", &common.CheckTopicInput{
		ProjectID: &mockPID,
		Name:      &mockTName,
	}).Return(&common.CheckTopicOutput{
		Exist: true,
	}, nil)
	mockOp.On("CreateTopic", mock.Anything).Return(nil, errors.New(""))
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := SNS{}
	output, err := s.CreateTopic(&CreateTopicInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				ProjectID: mockPID,
			},
		},
		TopicName: mockTName,
	})
	m.Nil(output)
	m.NotNil(err)
	m.EqualError(err, fmt.Sprintf(_topicExistError, mockTName, mockPID))
}
