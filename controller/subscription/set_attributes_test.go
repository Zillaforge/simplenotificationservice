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
	"github.com/Zillaforge/toolkits/mviper"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockSetSubscriptionAttributes struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func (m *mockSetSubscriptionAttributes) SetupTest() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)

	mviper.Set("simple_notification_service.arn.prefix", "arn")
	mviper.Set("simple_notification_service.arn.partition", "aws")
	mviper.Set("simple_notification_service.arn.region", "default")
	arn.Init(
		mviper.GetString("simple_notification_service.arn.prefix"),
		mviper.GetString("simple_notification_service.arn.partition"),
		cnt.SNSServiceType,
		mviper.GetString("simple_notification_service.arn.region"))
}

func TestSetSubscriptionAttributesSuite(t *testing.T) {
	s := &mockSetSubscriptionAttributes{}
	s.Origin = s
	suite.Run(t, s)
}

func (m mockModules) SetSubscriptionAttributes(input *sns.SetSubscriptionAttributesInput) (err error) {
	args := m.Called(input)

	if args.Get(0) == nil {
		return nil
	} else {
		return args.Get(0).(error)
	}
}

func (m *mockSetSubscriptionAttributes) TestSuccessSetSubscriptionAttributes() {

	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.CtxUserID, "MOCK_USER_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID")
	m.WithQuery(m.c, "AttributeName", "DeliveryPolicy")
	m.WithQuery(m.c, "AttributeValue", "{\"healthyRetryPolicy\":{\"numRetries\":5}}")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetSubscriptionAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetSubscriptionAttributes(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <SetSubscriptionAttributesResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <ResponseMetadata>
        <RequestId>MOCK_REQUEST_ID</RequestId>
    </ResponseMetadata>
</SetSubscriptionAttributesResponse>`)
}

func (m *mockSetSubscriptionAttributes) TestEmptySubscriptionArn() {

	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.CtxUserID, "MOCK_USER_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID")
	m.WithQuery(m.c, "AttributeName", "DeliveryPolicy")
	m.WithQuery(m.c, "AttributeValue", "{\"healthyRetryPolicy\":{\"numRetries\":5}}")

	SetSubscriptionAttributes(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <Error>
        <Type>Sender</Type>
        <Code>MalformedInput</Code>
        <Message>Key: 'SetSubscriptionAttributesInput.SubscriptionArn' Error:Field validation for 'SubscriptionArn' failed on the 'required' tag</Message>
    </Error>
    <RequestId>MOCK_REQUEST_ID</RequestId>
</ErrorResponse>`)
}

func (m *mockSetSubscriptionAttributes) TestEmptyAttributeName() {
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.CtxUserID, "MOCK_USER_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID")
	// m.WithQuery(m.c, "AttributeName", "DeliveryPolicy")
	m.WithQuery(m.c, "AttributeValue", "{\"healthyRetryPolicy\":{\"numRetries\":5}}")

	SetSubscriptionAttributes(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <Error>
        <Type>Sender</Type>
        <Code>MalformedInput</Code>
        <Message>Key: 'SetSubscriptionAttributesInput.AttributeName' Error:Field validation for 'AttributeName' failed on the 'required' tag</Message>
    </Error>
    <RequestId>MOCK_REQUEST_ID</RequestId>
</ErrorResponse>`)
}

func (m *mockSetSubscriptionAttributes) TestSetSubscriptionAttributeFailed() {
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.CtxUserID, "MOCK_USER_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID")
	m.WithQuery(m.c, "AttributeName", "DeliveryPolicy")
	m.WithQuery(m.c, "AttributeValue", "{\"healthyRetryPolicy\":{\"numRetries\":5}}")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetSubscriptionAttributes", mock.Anything).Return(errors.New("MOCK_ERROR"))
	sns.ReplaceGlobal(mockOp)

	SetSubscriptionAttributes(m.c)
	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)

	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <Error>
        <Type>Sender</Type>
        <Code>Internal Server Error</Code>
        <Message>MOCK_ERROR</Message>
    </Error>
    <RequestId>MOCK_REQUEST_ID</RequestId>
</ErrorResponse>`)
}

func (m *mockSetSubscriptionAttributes) TestSubscriptionArnError() {
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.CtxUserID, "MOCK_USER_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	m.WithQuery(m.c, "SubscriptionArn", "MOCK_SUBSCRIPTION_ARN")
	m.WithQuery(m.c, "AttributeName", "DeliveryPolicy")
	m.WithQuery(m.c, "AttributeValue", "{\"healthyRetryPolicy\":{\"numRetries\":5}}")

	SetSubscriptionAttributes(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)

	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <Error>
        <Type>Sender</Type>
        <Code>Bad Request</Code>
        <Message>Arn format not match, ARN:MOCK_SUBSCRIPTION_ARN</Message>
    </Error>
    <RequestId>MOCK_REQUEST_ID</RequestId>
</ErrorResponse>`)
}

func (m *mockSetSubscriptionAttributes) TestSubscriptionNotExist() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID")
	m.WithQuery(m.c, "AttributeName", "DeliveryPolicy")
	m.WithQuery(m.c, "AttributeValue", "{\"healthyRetryPolicy\":{\"numRetries\":5}}")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetSubscriptionAttributes", mock.Anything).Return(errors.New("subscription is not exist"))
	sns.ReplaceGlobal(mockOp)

	SetSubscriptionAttributes(m.c)
	m.Equal(http.StatusNotFound, m.w.Result().StatusCode)

	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <Error>
        <Type>Sender</Type>
        <Code>Not Found</Code>
        <Message>subscription is not exist</Message>
    </Error>
    <RequestId>MOCK_REQUEST_ID</RequestId>
</ErrorResponse>`)
}
