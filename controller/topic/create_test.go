package topic

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockCreateTopic struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestCreateTopicSuite(t *testing.T) {
	s := &mockCreateTopic{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockCreateTopic) TestCreateTopicSuccessful() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("CreateTopic", mock.Anything).Return(&sns.CreateTopicOutput{
		TopicName: "MOCK_TOPIC_NAME",
	}, nil)
	sns.ReplaceGlobal(mockOp)
	for _, testcase := range []struct {
		params map[string]string
	}{
		{
			params: map[string]string{
				"Name": "MOCK_TOPIC_NAME",
			},
		},
		{
			params: map[string]string{
				"Name":                     "MOCK_TOPIC_NAME",
				"Attributes.entry.1.key":   "DeliveryPolicy",
				"Attributes.entry.1.value": `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
				"Attributes.entry.2.key":   "Policy",
				"Attributes.entry.2.value": `{"MOCK_POLICY_KEY":"MOCK_POLICY_VALUE"}`,
			},
		},
		{
			params: map[string]string{
				"Name":                "MOCK_TOPIC_NAME",
				"Tags.member.1.Key":   "MOCK_TAG_KEY",
				"Tags.member.1.Value": "MOCK_TAG_VALUE",
			},
		},
	} {
		m.w = httptest.NewRecorder()
		m.c, _ = gin.CreateTestContext(m.w)
		m.c.Set(cnt.CtxProjectID, "MOCK_PID")
		m.c.Set(cnt.CtxUserID, "MOCK_UID")
		m.NewRequest(m.c)
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
		for _, item := range []map[string]string{testcase.params} {
			for key, value := range item {
				m.WithQuery(m.c, key, value)
			}
		}

		CreateTopic(m.c)
		m.Equal(http.StatusOK, m.w.Result().StatusCode)
		m.XMLAssertf(m.w.Body.String(), `
		<CreateTopicResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		    <CreateTopicResult>
		        <TopicArn>[[PRESENCE]]</TopicArn>
		    </CreateTopicResult>
		    <ResponseMetadata>
		        <RequestId>MOCK_REQUEST_ID</RequestId>
		    </ResponseMetadata>
		</CreateTopicResponse>`)
	}
}

func (m *mockCreateTopic) TestTopicNameIsEmpty() {
	mockOp := mockModules{}
	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.NewRequest(m.c)
	CreateTopic(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
	    <Error>
	        <Type>Sender</Type>
	        <Code>MalformedInput</Code>
	        <Message>Key: 'CreateTopicInput.TopicName' Error:Field validation for 'TopicName' failed on the 'required' tag</Message>
	    </Error>
	    <RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockCreateTopic) TestAttributesAreInvalid() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("CreateTopic", mock.Anything).Return(&sns.CreateTopicOutput{
		TopicName: "MOCK_TOPIC_NAME",
	}, nil)
	for _, testcase := range []struct {
		params     map[string]string
		statusCode int
		code       string
		message    string
	}{
		{
			params: map[string]string{
				"Name":                     "MOCK_TOPIC_NAME",
				"Attributes.entry.1.key":   "DeliveryPolicy",
				"Attributes.entry.1.value": `MOCK_DELIVERY_POLICY`,
			},
			statusCode: http.StatusBadRequest,
			code:       "InvalidParameter",
			message:    "Key: 'CreateTopicInput.Attributes.DeliveryPolicy' Error:Field validation for 'DeliveryPolicy' failed on the 'topic_delivery_policy' tag",
		},
		{
			params: map[string]string{
				"Name":                     "MOCK_TOPIC_NAME",
				"Attributes.entry.1.key":   "DeliveryPolicy",
				"Attributes.entry.1.value": `{"MOCK_DELIVERY_POLICY_KEY":"MOCK_DELIVERY_POLICY_VALUE"}`,
			},
			statusCode: http.StatusBadRequest,
			code:       "InvalidParameter",
			message:    "Key: 'CreateTopicInput.Attributes.DeliveryPolicy' Error:Field validation for 'DeliveryPolicy' failed on the 'topic_delivery_policy' tag",
		},
		{
			params: map[string]string{
				"Name":                     "MOCK_TOPIC_NAME",
				"Attributes.entry.1.key":   "Policy",
				"Attributes.entry.1.value": `MOCK_POLICY`,
			},
			statusCode: http.StatusBadRequest,
			code:       "InvalidParameter",
			message:    "Key: 'CreateTopicInput.Attributes.Policy' Error:Field validation for 'Policy' failed on the 'policy' tag",
		},
		{
			params: map[string]string{
				"Name":                     "MOCK_TOPIC_NAME",
				"Attributes.entry.1.key":   "DeliveryPolicy",
				"Attributes.entry.1.value": `{"MOCK_DELIVERY_POLICY_KEY":"MOCK_DELIVERY_POLICY_VALUE"}`,
				"Attributes.entry.2.key":   "Policy",
				"Attributes.entry.2.value": `MOCK_POLICY`,
			},
			statusCode: http.StatusBadRequest,
			code:       "InvalidParameter",
			message:    "Key: 'CreateTopicInput.Attributes.DeliveryPolicy' Error:Field validation for 'DeliveryPolicy' failed on the 'topic_delivery_policy' tag&#xA;Key: 'CreateTopicInput.Attributes.Policy' Error:Field validation for 'Policy' failed on the 'policy' tag",
		},
	} {
		sns.ReplaceGlobal(mockOp)
		m.w = httptest.NewRecorder()
		m.c, _ = gin.CreateTestContext(m.w)
		m.c.Set(cnt.CtxProjectID, "MOCK_PID")
		m.c.Set(cnt.CtxUserID, "MOCK_UID")
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
		m.NewRequest(m.c)
		for key, value := range testcase.params {
			m.WithQuery(m.c, key, value)
		}
		CreateTopic(m.c)
		m.Equal(testcase.statusCode, m.w.Result().StatusCode)
		m.XMLAssertf(m.w.Body.String(), fmt.Sprintf(`
		<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
			<Error>
				<Type>Sender</Type>
				<Code>%s</Code>
				<Message>%s</Message>
			</Error>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ErrorResponse>`, testcase.code, testcase.message))
	}
}

func (m *mockCreateTopic) TestCreateTopicFailed() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("CreateTopic", mock.Anything).Return(nil, errors.New("MOCK_ERROR"))
	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.NewRequest(m.c)
	for key, value := range map[string]string{
		"Name":                     "MOCK_TOPIC_NAME",
		"Attributes.entry.1.key":   "DeliveryPolicy",
		"Attributes.entry.1.value": `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
		"Attributes.entry.2.key":   "Policy",
		"Attributes.entry.2.value": `{"MOCK_POLICY_KEY":"MOCK_POLICY_VALUE"}`,
	} {
		m.WithQuery(m.c, key, value)
	}
	CreateTopic(m.c)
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
