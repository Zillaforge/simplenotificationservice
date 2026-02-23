package subscription

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockConfirmSubscription struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestConfirmSubscriptionSuite(t *testing.T) {
	s := &mockConfirmSubscription{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockConfirmSubscription) SetupTest() {
	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
}

func (m *mockConfirmSubscription) TestConfirmSubscriptionSuccessful() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("ConfirmSubscription", mock.Anything).Return(&sns.ConfirmSubscriptionOutput{
		SubscriptionID: "MOCK_SUBSCRIPTION_ID",
	}, nil)
	sns.ReplaceGlobal(mockOp)
	for _, testcase := range []struct {
		params map[string]string
	}{
		{
			params: map[string]string{
				"TopicArn": "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:ac94ca3c-2376-43df-a5e2-2e2c39595630:MOCK_TOPICNAME",
				"Token":    "53b379aacc52f530f02ee65857c2714181aa782f5f6e9860cf44d5c570b1587940f8fea93cdc3e924290a05b5e3882ddf9456ee4dec0891b52ea354ed144bac2e83ae6675bb694b4ddfcb8bc183080b236f02ea57b54f12c32b38cbfae0ecf84d901622cc6de2201a8975eaf8c2c7f869cd4cffb74baa520c66efefb5bba159c",
			},
		},
	} {
		m.w = httptest.NewRecorder()
		m.c, _ = gin.CreateTestContext(m.w)
		m.c.Set(cnt.CtxUserID, "MOCK_UID")
		m.NewRequest(m.c)
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
		for key, value := range testcase.params {
			m.WithQuery(m.c, key, value)
		}
		ConfirmSubscription(m.c)
		m.Equal(http.StatusOK, m.w.Result().StatusCode)
		m.XMLAssertf(m.w.Body.String(), `
		<ConfirmSubscriptionResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
			<ConfirmSubscriptionResult>
				<SubscriptionArn>[[PRESENCE]]</SubscriptionArn>
			</ConfirmSubscriptionResult>
			<ResponseMetadata>
				<RequestId>MOCK_REQUEST_ID</RequestId>
			</ResponseMetadata>
		</ConfirmSubscriptionResponse>`)
	}
}

func (m *mockConfirmSubscription) TestConfirmSubscriptionModuleReturnError() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("ConfirmSubscription", mock.Anything).Return(nil, errors.New(""))
	sns.ReplaceGlobal(mockOp)
	for _, testcase := range []struct {
		params map[string]string
	}{
		{
			params: map[string]string{
				"TopicArn": "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:ac94ca3c-2376-43df-a5e2-2e2c39595630:MOCK_TOPICNAME",
				"Token":    "53b379aacc52f530f02ee65857c2714181aa782f5f6e9860cf44d5c570b1587940f8fea93cdc3e924290a05b5e3882ddf9456ee4dec0891b52ea354ed144bac2e83ae6675bb694b4ddfcb8bc183080b236f02ea57b54f12c32b38cbfae0ecf84d901622cc6de2201a8975eaf8c2c7f869cd4cffb74baa520c66efefb5bba159c",
			},
		},
	} {
		m.w = httptest.NewRecorder()
		m.c, _ = gin.CreateTestContext(m.w)
		m.c.Set(cnt.CtxUserID, "MOCK_UID")
		m.NewRequest(m.c)
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
		for key, value := range testcase.params {
			m.WithQuery(m.c, key, value)
		}
		ConfirmSubscription(m.c)
		m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
		m.XMLAssertf(m.w.Body.String(), `
		<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
			<Error>
				<Type>Sender</Type>
				<Code>Internal Server Error</Code>
			</Error>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ErrorResponse>`)
	}
}

func (m *mockConfirmSubscription) TestConfirmSubscriptionFailed() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("ConfirmSubscription", mock.Anything).Return(&sns.ConfirmSubscriptionOutput{
		SubscriptionID: "MOCK_SUBSCRIPTION_ID",
	}, nil)
	sns.ReplaceGlobal(mockOp)
	for _, testcase := range []struct {
		params  map[string]string
		code    int
		message string
	}{
		{
			code:    http.StatusBadRequest,
			message: `Key: 'ConfirmSubscriptionInput.Token' Error:Field validation for 'Token' failed on the 'required' tag&#xA;Key: 'ConfirmSubscriptionInput.TopicArn' Error:Field validation for 'TopicArn' failed on the 'required' tag`,
		},
		{
			params: map[string]string{
				"TopicArn": "",
			},
			code:    http.StatusBadRequest,
			message: `Key: 'ConfirmSubscriptionInput.Token' Error:Field validation for 'Token' failed on the 'required' tag&#xA;Key: 'ConfirmSubscriptionInput.TopicArn' Error:Field validation for 'TopicArn' failed on the 'required' tag`,
		},
		{
			params: map[string]string{
				"TopicArn": "MOCK_TOPIC_ARN",
			},
			code:    http.StatusBadRequest,
			message: `Key: 'ConfirmSubscriptionInput.Token' Error:Field validation for 'Token' failed on the 'required' tag`,
		},
		{
			params: map[string]string{
				"TopicArn": "MOCK_TOPIC_ARN",
				"Token":    "MOCK_TOKEN",
			},
			code:    http.StatusBadRequest,
			message: `Arn format not match, Arn:MOCK_TOPIC_ARN`,
		},
	} {
		m.w = httptest.NewRecorder()
		m.c, _ = gin.CreateTestContext(m.w)
		m.c.Set(cnt.CtxProjectID, "MOCK_PID")
		m.c.Set(cnt.CtxUserID, "MOCK_UID")
		m.NewRequest(m.c)
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
		for key, value := range testcase.params {
			m.WithQuery(m.c, key, value)
		}
		ConfirmSubscription(m.c)
		m.Equal(testcase.code, m.w.Result().StatusCode)
		m.XMLAssertf(m.w.Body.String(), fmt.Sprintf(`
		<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
			<Error>
				<Type>Sender</Type>
				<Code>MalformedInput</Code>
				<Message>%s</Message>
			</Error>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ErrorResponse>`, testcase.message))
	}
}

func (m *mockConfirmSubscription) TestTokenDecodeFail() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)

	m.WithQuery(m.c, "TopicArn", "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:ac94ca3c-2376-43df-a5e2-2e2c39595630:MOCK_TOPICNAME")
	m.WithQuery(m.c, "Token", "0000000")
	ConfirmSubscription(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
		<Type>Sender</Type>
		<Code>MalformedInput</Code>
		<Message>encoding/hex: odd length hex string</Message>
		</Error>
		<RequestId></RequestId>
	</ErrorResponse>`)
}

func (m *mockConfirmSubscription) TestProjectOfTokenAndTopicArnNotMatch() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)

	m.WithQuery(m.c, "TopicArn", "MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:22222222-2222-2222-2222-222222222222:MOCK_TOPICNAME")
	m.WithQuery(m.c, "Token", "53b379aacc52f530f02ee65857c2714181aa782f5f6e9860cf44d5c570b1587940f8fea93cdc3e924290a05b5e3882ddf9456ee4dec0891b52ea354ed144bac2e83ae6675bb694b4ddfcb8bc183080b236f02ea57b54f12c32b38cbfae0ecf84d901622cc6de2201a8975eaf8c2c7f869cd4cffb74baa520c66efefb5bba159c")

	ConfirmSubscription(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
		<Type>Sender</Type>
		<Code>MalformedInput</Code>
		<Message>token and TopicArn not match</Message>
		</Error>
		<RequestId></RequestId>
	</ErrorResponse>`)
}
