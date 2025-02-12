package resource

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
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockPublish struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestPublishSuite(t *testing.T) {
	s := &mockPublish{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockPublish) SetupTest() {
	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
}

func (m *mockPublish) TestSuccessPublish() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")

	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_UID"}, ":"))
	m.WithQuery(m.c, "Subject", "MOCK_SUBJECT")
	m.WithQuery(m.c, "Message", "MOCK_MESSAGE")
	m.WithQuery(m.c, "MessageStructure", "json")
	m.WithQuery(m.c, "MessageAttributes.entry.1.Name", "MOCK_NAME")
	m.WithQuery(m.c, "MessageAttributes.entry.1.Value.DataType", "String")
	m.WithQuery(m.c, "MessageAttributes.entry.1.Value.StringValue", "MOCK_VALUE")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Publish", mock.Anything).Return(&sns.PublishOutput{
		MessageId: "MOCK_MESSAGE_ID",
	}, nil)
	sns.ReplaceGlobal(mockOp)
	Publish(m.c)

	// Compare
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <PublishResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
 		<PublishResult>
	    	<MessageId>MOCK_MESSAGE_ID</MessageId>
 	  	</PublishResult>
 	  	<ResponseMetadata>
 	    	<RequestId>MOCK_REQUEST_ID</RequestId>
 	  	</ResponseMetadata>
	</PublishResponse>`)
}

func (m *mockPublish) TestInvalidTopicArn() {
	// Call request function
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Publish", mock.Anything).Return(&sns.PublishOutput{
		MessageId: "MOCK_MESSAGE_ID",
	}, nil)
	sns.ReplaceGlobal(mockOp)

	for _, testcase := range []struct {
		scheme   string
		topicArn string
		response string
	}{
		{
			scheme:   "empty arn",
			topicArn: "",
			response: `
			<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
				<Error>
					<Type>Sender</Type>
					<Code>MalformedInput</Code>
					<Message>Key: 'PublishInput.TopicArn' Error:Field validation for 'TopicArn' failed on the 'required' tag</Message>
				</Error>
				<RequestId>MOCK_REQUEST_ID</RequestId>
			</ErrorResponse>`,
		},
		{
			scheme:   "format not match",
			topicArn: strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sqs", "MOCK_REGION", "MOCK_PID", "MOCK_UID"}, ":"),
			response: `
			<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
				<Error>
					<Type>Sender</Type>
					<Code>MalformedInput</Code>
					<Message>Arn format not match, Arn:MOCK_PREFIX:MOCK_PARTITION:sqs:MOCK_REGION:MOCK_PID:MOCK_UID</Message>
				</Error>
				<RequestId>MOCK_REQUEST_ID</RequestId>
			</ErrorResponse>`,
		},
	} {
		m.w = httptest.NewRecorder()
		m.c, _ = gin.CreateTestContext(m.w)
		m.NewRequest(m.c)
		m.c.Set(cnt.CtxProjectID, "MOCK_PID")
		m.c.Set(cnt.CtxUserID, "MOCK_UID")

		m.WithQuery(m.c, "TopicArn", testcase.topicArn)
		m.WithQuery(m.c, "Subject", "MOCK_SUBJECT")
		m.WithQuery(m.c, "Message", "MOCK_MESSAGE")
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

		// Call request function
		Publish(m.c)

		// Compare
		m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
		m.XMLAssertf(m.w.Body.String(), testcase.response)
	}
}

func (m *mockPublish) TestInvalidMessageAttributes() {
	// Call request function
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Publish", mock.Anything).Return(&sns.PublishOutput{
		MessageId: "MOCK_MESSAGE_ID",
	}, nil)
	sns.ReplaceGlobal(mockOp)

	for _, testcase := range []struct {
		scheme           string
		msgAttrsName     string
		msgAttrsDataType string
		msgAttrsValue    string
		response         string
	}{
		{
			scheme:           "invalid data type",
			msgAttrsName:     "MOCK_NAME",
			msgAttrsDataType: "Boolean",
			msgAttrsValue:    "MOCK_VALUE",
			response: `
			<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
				<Error>
					<Type>Sender</Type>
					<Code>MalformedInput</Code>
					<Message>invalid input: invalid data type</Message>
				</Error>
				<RequestId>MOCK_REQUEST_ID</RequestId>
			</ErrorResponse>`,
		},
	} {
		m.w = httptest.NewRecorder()
		m.c, _ = gin.CreateTestContext(m.w)
		m.NewRequest(m.c)
		m.c.Set(cnt.CtxProjectID, "MOCK_PID")
		m.c.Set(cnt.CtxUserID, "MOCK_UID")

		m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_UID"}, ":"))
		m.WithQuery(m.c, "Subject", "MOCK_SUBJECT")
		m.WithQuery(m.c, "Message", "MOCK_MESSAGE")
		m.WithQuery(m.c, "MessageAttributes.entry.1.Name", testcase.msgAttrsName)
		m.WithQuery(m.c, "MessageAttributes.entry.1.Value.DataType", testcase.msgAttrsDataType)
		m.WithQuery(m.c, "MessageAttributes.entry.1.Value.StringValue", testcase.msgAttrsValue)
		m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

		// Call request function
		Publish(m.c)

		// Compare
		m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
		m.XMLAssertf(m.w.Body.String(), testcase.response)
	}
}

func (m *mockPublish) TestInvalidMessage() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")

	m.WithQuery(m.c, "TopicArn", "MOCK_TOPIC_ARN")
	m.WithQuery(m.c, "Subject", "MOCK_SUBJECT")
	// m.WithQuery(m.c, "Message", "MOCK_MESSAGE")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	// Call request function
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Publish", mock.Anything).Return(&sns.PublishOutput{
		MessageId: "MOCK_MESSAGE_ID",
	}, nil)
	sns.ReplaceGlobal(mockOp)

	// Call request function
	Publish(m.c)

	// Compare
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'PublishInput.Message' Error:Field validation for 'Message' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockPublish) TestPublishFailedMessage() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")

	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_UID"}, ":"))
	m.WithQuery(m.c, "Subject", "MOCK_SUBJECT")
	m.WithQuery(m.c, "Message", "MOCK_MESSAGE")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	// Call request function
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("Publish", mock.Anything).Return(&sns.PublishOutput{}, fmt.Errorf("publish failed"))
	sns.ReplaceGlobal(mockOp)

	// Call request function
	Publish(m.c)

	// Compare
	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
}
