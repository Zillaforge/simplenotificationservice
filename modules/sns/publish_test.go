package sns

import (
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage"
	storComm "SimpleNotificationService/storage/common"
	"fmt"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

const (
	mockMessageID         = "MOCK_MESSAGE_ID"
	mockTime              = "MOCK_TIME"
	mockTopicID           = "MOCK_TOPIC_ID"
	mockUser              = "MOCK_USER"
	mockProject           = "MOCK_PROJECT"
	mockSubject           = "MOCK_SUBJECT"
	mockMessage           = "MOCK_MESSAGE"
	mockMessageStructure  = "MOCK_MESSAGE_STRUCTURE"
	mockRequestID         = "MOCK_REQUEST_ID"
	mockMessageAttributes = "{\"Name1\": \"String1\"}"
	mockErrorMsg          = "MOCK_ERROR_MESSAGE"
)

type mockPublish struct {
	tests.BaseSuite
}

func (mo mockOperations) SendMessage(input *mqOps.SendMessageInput) (res *mqOps.SNSResponse, err error) {
	// check input data
	if input.Header.TopicID != mockTopicID {
		return nil, fmt.Errorf("invalid TopicID")
	}
	if input.Header.EmailSubject != mockSubject {
		return nil, fmt.Errorf("invalid EmailSubject")
	}
	if input.Header.MessageStructure != mockMessageStructure {
		return nil, fmt.Errorf("invalid MessageStructure")
	}
	if input.Header.SenderID != mockUser {
		return nil, fmt.Errorf("invalid SenderID")
	}
	if input.Header.RequestID != mockRequestID {
		return nil, fmt.Errorf("invalid RequestID")
	}
	if string(input.Body) != mockMessage {
		return nil, fmt.Errorf("invalid Body")
	}

	// response
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*mqOps.SNSResponse), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*mqOps.SNSResponse), args.Get(1).(error)
	}
}

func TestPublishSuite(t *testing.T) {
	s := &mockPublish{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockPublish) TestPublishSuccessful() {
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&storComm.GetTopicOutput{
		ID:        mockTopicID,
		Name:      "MOCK_NAME",
		Creator:   "MOCK_USER",
		ProjectID: "MOCK_PROJECT",
	}, nil)
	mockOp.On("SendMessage", mock.Anything).Return(&mqOps.SNSResponse{
		MessageID: mockMessageID,
	}, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	// define megqueue provider
	mqOps.ReplaceGlobals(mockOp)

	s := SNS{}
	output, err := s.Publish(&PublishInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				UserID:    mockUser,
				RequestID: mockRequestID,
			},
		},
		TopicName:        mockTName,
		Subject:          mockSubject,
		Message:          mockMessage,
		MessageStructure: mockMessageStructure,
		MsgAttrsStr:      mockMessageAttributes,
	})
	m.Nil(err)
	m.NotNil(output)
	m.Equal(mockMessageID, output.MessageId)
}

func (m *mockPublish) TestPublishWithInvalidTopic() {
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&storComm.GetTopicOutput{}, fmt.Errorf(mockErrorMsg))

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	// define megqueue provider
	mqOps.ReplaceGlobals(mockOp)

	s := SNS{}
	output, err := s.Publish(&PublishInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				UserID:    mockUser,
				RequestID: mockRequestID,
			},
		},
		TopicName:        mockTName,
		Subject:          mockSubject,
		Message:          mockMessage,
		MessageStructure: mockMessageStructure,
		MsgAttrsStr:      mockMessageAttributes,
	})

	m.Nil(output)
	m.NotNil(err)
	m.Equal(mockErrorMsg, err.Error())
}

func (m *mockPublish) TestPublishWithTopicNotFound() {
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(nil, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	// define megqueue provider
	mqOps.ReplaceGlobals(mockOp)

	s := SNS{}
	output, err := s.Publish(&PublishInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				UserID:    mockUser,
				RequestID: mockRequestID,
			},
		},
		TopicName:        mockTName,
		Subject:          mockSubject,
		Message:          mockMessage,
		MessageStructure: mockMessageStructure,
		MsgAttrsStr:      mockMessageAttributes,
	})

	m.Nil(output)
	m.NotNil(err)
	m.Equal("topic is not exist", err.Error())
}

func (m *mockPublish) TestPublishWithSendMessageFailed() {
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&storComm.GetTopicOutput{
		ID:        mockTopicID,
		Name:      "MOCK_NAME",
		Creator:   "MOCK_USER",
		ProjectID: "MOCK_PROJECT",
	}, nil)
	mockOp.On("SendMessage", mock.Anything).Return(&mqOps.SNSResponse{}, fmt.Errorf(mockErrorMsg))

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	// define megqueue provider
	mqOps.ReplaceGlobals(mockOp)

	s := SNS{}
	output, err := s.Publish(&PublishInput{
		InputBase: InputBase{
			BaseInfo: BaseInfo{
				UserID:    mockUser,
				RequestID: mockRequestID,
			},
		},
		TopicName:        mockTName,
		Subject:          mockSubject,
		Message:          mockMessage,
		MessageStructure: mockMessageStructure,
		MsgAttrsStr:      mockMessageAttributes,
	})

	m.Nil(output)
	m.NotNil(err)
	m.Equal(mockErrorMsg, err.Error())
}
