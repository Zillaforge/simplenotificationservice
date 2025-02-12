package topic

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockDeleteTopic struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestDeleteTopicSuite(t *testing.T) {
	s := &mockDeleteTopic{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockDeleteTopic) SetupTest() {
	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
}

func (m *mockDeleteTopic) TestDeleteTopicSuccessful() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("DeleteTopic", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")
	m.NewRequest(m.c)
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_UID"}, ":"))
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	DeleteTopic(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
		<DeleteTopicResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
			<ResponseMetadata>
				<RequestId>MOCK_REQUEST_ID</RequestId>
			</ResponseMetadata>
		</DeleteTopicResponse>`)
}

func (m *mockDeleteTopic) TestTopicArnIsEmpty() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("DeleteTopic", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	DeleteTopic(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
		<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
			<Error>
				<Type>Sender</Type>
				<Code>MalformedInput</Code>
				<Message>Key: 'DeleteTopicInput.TopicArn' Error:Field validation for 'TopicArn' failed on the 'required' tag</Message>
			</Error>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ErrorResponse>`)
}

func (m *mockDeleteTopic) TestTopicArnIsInvalid() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("DeleteTopic", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)
	for _, testcase := range []struct {
		topicARN   string
		statusCode int
	}{
		{
			topicARN:   strings.Join([]string{"", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"),
			statusCode: http.StatusInternalServerError,
		},
		{
			topicARN:   strings.Join([]string{"MOCK_PREFIX", "", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"),
			statusCode: http.StatusInternalServerError,
		},
		{
			topicARN:   strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"),
			statusCode: http.StatusInternalServerError,
		},
		{
			topicARN:   strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"),
			statusCode: http.StatusInternalServerError,
		},
		{
			topicARN:   strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "", "MOCK_TOPIC_NAME"}, ":"),
			statusCode: http.StatusInternalServerError,
		},
		{
			topicARN:   strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", ""}, ":"),
			statusCode: http.StatusInternalServerError,
		},
		{
			topicARN:   "",
			statusCode: http.StatusBadRequest,
		},
	} {
		m.w = httptest.NewRecorder()
		m.c, _ = gin.CreateTestContext(m.w)
		m.c.Set(cnt.CtxProjectID, "MOCK_PID")
		m.c.Set(cnt.CtxUserID, "MOCK_UID")
		m.NewRequest(m.c)
		m.WithQuery(m.c, "TopicArn", testcase.topicARN)
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
		DeleteTopic(m.c)
		m.Equal(testcase.statusCode, m.w.Result().StatusCode)
	}
}

func (m *mockDeleteTopic) TestDeleteTopicFailed() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("DeleteTopic", mock.Anything).Return(errors.New(""))
	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")
	m.NewRequest(m.c)
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	DeleteTopic(m.c)
	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
}
