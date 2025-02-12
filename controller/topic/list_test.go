package topic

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
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockListTopic struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestListTopicSuite(t *testing.T) {
	s := &mockListTopic{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockListTopic) SetupTest() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
}

func (m *mockListTopic) TestSuccessListTopics() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	// define module ListTopics
	getListTopicsOutput := &sns.ListTopicsOutput{
		TopicName: []string{"MOCK_TOPIC_1", "MOCK_TOPIC_2", "MOCK_TOPIC_3"},
		NextToken: "",
	}
	mockOp.On("ListTopics", mock.Anything).Return(getListTopicsOutput, nil)
	sns.ReplaceGlobal(mockOp)

	// call controller ListTopics
	ListTopics(m.c)

	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListTopicsResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<ListTopicsResult>
			<Topics>
				<member>
					<TopicArn>MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPIC_1</TopicArn>
				</member>
				<member>
					<TopicArn>MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPIC_2</TopicArn>
				</member>
				<member>
					<TopicArn>MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPIC_3</TopicArn>
				</member>
			</Topics>
		</ListTopicsResult>
		<ResponseMetadata>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ResponseMetadata>
	</ListTopicsResponse>`)
}

func (m *mockListTopic) TestSuccessListTopicsWithNextToken() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	// define module ListTopics, 假設總共有 105 筆資料，預計顯示第 101~105 筆
	getListTopicsOutput := &sns.ListTopicsOutput{
		NextToken: "MOCK_NEXT_TOKEN",
	}
	mockOp.On("ListTopics", mock.Anything).Return(getListTopicsOutput, nil)
	sns.ReplaceGlobal(mockOp)

	// call controller ListTopics
	ListTopics(m.c)

	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListTopicsResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<ListTopicsResult>
			<NextToken>MOCK_NEXT_TOKEN</NextToken>
			<Topics></Topics>
		</ListTopicsResult>
		<ResponseMetadata>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ResponseMetadata>
	</ListTopicsResponse>`)
}

func (m *mockListTopic) TestInvalidNextToken() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	sns.ReplaceGlobal(mockOp)
	m.WithQuery(m.c, "NextToken", "MOCK_INVALID_NEXT_TOKEN")

	// call controller ListTopics
	ListTopics(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>InvalidParameter</Code>
			<Message>Invalid parameter: NextToken</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockListTopic) TestErrorModuleListTopics() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	// define module ListTopics
	mockOp.On("ListTopics", mock.Anything).Return(nil, fmt.Errorf("sns module return error"))
	sns.ReplaceGlobal(mockOp)

	// call controller ListTopics
	ListTopics(m.c)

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
