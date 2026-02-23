package resource

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/controller"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockUntagResource struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestUntagResource(t *testing.T) {
	s := &mockUntagResource{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockUntagResource) SetupTest() {
	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
}

func (m *mockUntagResource) TestUntagResourceSuccessful() {

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	untagResourceInput := &sns.UntagResourceInput{
		InputBase: sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: "MOCK_PID", RequestID: "MOCK_REQUEST_ID"}},
		TopicName: "MOCK_TOPIC_NAME",
		TagKeys: []controller.TagKeyEntity{
			{
				Key: "TAG_KEY_1",
			},
			{
				Key: "TAG_KEY_2",
			},
		},
	}

	mockOp.On("UntagResource", untagResourceInput).Return(nil)

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "TagKeys.TagKey.1", "TAG_KEY_1")
	m.WithQuery(m.c, "TagKeys.TagKey.2", "TAG_KEY_2")

	UntagResource(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<UntagResourceOutput xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<UntagResourceResult></UntagResourceResult>
		<ResponseMetadata>
		<RequestId>MOCK_REQUEST_ID</RequestId>
		</ResponseMetadata>
	</UntagResourceOutput>`)
}

func (m *mockUntagResource) TestNilResourceArn() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.WithQuery(m.c, "TagKeys.TagKey.1", "TAG_KEY_1")
	m.WithQuery(m.c, "TagKeys.TagKey.2", "TAG_KEY_2")

	// call controller TagResource
	UntagResource(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
		<Type>Sender</Type>
		<Code>MalformedInput</Code>
		<Message>Key: 'UntagResourceInput.ResourceArn' Error:Field validation for 'ResourceArn' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockUntagResource) TestEmptyTagKeys() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))

	// call controller TagResource
	UntagResource(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
		<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
			<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'UntagResourceInput.TagKeys' Error:Field validation for 'TagKeys' failed on the 'required' tag</Message>
			</Error>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ErrorResponse>`)
}

func (m *mockUntagResource) TestFailedInputResourceArn() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX_ERROR", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "TagKeys.TagKey.1", "TAG_KEY_1")
	m.WithQuery(m.c, "TagKeys.TagKey.2", "TAG_KEY_2")

	UntagResource(m.c)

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

func (m *mockUntagResource) TestUntagResourceModuleReturnError() {

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	untagResourceInput := &sns.UntagResourceInput{
		InputBase: sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: "MOCK_PID", RequestID: "MOCK_REQUEST_ID"}},
		TopicName: "MOCK_TOPIC_NAME",
		TagKeys: []controller.TagKeyEntity{
			{
				Key: "TAG_KEY_1",
			},
			{
				Key: "TAG_KEY_2",
			},
		},
	}

	mockOp.On("UntagResource", untagResourceInput).Return(errors.New("sns module return error"))

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "TagKeys.TagKey.1", "TAG_KEY_1")
	m.WithQuery(m.c, "TagKeys.TagKey.2", "TAG_KEY_2")

	UntagResource(m.c)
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
