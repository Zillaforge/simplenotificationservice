package subscription

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"pegasus-cloud.com/aes/toolkits/mviper"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockGetSubscriptionAttributes struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestGetSubscriptionAttributesSuite(t *testing.T) {
	s := &mockGetSubscriptionAttributes{}
	s.Origin = s
	suite.Run(t, s)
}

func (m mockModules) GetSubscriptionAttributes(input *sns.GetSubscriptionAttributesInput) (output *sns.GetSubscriptionAttributesOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.GetSubscriptionAttributesOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.GetSubscriptionAttributesOutput), args.Get(1).(error)
	}
}

func (m *mockGetSubscriptionAttributes) SetupTest() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)

	// init arn parser and generator
	mviper.Set("simple_notification_service.arn.prefix", "arn")
	mviper.Set("simple_notification_service.arn.partition", "aws")
	mviper.Set("simple_notification_service.arn.region", "default")
	arn.Init(
		mviper.GetString("simple_notification_service.arn.prefix"),
		mviper.GetString("simple_notification_service.arn.partition"),
		cnt.SNSServiceType,
		mviper.GetString("simple_notification_service.arn.region"))
}

func (m *mockGetSubscriptionAttributes) TestSuccessGetSubscription() {
	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PID:MOCK_TOPIC:MOCK_SUBSCRIPTION_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	// define module GetSubscriptionAttributesOutput
	output := &sns.GetSubscriptionAttributesOutput{}
	output.Attributes.ConfirmationWasAuthenticated = "false"
	output.Attributes.PendingConfirmation = "false"
	output.Attributes.DeliveryPolicy = `{ "policy": "MOCK_POLICY" }`
	output.Attributes.FilterPolicy = `{ "policy": "MOCK_POLICY" }`
	output.Attributes.EffectiveDeliveryPolicy = `{ "policy": "MOCK_POLICY" }`
	output.Attributes.Owner = "MOCK_OWNER"
	output.Attributes.RawMessageDelivery = "false"
	output.Attributes.RedrivePolicy = `{ "policy": "MOCK_POLICY" }`
	output.Attributes.SubscriptionID = "MOCK_SUBSCRIPTION_ID"
	output.Attributes.TopicName = "MOCK_TOPIC"
	output.Attributes.Protocol = "MOCK_PROTOCOL"
	output.Attributes.Endpoint = "MOCK_ENDPOINT"
	mockOp.On("GetSubscriptionAttributes", mock.Anything).Return(output, nil)
	sns.ReplaceGlobal(mockOp)

	// Call request function
	GetSubscriptionAttributes(m.c)

	// Compare
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <GetSubscriptionAttributesResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
      <GetSubscriptionAttributesResult>
        <Attributes>
          <entry>
            <key>ConfirmationWasAuthenticated</key>
            <value>false</value>
          </entry>
          <entry>
            <key>Owner</key>
            <value>MOCK_OWNER</value>
          </entry>
          <entry>
            <key>PendingConfirmation</key>
            <value>false</value>
          </entry>
		  <entry>
		    <key>DeliveryPolicy</key>
		    <value>{ &quot;policy&quot;: &quot;MOCK_POLICY&quot; }</value>
		  </entry>
		  <entry>
		    <key>EffectiveDeliveryPolicy</key>
		    <value>{ &quot;policy&quot;: &quot;MOCK_POLICY&quot; }</value>
		  </entry>
		  <entry>
		    <key>FilterPolicy</key>
		    <value>{ &quot;policy&quot;: &quot;MOCK_POLICY&quot; }</value>
		  </entry>
		  <entry>
		    <key>RedrivePolicy</key>
		    <value>{ &quot;policy&quot;: &quot;MOCK_POLICY&quot; }</value>
		  </entry>
          <entry>
            <key>RawMessageDelivery</key>
            <value>false</value>
          </entry>
          <entry>
            <key>SubscriptionArn</key>
            <value>arn:aws:sns:default:MOCK_PID:MOCK_TOPIC:MOCK_SUBSCRIPTION_ID</value>
          </entry>
          <entry>
            <key>TopicArn</key>
            <value>arn:aws:sns:default:MOCK_PID:MOCK_TOPIC</value>
          </entry>
		  <entry>
		    <key>Protocol</key>
		    <value>MOCK_PROTOCOL</value>
		  </entry>
		  <entry>
		    <key>Endpoint</key>
		    <value>MOCK_ENDPOINT</value>
	      </entry>
        </Attributes>
      </GetSubscriptionAttributesResult>
      <ResponseMetadata>
        <RequestId>MOCK_REQUEST_ID</RequestId>
      </ResponseMetadata>
    </GetSubscriptionAttributesResponse>`)
}

func (m *mockGetSubscriptionAttributes) TestErrorGetSubscription() {
	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PID:MOCK_TOPIC:MOCK_SUBSCRIPTION_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	// define module GetSubscriptionAttributesOutput
	mockOp.On("GetSubscriptionAttributes", mock.Anything).Return(nil, fmt.Errorf("sns module return error"))
	sns.ReplaceGlobal(mockOp)

	// Call request function
	GetSubscriptionAttributes(m.c)

	// Compare
	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
      <Error>
        <Type>Sender</Type>
        <Code>Internal Server Error</Code>
        <Message>sns module return error</Message>
      </Error>
      <RequestId>MOCK_REQUEST_ID</RequestId>
    </ErrorResponse>`)
}

func (m *mockGetSubscriptionAttributes) TestEmptySubscriptionArn() {
	// m.WithQuery(m.c, "SubscriptionArn", "MOCK_SUBSCRIPTION_ARN")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	GetSubscriptionAttributes(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
      <Error>
        <Type>Sender</Type>
        <Code>MalformedInput</Code>
        <Message>Key: 'GetSubscriptionAttributesInput.SubscriptionArn' Error:Field validation for 'SubscriptionArn' failed on the 'required' tag</Message>
      </Error>
      <RequestId>MOCK_REQUEST_ID</RequestId>
    </ErrorResponse>`)
}

func (m *mockGetSubscriptionAttributes) TestInvalidSubscriptionArn() {
	m.WithQuery(m.c, "SubscriptionArn", "InvalidArn")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	GetSubscriptionAttributes(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
      <Error>
        <Type>Sender</Type>
        <Code>Bad Request</Code>
        <Message>Arn format not match, ARN:InvalidArn</Message>
      </Error>
      <RequestId>MOCK_REQUEST_ID</RequestId>
    </ErrorResponse>`)
}

func (m *mockGetSubscriptionAttributes) TestInvalidTopicNameInArn() {
	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PID:INVALID_TOPIC:MOCK_SUBSCRIPTION_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	// define module GetSubscriptionAttributesOutput
	output := &sns.GetSubscriptionAttributesOutput{}
	output.Attributes.ConfirmationWasAuthenticated = "false"
	output.Attributes.PendingConfirmation = "false"
	output.Attributes.DeliveryPolicy = `{ "policy": "MOCK_POLICY" }`
	output.Attributes.FilterPolicy = `{ "policy": "MOCK_POLICY" }`
	output.Attributes.EffectiveDeliveryPolicy = `{ "policy": "MOCK_POLICY" }`
	output.Attributes.Owner = "MOCK_OWNER"
	output.Attributes.RawMessageDelivery = "false"
	output.Attributes.RedrivePolicy = `{ "policy": "MOCK_POLICY" }`
	output.Attributes.SubscriptionID = "MOCK_SUBSCRIPTION_ID"
	output.Attributes.TopicName = "MOCK_TOPIC"
	mockOp.On("GetSubscriptionAttributes", mock.Anything).Return(output, nil)
	sns.ReplaceGlobal(mockOp)

	// Call request function
	GetSubscriptionAttributes(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
      <Error>
        <Type>Sender</Type>
        <Code>InvalidParameter</Code>
        <Message>topicName(INVALID_TOPIC) of input SubscriptionArn is not the same as topicName(MOCK_TOPIC) of output</Message>
      </Error>
      <RequestId>MOCK_REQUEST_ID</RequestId>
    </ErrorResponse>`)
}

func (m *mockGetSubscriptionAttributes) TestSubscriptionNotExist() {
	m.WithQuery(m.c, "SubscriptionArn", "arn:aws:sns:default:MOCK_PID:MOCK_TOPIC:MOCK_SUBSCRIPTION_ID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	// define module GetSubscriptionAttributesOutput
	mockOp.On("GetSubscriptionAttributes", mock.Anything).Return(nil, fmt.Errorf("subscription does not exist"))
	sns.ReplaceGlobal(mockOp)

	// Call request function
	GetSubscriptionAttributes(m.c)

	m.Equal(http.StatusNotFound, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
      <Error>
        <Type>Sender</Type>
        <Code>Not Found</Code>
        <Message>subscription does not exist</Message>
      </Error>
      <RequestId>MOCK_REQUEST_ID</RequestId>
    </ErrorResponse>`)
}
