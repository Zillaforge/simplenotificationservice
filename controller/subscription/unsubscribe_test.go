package subscription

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
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockUnsubscribe struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestUnsubscribeSuite(t *testing.T) {
	s := &mockUnsubscribe{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockUnsubscribe) SetupTest() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	arn.Init("arn", "aws", "sns", "default")
}

func (m *mockUnsubscribe) TestSuccessUnSubscribe() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Unsubscribe", mock.Anything).Return(nil)

	sns.ReplaceGlobal(mockOp)

	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC:MOCK_SUBSCRIPTION")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	Unsubscribe(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <UnsubscribeResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<ResponseMetadata>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ResponseMetadata>
	</UnsubscribeResponse>`)
}

func (m *mockUnsubscribe) TestParseSubscriptionArnFailed() {
	m.WithQuery(m.c, "SubscriptionArn", "MOCK_SUBSCRIPTION_ARN")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	Unsubscribe(m.c)

	// Compare
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Arn format not match, ARN:MOCK_SUBSCRIPTION_ARN</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}
func (m *mockUnsubscribe) TestEmptySubscriptionArn() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	Unsubscribe(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
		<Type>Sender</Type>
		<Code>MalformedInput</Code>
		<Message>Key: 'UnsubscribeInput.SubscriptionArn' Error:Field validation for 'SubscriptionArn' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockUnsubscribe) TestFailedUnSubscribe() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Unsubscribe", mock.Anything).Return(errors.New("failed unsubscribe"))

	sns.ReplaceGlobal(mockOp)

	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC:MOCK_SUBSCRIPTION")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	Unsubscribe(m.c)
	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
 	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
		  <Type>Sender</Type>
		  <Code>Internal Server Error</Code>
		  <Message>failed unsubscribe</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}
