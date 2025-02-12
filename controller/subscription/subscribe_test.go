package subscription

import (
	cnt "SimpleNotificationService/constants"
	emailCtl "SimpleNotificationService/controller/consumer/email"
	emailjCtl "SimpleNotificationService/controller/consumer/emailjson"
	httpsCtl "SimpleNotificationService/controller/consumer/https"
	"SimpleNotificationService/modules/sns"
	modSub "SimpleNotificationService/modules/subscription"
	"SimpleNotificationService/utility/arn"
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

type mockSubscribe struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestSubscribeSuite(t *testing.T) {
	s := &mockSubscribe{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockSubscribe) SetupTest() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)

	support := []string{"http", "https", "email", "email-json"}
	// init arn parser and generator
	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
	modSub.SetDefaultSub(&emailjCtl.EmailJSON{}, &emailCtl.Email{}, &httpsCtl.HTTPS{})
	modSub.InitSubscribeChecker(support)
}

func (m *mockSubscribe) TestSuccessSubscribe() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Subscribe", mock.Anything).Return(&sns.SubscribeOutput{
		SubscriptionID: "MOCK_SUBSCRIPTION_ID",
	}, nil)

	sns.ReplaceGlobal(mockOp)

	for _, testcase := range []struct {
		params map[string]string
	}{
		{
			params: map[string]string{
				"Attributes.entry.1.key":   "DeliveryPolicy",
				"Attributes.entry.1.value": `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
				"Attributes.entry.2.key":   "FilterPolicy",
				"Attributes.entry.2.value": `{"MOCK_POLICY_KEY":"MOCK_POLICY_VALUE"}`,
				"Attributes.entry.3.key":   "RawMessageDelivery",
				"Attributes.entry.3.value": `true`,
				"Attributes.entry.4.key":   "RedrivePolicy",
				"Attributes.entry.4.value": `{"deadLetterTargetArn":"arn:aws:sns:default:MOCK_PID:MOCK_QUEUE_NAME"}`,
				"Protocol":                 "https",
				"Endpoint":                 "https://mockhttps.asus.com",
				"TopicArn":                 "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
			},
		},
		{
			params: map[string]string{
				"Attributes.entry.1.key":   "DeliveryPolicy",
				"Attributes.entry.1.value": `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
				"Attributes.entry.2.key":   "FilterPolicy",
				"Attributes.entry.2.value": `{"MOCK_POLICY_KEY":"MOCK_POLICY_VALUE"}`,
				"Attributes.entry.3.key":   "RawMessageDelivery",
				"Attributes.entry.3.value": `false`,
				"Attributes.entry.4.key":   "RedrivePolicy",
				"Attributes.entry.4.value": `{"deadLetterTargetArn":"arn:aws:sns:default:MOCK_PID:MOCK_QUEUE_NAME"}`,
				"Endpoint":                 "MockEmail@gmail.com",
				"Protocol":                 "email",
				"TopicArn":                 "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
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

		Subscribe(m.c)
		m.Equal(http.StatusOK, m.w.Result().StatusCode)
		m.XMLAssertf(m.w.Body.String(), `
		<SubscribeResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
			<SubscribeResult>
		   		<SubscriptionArn>[[PRESENCE]]</SubscriptionArn>
		  	</SubscribeResult>
		  	<ResponseMetadata>
				<RequestId>MOCK_REQUEST_ID</RequestId>
		  	</ResponseMetadata>
   		</SubscribeResponse>`)
	}
}

func (m *mockSubscribe) TestEmptyTopicArn() {
	m.WithQuery(m.c, "Endpoint", "MOCK_ENDPOINT")
	m.WithQuery(m.c, "Protocol", "MOCK_PROTOCOL")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	Subscribe(m.c)

	// Compare
	m.Equal(m.w.Result().StatusCode, http.StatusBadRequest)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'SubscribeInput.TopicArn' Error:Field validation for 'TopicArn' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockSubscribe) TestEmptyProtocol() {
	m.WithQuery(m.c, "Endpoint", "MOCK_ENDPOINT")
	m.WithQuery(m.c, "TopicArn", "MOCK_TOPIC_ARN")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	Subscribe(m.c)

	// Compare
	m.Equal(m.w.Result().StatusCode, http.StatusBadRequest)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'SubscribeInput.Protocol' Error:Field validation for 'Protocol' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockSubscribe) TestParseTopicArnFailed() {
	m.WithQuery(m.c, "Endpoint", "MOCK_ENDPOINT")
	m.WithQuery(m.c, "Protocol", "MOCK_PROTOCOL")
	m.WithQuery(m.c, "TopicArn", "MOCK_TOPIC_ARN")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	Subscribe(m.c)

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

func (m *mockSubscribe) TestEndpointCheckFailed() {
	for _, testcase := range []struct {
		params     map[string]string
		statusCode int
		code       string
		message    string
	}{
		{
			params: map[string]string{
				"Endpoint": "MOCK_ENDPOINT",
				"Protocol": "https",
				"TopicArn": "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
			},
			statusCode: http.StatusBadRequest,
			code:       "Bad Request",
			message:    "invalid parameter: Endpoint must match the specified protocol",
		},
		{
			params: map[string]string{
				"Endpoint": "MOCK_EMAIL",
				"Protocol": "email",
				"TopicArn": "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
			},
			statusCode: http.StatusBadRequest,
			code:       "Bad Request",
			message:    "invalid parameter: Endpoint must match the specified protocol",
		},
		{
			params: map[string]string{
				"Endpoint": "MOCK_EMAILJSON",
				"Protocol": "email-json",
				"TopicArn": "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
			},
			statusCode: http.StatusBadRequest,
			code:       "Bad Request",
			message:    "invalid parameter: Endpoint must match the specified protocol",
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

		Subscribe(m.c)
		m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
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

func (m *mockSubscribe) TestRawMessageDeliveryFailed() {

	for _, testcase := range []struct {
		params     map[string]string
		statusCode int
		code       string
		message    string
	}{
		{
			params: map[string]string{
				"Attributes.entry.1.key":   "RawMessageDelivery",
				"Attributes.entry.1.value": `true`,
				"Endpoint":                 "MockEmail@gmail.com",
				"Protocol":                 "email",
				"TopicArn":                 "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
			},
			statusCode: http.StatusBadRequest,
			code:       "Bad Request",
			message:    "email protocol not support raw message delivery",
		},
	} {
		m.c.Set(cnt.CtxProjectID, "MOCK_PID")
		m.c.Set(cnt.CtxUserID, "MOCK_UID")
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
		for _, item := range []map[string]string{testcase.params} {
			for key, value := range item {
				m.WithQuery(m.c, key, value)
			}
		}

		Subscribe(m.c)
		m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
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

func (m *mockSubscribe) TestRawMessageDeliveryValueFailed() {

	for _, testcase := range []struct {
		params     map[string]string
		statusCode int
		code       string
		message    string
	}{
		{
			params: map[string]string{
				"Attributes.entry.1.key":   "RawMessageDelivery",
				"Attributes.entry.1.value": `MOCK_RAW_MESSAGE_DELIVERY`,
				"Endpoint":                 "MockEmail@gmail.com",
				"Protocol":                 "email",
				"TopicArn":                 "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
			},
			statusCode: http.StatusBadRequest,
			code:       "Bad Request",
			message:    "MOCK_RAW_MESSAGE_DELIVERY syntax Error",
		},
	} {
		m.c.Set(cnt.CtxProjectID, "MOCK_PID")
		m.c.Set(cnt.CtxUserID, "MOCK_UID")
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
		for _, item := range []map[string]string{testcase.params} {
			for key, value := range item {
				m.WithQuery(m.c, key, value)
			}
		}

		Subscribe(m.c)
		m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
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
func (m *mockSubscribe) TestAttributesAreInvalid() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Subscribe", mock.Anything).Return(&sns.SubscribeOutput{
		SubscriptionID: "MOCK_SUBSCRIPTION_ID",
	}, nil)

	sns.ReplaceGlobal(mockOp)
	for _, testcase := range []struct {
		params     map[string]string
		statusCode int
		code       string
		message    string
	}{
		{
			params: map[string]string{
				"Attributes.entry.1.key":   "DeliveryPolicy",
				"Attributes.entry.1.value": `MOCK_DELIVERY_POLICY`,
				"Protocol":                 "https",
				"Endpoint":                 "https://mockhttps.asus.com",
				"TopicArn":                 "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
			},
			statusCode: http.StatusBadRequest,
			code:       "InvalidParameter",
			message:    "Key: 'SubscribeInput.Attributes.DeliveryPolicy' Error:Field validation for 'DeliveryPolicy' failed on the 'policy' tag",
		},
		{
			params: map[string]string{
				"Attributes.entry.1.key":   "FilterPolicy",
				"Attributes.entry.1.value": `MOCK_FILTER_POLICY_KEY`,
				"Endpoint":                 "MockEmail@gmail.com",
				"Protocol":                 "email",
				"TopicArn":                 "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
			},
			statusCode: http.StatusBadRequest,
			code:       "InvalidParameter",
			message:    "Key: 'SubscribeInput.Attributes.FilterPolicy' Error:Field validation for 'FilterPolicy' failed on the 'policy' tag",
		},
		{
			params: map[string]string{
				"Attributes.entry.1.key":   "RedrivePolicy",
				"Attributes.entry.1.value": `{"MOCK_REDRIVE_POLICY"}`,
				"Endpoint":                 "MockEmail@gmail.com",
				"Protocol":                 "email",
				"TopicArn":                 "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
			},
			statusCode: http.StatusBadRequest,
			code:       "InvalidParameter",
			message:    "Key: 'SubscribeInput.Attributes.RedrivePolicy' Error:Field validation for 'RedrivePolicy' failed on the 'policy' tag",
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

		Subscribe(m.c)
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

func (m *mockSubscribe) TestSubscribeFailed() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Subscribe", mock.Anything).Return(nil, errors.New("MOCK_ERROR"))
	sns.ReplaceGlobal(mockOp)

	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	for key, value := range map[string]string{
		"Protocol": "https",
		"Endpoint": "https://mockhttps.asus.com",
		"TopicArn": "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPICNAME",
	} {
		m.WithQuery(m.c, key, value)
	}
	Subscribe(m.c)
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
