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
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"pegasus-cloud.com/aes/toolkits/mviper"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockListTagsForResource struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestListTagForResourceSuite(t *testing.T) {
	s := &mockListTagsForResource{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockListTagsForResource) SetupTest() {
	// For arn.ParseResourceArn
	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
	mviper.Set("policy.topic_delivery_policy", "MOCK_EFFECTIVE_DELIVERY_POLICY")

	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
}

func (m *mockListTagsForResource) TestSuccessListTagsForResource() {
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")

	// Define module ListTagsForResource
	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	listTagsForResourceInput := &sns.ListTagsForResourcesInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: "MOCK_PID",
				RequestID: "MOCK_REQUEST_ID",
			},
		},
		TopicName: "MOCK_TOPIC_NAME",
	}
	mockMod.On("ListTagsForResources", listTagsForResourceInput).Return(&sns.ListTagsForResourcesOutput{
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
	}, nil)
	sns.ReplaceGlobal(mockMod)

	// Call request function
	ListTagsForResource(m.c)

	// Compare
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListTagsForResourceResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<ListTagsForResourceResult>
			<Tags>
				<member>
					<Key>TAG_KEY_1</Key>
					<Value>TAG_VALUE_1</Value>
				</member>
				<member>
					<Key>TAG_KEY_2</Key>
					<Value>TAG_VALUE_2</Value>
				</member>
			</Tags>
		</ListTagsForResourceResult>
		<ResponseMetadata>
			<RequestId>MOCK_REQUEST_ID</RequestId>
		</ResponseMetadata>
	</ListTagsForResourceResponse>
	`)
}

func (m *mockListTagsForResource) TestFailedListTagsForResource() {
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")

	// Define module ListTagsForResource
	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockMod.On("ListTagsForResources", mock.Anything).Return(nil, fmt.Errorf("TestFailedListTagsForResource Error"))
	sns.ReplaceGlobal(mockMod)

	// Call request function
	ListTagsForResource(m.c)

	// Compare
	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>Internal Server Error</Code>
			<Message>TestFailedListTagsForResource Error</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>
	`)
}

func (m *mockListTagsForResource) TestEmptyResourceArn() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	// m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	ListTagsForResource(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'ListTagsForResourceInput.ResourceArn' Error:Field validation for 'ResourceArn' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>
	`)
}

func (m *mockListTagsForResource) TestInvalidResourceArn() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	// change MOCK_PREFIX to MOCK_PREFIX_ERROR to test
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX_ERROR", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))

	ListTagsForResource(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Arn format not match, Arn:MOCK_PREFIX_ERROR:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID:MOCK_TOPIC_NAME</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockListTagsForResource) TestMismatchPID() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	// m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.WithQuery(m.c, "ResourceArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))

	ListTagsForResource(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>Forbidden</Code>
			<Message>no project found for the given parameters</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}
