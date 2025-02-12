package topic

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"pegasus-cloud.com/aes/toolkits/mviper"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockGetAttributesTopic struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestGetAttributesSuite(t *testing.T) {
	s := &mockGetAttributesTopic{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockGetAttributesTopic) SetupTest() {
	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
	mviper.Set("policy.topic_delivery_policy", "MOCK_EFFECTIVE_DELIVERY_POLICY")
}

func (m *mockGetAttributesTopic) TestSuccessGetAttributesTopic() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	// define module GetTopicAttributes
	deliveryPolicyData := "MOCK_DELIVERY_POLICY"
	getTopicAttributesOutput := &sns.GetTopicAttributesOutput{
		TopicName: "MOCK_TOPIC_NAME",
		Attributes: sns.AttributesInfo{
			DeliveryPolicy:          &deliveryPolicyData,
			DisplayName:             "",
			Owner:                   "",
			Policy:                  "",
			SubscriptionsConfirmed:  "1",
			SubscriptionsDeleted:    "2",
			SubscriptionsPending:    "3",
			TopicArn:                "MOCK_TOPIC_ARN",
			EffectiveDeliveryPolicy: "MOCK_EFFECTIVE_DELIVERY_POLICY",
			KmsMasterKeyId:          nil,
		},
	}
	mockOp.On("GetTopicAttributes", mock.Anything).Return(getTopicAttributesOutput, nil)

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// call controller GetTopicAttributes
	GetTopicAttributes(m.c)

	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<GetTopicAttributesResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<GetTopicAttributesResult>
			<Attributes>
				<entry>
					<key>DeliveryPolicy</key>
					<value>MOCK_DELIVERY_POLICY</value>
				</entry>
				<entry>
					<key>DisplayName</key>
					<value></value>
				</entry>
				<entry>
					<key>Owner</key>
					<value></value>
				</entry>
				<entry>
					<key>Policy</key>
					<value></value>
				</entry>
				<entry>
					<key>SubscriptionsConfirmed</key>
					<value>1</value>
				</entry>
				<entry>
					<key>SubscriptionsDeleted</key>
					<value>2</value>
				</entry>
				<entry>
					<key>SubscriptionsPending</key>
					<value>3</value>
				</entry>
				<entry>
					<key>TopicArn</key>
					<value>MOCK_TOPIC_ARN</value>
				</entry>
				<entry>
					<key>EffectiveDeliveryPolicy</key>
					<value>MOCK_EFFECTIVE_DELIVERY_POLICY</value>
				</entry>
			</Attributes>
		</GetTopicAttributesResult>
		<ResponseMetadata>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ResponseMetadata>
	</GetTopicAttributesResponse>`)
}

func (m *mockGetAttributesTopic) TestEmptyTopicArn() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// call controller GetTopicAttributes
	GetTopicAttributes(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>InvalidParameter</Code>
			<Message>Key: 'GetTopicAttributesInput.TopicArn' Error:Field validation for 'TopicArn' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockGetAttributesTopic) TestInvalidTopicArn() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX_ERROR", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// call controller GetTopicAttributes
	GetTopicAttributes(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>Bad Request</Code>
			<Message>Arn format not match, Arn:MOCK_PREFIX_ERROR:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPIC_NAME</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockGetAttributesTopic) TestErrorModuleGetTopicAttributes() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	// define module GetTopicAttributes
	mockOp.On("GetTopicAttributes", mock.Anything).Return(nil, fmt.Errorf("sns module return error"))

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// call controller GetTopicAttributes
	GetTopicAttributes(m.c)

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
