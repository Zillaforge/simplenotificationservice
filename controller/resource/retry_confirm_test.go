package resource

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"github.com/Zillaforge/toolkits/mviper"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockRetryConfirm struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestRetryConfirmSuite(t *testing.T) {
	s := &mockRetryConfirm{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockRetryConfirm) SetupTest() {
	restryConfirmInitArnInfo()
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
}

// ListSubscriptions ...
func (mo mockModules) RetryConfirm(input *sns.RetryConfirmInput) (output *sns.RetryConfirmOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.RetryConfirmOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.RetryConfirmOutput), args.Get(1).(error)
	}
}

func restryConfirmInitArnInfo() {
	mviper.Set("simple_notification_service.arn.prefix", "arn")
	mviper.Set("simple_notification_service.arn.partition", "aws")
	mviper.Set("simple_notification_service.arn.region", "default")
	arn.Init("arn", "aws", "sns", "default")
}
func (m *mockRetryConfirm) TestSuccessRetryConfirm() {
	m.WithQuery(m.c, "Endpoint", "MOCK_ENDPOINT")
	m.WithQuery(m.c, "Protocol", "MOCK_PROTOCOL")
	m.WithQuery(m.c, "ReturnSubscriptionArn", "true")
	m.WithQuery(m.c, "TopicArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME")
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.CtxUserID, "MOCK_USER_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	inputbase := sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: "MOCK_PROJECT_ID", UserID: "MOCK_USER_ID", RequestID: "MOCK_REQUEST_ID"}}
	mockMod.On("RetryConfirm", &sns.RetryConfirmInput{InputBase: inputbase, TopicName: "MOCK_TOPIC_NAME", Endpoint: "MOCK_ENDPOINT", Protocol: "MOCK_PROTOCOL"}).Return(&sns.RetryConfirmOutput{SubscriptionID: "MOCK_SUBSCRIPTION_ID"}, nil)
	sns.ReplaceGlobal(mockMod)

	// Call request function
	RetryConfirm(m.c)

	// Compare
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <SubscribeResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<SubscribeResult>
			<SubscriptionArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID</SubscriptionArn>
		</SubscribeResult>
		<ResponseMetadata>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ResponseMetadata>
	</SubscribeResponse>`)
}

func (m *mockRetryConfirm) TestEmptyTopicArn() {
	m.WithQuery(m.c, "Endpoint", "MOCK_ENDPOINT")
	m.WithQuery(m.c, "Protocol", "MOCK_PROTOCOL")
	m.WithQuery(m.c, "ReturnSubscriptionArn", "true")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	RetryConfirm(m.c)

	// Compare
	m.Equal(m.w.Result().StatusCode, http.StatusBadRequest)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'RetryConfirmInput.TopicArn' Error:Field validation for 'TopicArn' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockRetryConfirm) TestEmptyProtocol() {
	m.WithQuery(m.c, "Endpoint", "MOCK_ENDPOINT")
	m.WithQuery(m.c, "TopicArn", "MOCK_TOPIC_ARN")
	m.WithQuery(m.c, "ReturnSubscriptionArn", "true")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	RetryConfirm(m.c)

	// Compare
	m.Equal(m.w.Result().StatusCode, http.StatusBadRequest)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'RetryConfirmInput.Protocol' Error:Field validation for 'Protocol' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockRetryConfirm) TestEmptyEndpoint() {
	m.WithQuery(m.c, "Protocol", "MOCK_PROTOCOL")
	m.WithQuery(m.c, "TopicArn", "MOCK_TOPIC_ARN")
	m.WithQuery(m.c, "ReturnSubscriptionArn", "true")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	RetryConfirm(m.c)

	// Compare
	m.Equal(m.w.Result().StatusCode, http.StatusBadRequest)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'RetryConfirmInput.Endpoint' Error:Field validation for 'Endpoint' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockRetryConfirm) TestTopicArnIncorrect() {
	m.WithQuery(m.c, "Endpoint", "MOCK_ENDPOINT")
	m.WithQuery(m.c, "Protocol", "MOCK_PROTOCOL")
	m.WithQuery(m.c, "TopicArn", "MOCK_TOPIC_ARN")
	m.WithQuery(m.c, "ReturnSubscriptionArn", "true")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	RetryConfirm(m.c)

	// Compare
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Arn format not match, Arn:MOCK_TOPIC_ARN</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockRetryConfirm) TestTopicArnProjectIDIncorrect() {
	m.WithQuery(m.c, "Endpoint", "MOCK_ENDPOINT")
	m.WithQuery(m.c, "Protocol", "MOCK_PROTOCOL")
	m.WithQuery(m.c, "ReturnSubscriptionArn", "true")
	m.WithQuery(m.c, "TopicArn", "arn:aws:sns:default:test:MOCK_TOPIC_NAME")
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	RetryConfirm(m.c)

	// Compare
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>TopicArn ProjectID is incorrect</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockRetryConfirm) TestRetryConfirmModuleError() {
	m.WithQuery(m.c, "Endpoint", "MOCK_ENDPOINT")
	m.WithQuery(m.c, "Protocol", "MOCK_PROTOCOL")
	m.WithQuery(m.c, "ReturnSubscriptionArn", "true")
	m.WithQuery(m.c, "TopicArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME")
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockMod.On("RetryConfirm", mock.Anything).Return(nil, errors.New("retryConfirm module occur error"))
	sns.ReplaceGlobal(mockMod)

	// Call request function
	RetryConfirm(m.c)

	// Compare
	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>Internal Server Error</Code>
			<Message>retryConfirm module occur error</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}
