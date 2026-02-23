package sns

import (
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockSubscribe struct {
	tests.BaseSuite
}

func TestSubscribeSuite(t *testing.T) {
	s := &mockSubscribe{}
	s.Origin = s
	suite.Run(t, s)
}

func (mo mockOperations) CheckSubscription(input *common.CheckSubscriptionInput) (output *common.CheckSubscriptionOutput, err error) {
	args := mo.Called(input)

	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.CheckSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.CheckSubscriptionOutput), args.Get(1).(error)
	}
}

func (mo mockOperations) CreateSubscription(input *common.CreateSubscriptionInput) (output *common.CreateSubscriptionOutput, err error) {
	args := mo.Called(input)

	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.CreateSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.CreateSubscriptionOutput), args.Get(1).(error)
	}
}

func (m *mockSubscribe) TestSuccessSubscribe() {
	mockOp := mockOperations{}

	mockProjectID := "MOCK_PROJECT_ID"
	mockEndPoint := "test@gmail.com"
	mockTopicName := "MOCK_NAME"
	mockProtocol := "email"
	mockTopicID := "MOCK_TOPIC_ID"
	mockRequestID := "MOCK_REQUEST_ID"
	mockSubscriptionID := "MOCK_SUBSCRIPTION_ID"
	mockRawMessageDelivery := `true`
	mockDeliveryPolicy := `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`
	mockFilterPolicy := `{"MOCK_POLICY_KEY":["MOCK_POLICY_VALUE"]}`
	mockRedrivePolicy := `{"deadLetterTargetArn":"arn:aws:sns:default:MOCK_PID:MOCK_QUEUE_NAME"}`

	sendMessageInput := msgOP.SendConfirmMessageHeader{
		RequestID:      mockRequestID,
		TopicID:        mockTopicID,
		SubscriptionID: mockSubscriptionID,
	}

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(&common.GetTopicOutput{ID: mockTopicID}, nil)

	mockOp.On("CheckSubscription", mock.Anything).Return(&common.CheckSubscriptionOutput{
		Exist: false,
	}, nil)
	mockOp.On("CreateSubscription", mock.Anything).Return(&common.CreateSubscriptionOutput{ID: mockSubscriptionID}, nil)
	mockOp.On("SendConfirmMessage", &msgOP.SendConfirmMessageInput{Header: &sendMessageInput}).Return(&msgOP.SNSResponse{}, nil)

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	msgOP.ReplaceGlobals(mockOp)

	s := SNS{}

	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID, RequestID: mockRequestID}}

	mockInput := &SubscribeInput{
		InputBase: inputbase,
		TopicName: mockTopicName,
		Protocol:  mockProtocol,
		Endpoint:  mockEndPoint,
		Attributes: struct {
			DeliveryPolicy     *string `validate:"policy"`
			FilterPolicy       *string `validate:"policy"`
			RawMessageDelivery *string
			RedrivePolicy      *string `validate:"policy"`
		}{
			&mockDeliveryPolicy,
			&mockFilterPolicy,
			&mockRawMessageDelivery,
			&mockRedrivePolicy,
		},
	}

	data, err := s.Subscribe(mockInput)
	m.NotNil(data)
	assert.Nil(m.T(), err)
}

func (m *mockSubscribe) TestCheckFilterPolicyFormatFailed() {
	mockOp := mockOperations{}

	mockProjectID := "MOCK_PROJECT_ID"
	mockEndPoint := "test@gmail.com"
	mockTopicName := "MOCK_NAME"
	mockProtocol := "email"
	mockTopicID := "MOCK_TOPIC_ID"
	mockRequestID := "MOCK_REQUEST_ID"
	mockFilterPolicy := `{"MOCK_POLICY_KEY":"MOCK_POLICY_VALUE_NO_ARRAY"}`

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(&common.GetTopicOutput{ID: mockTopicID}, nil)

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	msgOP.ReplaceGlobals(mockOp)

	s := SNS{}

	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID, RequestID: mockRequestID}}

	mockInput := &SubscribeInput{
		InputBase: inputbase,
		TopicName: mockTopicName,
		Protocol:  mockProtocol,
		Endpoint:  mockEndPoint,
		Attributes: struct {
			DeliveryPolicy     *string `validate:"policy"`
			FilterPolicy       *string `validate:"policy"`
			RawMessageDelivery *string
			RedrivePolicy      *string `validate:"policy"`
		}{
			nil,
			&mockFilterPolicy,
			nil,
			nil,
		},
	}

	_, err := s.Subscribe(mockInput)
	assert.Equal(m.T(), err, errors.New("convert error: the key:MOCK_POLICY_KEY value must be array"))
}

func (m *mockSubscribe) TestRawMessageDeliveryConvertToBoolFailed() {
	mockOp := mockOperations{}

	mockProjectID := "MOCK_PROJECT_ID"
	mockEndPoint := "test@gmail.com"
	mockTopicName := "MOCK_NAME"
	mockProtocol := "email"
	mockTopicID := "MOCK_TOPIC_ID"
	mockRequestID := "MOCK_REQUEST_ID"
	mockRawMessageDelivery := `MOCK_RAW_MESSAGE_DELIVERY`

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(&common.GetTopicOutput{ID: mockTopicID}, nil)

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	msgOP.ReplaceGlobals(mockOp)

	s := SNS{}

	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID, RequestID: mockRequestID}}

	mockInput := &SubscribeInput{
		InputBase: inputbase,
		TopicName: mockTopicName,
		Protocol:  mockProtocol,
		Endpoint:  mockEndPoint,
		Attributes: struct {
			DeliveryPolicy     *string `validate:"policy"`
			FilterPolicy       *string `validate:"policy"`
			RawMessageDelivery *string
			RedrivePolicy      *string `validate:"policy"`
		}{
			nil,
			nil,
			&mockRawMessageDelivery,
			nil,
		},
	}

	_, err := s.Subscribe(mockInput)
	assert.NotNil(m.T(), err)
	assert.EqualError(m.T(), err, "strconv.ParseBool: parsing \"MOCK_RAW_MESSAGE_DELIVERY\": invalid syntax")
}

func (m *mockSubscribe) TestCheckSubscriptionExist() {
	mockOp := mockOperations{}

	mockProjectID := "MOCK_PROJECT_ID"
	mockEndPoint := "test@gmail.com"
	mockTopicName := "MOCK_NAME"
	mockProtocol := "email"
	mockTopicID := "MOCK_TOPIC_ID"

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(&common.GetTopicOutput{ID: mockTopicID}, nil)

	mockOp.On("CheckSubscription", mock.Anything).Return(&common.CheckSubscriptionOutput{
		Exist: true,
	}, nil)

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}

	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}

	_, err := s.Subscribe(&SubscribeInput{
		InputBase: inputbase,
		TopicName: mockTopicName,
		Protocol:  mockProtocol,
		Endpoint:  mockEndPoint,
	})

	assert.Equal(m.T(), err, errors.New("the subscription is exist"))
}

func (m *mockSubscribe) TestCheckSubscriptionFailed() {
	mockOp := mockOperations{}

	mockProjectID := "MOCK_PROJECT_ID"
	mockEndPoint := "test@gmail.com"
	mockTopicName := "MOCK_NAME"
	mockProtocol := "email"
	mockTopicID := "MOCK_TOPIC_ID"
	errMessage := errors.New("check subscription occur error")

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(&common.GetTopicOutput{ID: mockTopicID}, nil)

	mockOp.On("CheckSubscription", &common.CheckSubscriptionInput{TopicID: &mockTopicID, Protocol: &mockProtocol, Endpoint: &mockEndPoint}).Return(&common.CheckSubscriptionOutput{
		Exist: false,
	}, errMessage)

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}

	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}

	_, err := s.Subscribe(&SubscribeInput{
		InputBase: inputbase,
		TopicName: mockTopicName,
		Protocol:  mockProtocol,
		Endpoint:  mockEndPoint,
	})

	assert.Equal(m.T(), err, errMessage)
}

func (m *mockSubscribe) TestGetTopicFailed() {
	mockOp := mockOperations{}

	mockProjectID := "MOCK_PROJECT_ID"
	mockEndPoint := "test@gmail.com"
	mockTopicName := "MOCK_NAME"
	mockProtocol := "email"
	mockTopicID := "MOCK_TOPIC_ID"

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(&common.GetTopicOutput{ID: mockTopicID}, errors.New("get topic occur error"))

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}

	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}

	_, err := s.Subscribe(&SubscribeInput{
		InputBase: inputbase,
		TopicName: mockTopicName,
		Protocol:  mockProtocol,
		Endpoint:  mockEndPoint,
	})

	assert.Equal(m.T(), err, errors.New("get topic occur error"))
}

func (m *mockSubscribe) TestGetTopicIsNil() {
	mockOp := mockOperations{}

	mockProjectID := "MOCK_PROJECT_ID"
	mockEndPoint := "test@gmail.com"
	mockTopicName := "MOCK_NAME"
	mockProtocol := "email"

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(nil, nil)

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}

	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}

	_, err := s.Subscribe(&SubscribeInput{
		InputBase: inputbase,
		TopicName: mockTopicName,
		Protocol:  mockProtocol,
		Endpoint:  mockEndPoint,
	})

	assert.Equal(m.T(), err, errors.New("topic is not exist"))
}

func (m *mockSubscribe) TestCreateSubscriptionFailed() {
	mockOp := mockOperations{}

	mockProjectID := "MOCK_PROJECT_ID"
	mockEndPoint := "test@gmail.com"
	mockTopicName := "MOCK_NAME"
	mockProtocol := "email"
	mockTopicID := "MOCK_TOPIC_ID"

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(&common.GetTopicOutput{ID: mockTopicID}, nil)

	mockOp.On("CheckSubscription", mock.Anything).Return(&common.CheckSubscriptionOutput{
		Exist: false,
	}, nil)
	mockOp.On("CreateSubscription", mock.Anything).Return(nil, errors.New(""))

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}

	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}}

	data, err := s.Subscribe(&SubscribeInput{
		InputBase: inputbase,
		TopicName: mockTopicName,
		Protocol:  mockProtocol,
		Endpoint:  mockEndPoint,
	})

	assert.Equal(m.T(), "", data.SubscriptionID)
	assert.NotNil(m.T(), err)
}

func (m *mockSubscribe) TestSendConfirmMessageFailed() {
	mockOp := mockOperations{}

	mockProjectID := "MOCK_PROJECT_ID"
	mockEndPoint := "test@gmail.com"
	mockTopicName := "MOCK_NAME"
	mockProtocol := "email"
	mockTopicID := "MOCK_TOPIC_ID"
	mockRequestID := "MOCK_REQUEST_ID"
	mockSubscriptionID := "MOCK_SUBSCRIPTION_ID"

	sendMessageInput := msgOP.SendConfirmMessageHeader{
		RequestID:      mockRequestID,
		TopicID:        mockTopicID,
		SubscriptionID: mockSubscriptionID,
	}

	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &mockProjectID, Name: &mockTopicName}).Return(&common.GetTopicOutput{ID: mockTopicID}, nil)

	mockOp.On("CheckSubscription", mock.Anything).Return(&common.CheckSubscriptionOutput{
		Exist: false,
	}, nil)
	mockOp.On("CreateSubscription", mock.Anything).Return(&common.CreateSubscriptionOutput{ID: mockSubscriptionID}, nil)
	mockOp.On("SendConfirmMessage", &msgOP.SendConfirmMessageInput{Header: &sendMessageInput}).Return(&msgOP.SNSResponse{}, errors.New("SendConfirmMessage occur error"))

	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	msgOP.ReplaceGlobals(mockOp)

	s := SNS{}

	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID, RequestID: mockRequestID}}

	mockInput := &SubscribeInput{
		InputBase: inputbase,
		TopicName: mockTopicName,
		Protocol:  mockProtocol,
		Endpoint:  mockEndPoint,
	}

	data, err := s.Subscribe(mockInput)
	assert.Equal(m.T(), data, &SubscribeOutput{SubscriptionID: ""})
	assert.Equal(m.T(), err, errors.New("SendConfirmMessage occur error"))
}
