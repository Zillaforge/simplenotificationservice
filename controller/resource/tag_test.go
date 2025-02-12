package resource

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/controller"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	"pegasus-cloud.com/aes/toolkits/mviper"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockTagResource struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestTagResourceSuite(t *testing.T) {
	s := &mockTagResource{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockTagResource) SetupTest() {
	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
	mviper.Set("policy.topic_delivery_policy", "MOCK_EFFECTIVE_DELIVERY_POLICY")
}

func (m *mockTagResource) TestSuccessTagResource() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	// define module TagResource
	tagResourceInput := &sns.TagResourceInput{
		InputBase: sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: "MOCK_PID", RequestID: "MOCK_REQUEST_ID"}},
		TopicName: "MOCK_TOPIC_NAME",
		Tags: []controller.TagEntity{
			{
				Key:   "TAG_KEY_1",
				Value: "TAG_VALUE_1",
			},
			{
				Key:   "TAG_KEY_2",
				Value: "TAG_VALUE_2",
			},
		},
	}
	mockOp.On("TagResource", tagResourceInput).Return(nil)

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "Tags.Member.1.Key", "TAG_KEY_1")
	m.WithQuery(m.c, "Tags.Member.1.Value", "TAG_VALUE_1")
	m.WithQuery(m.c, "Tags.Tag.2.Key", "TAG_KEY_2")
	m.WithQuery(m.c, "Tags.Tag.2.Value", "TAG_VALUE_2")

	// call controller TagResource
	TagResource(m.c)

	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<TagResourceResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<TagResourceResult/>
		<ResponseMetadata>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ResponseMetadata>
	</TagResourceResponse>`)
}

func (m *mockTagResource) TestEmptyResourceArn() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.WithQuery(m.c, "Tags.Member.1.Key", "TAG_KEY_1")
	m.WithQuery(m.c, "Tags.Member.1.Value", "TAG_VALUE_1")
	m.WithQuery(m.c, "Tags.Tag.2.Key", "TAG_KEY_2")
	m.WithQuery(m.c, "Tags.Tag.2.Value", "TAG_VALUE_2")

	// call controller TagResource
	TagResource(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
		<Type>Sender</Type>
		<Code>MalformedInput</Code>
		<Message>Key: 'TagResourceInput.ResourceArn' Error:Field validation for 'ResourceArn' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockTagResource) TestEmptyTags() {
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
	TagResource(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
		<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
			<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'TagResourceInput.Tags' Error:Field validation for 'Tags' failed on the 'required' tag</Message>
			</Error>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ErrorResponse>`)
}

func (m *mockTagResource) TestInvalidResourceArn() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX_ERROR", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "Tags.Member.1.Key", "TAG_KEY_1")
	m.WithQuery(m.c, "Tags.Member.1.Value", "TAG_VALUE_1")
	m.WithQuery(m.c, "Tags.Tag.2.Key", "TAG_KEY_2")
	m.WithQuery(m.c, "Tags.Tag.2.Value", "TAG_VALUE_2")

	// call controller TagResource
	TagResource(m.c)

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

func (m *mockTagResource) TestErrorModuleTagResource() {
	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}

	// define module TagResource
	tagResourceInput := &sns.TagResourceInput{
		InputBase: sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: "MOCK_PID", RequestID: "MOCK_REQUEST_ID"}},
		TopicName: "MOCK_TOPIC_NAME",
		Tags: []controller.TagEntity{
			{
				Key:   "TAG_KEY_1",
				Value: "TAG_VALUE_1",
			},
		},
	}
	mockOp.On("TagResource", tagResourceInput).Return(fmt.Errorf("sns module return error"))

	sns.ReplaceGlobal(mockOp)
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "Tags.Member.1.Key", "TAG_KEY_1")
	m.WithQuery(m.c, "Tags.Member.1.Value", "TAG_VALUE_1")

	// call controller TagResource
	TagResource(m.c)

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
