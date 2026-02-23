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
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockSetTopicAttributes struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestSetTopicAttributeSuite(t *testing.T) {
	s := &mockSetTopicAttributes{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockSetTopicAttributes) SetupTest() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)

	m.c.Set(cnt.CtxProjectID, "MOCK_PID")
	m.c.Set(cnt.CtxUserID, "MOCK_UID")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")

	arn.Init("MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION")
}

func (m *mockSetTopicAttributes) TestDisplayNameSuccess() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "AttributeName", displayName)
	m.WithQuery(m.c, "AttributeValue", "MOCK_ATTRIBUTE_VALUE")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <SetTopicAttributesResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <ResponseMetadata>
        <RequestId>MOCK_REQUEST_ID</RequestId>
    </ResponseMetadata>
    </SetTopicAttributesResponse>`)
}

func (m *mockSetTopicAttributes) TestKmskmsMasterKeyIdSuccess() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "AttributeName", kmsMasterKeyId)
	m.WithQuery(m.c, "AttributeValue", "MOCK_ATTRIBUTE_VALUE")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <SetTopicAttributesResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <ResponseMetadata>
        <RequestId>MOCK_REQUEST_ID</RequestId>
    </ResponseMetadata>
    </SetTopicAttributesResponse>`)
}

func (m *mockSetTopicAttributes) TestDeliveryPolicySuccess() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "AttributeName", deliveryPolicy)
	mockAttributeValue :=
		`{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
		"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
		"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`
	m.WithQuery(m.c, "AttributeValue", mockAttributeValue)

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <SetTopicAttributesResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <ResponseMetadata>
        <RequestId>MOCK_REQUEST_ID</RequestId>
    </ResponseMetadata>
    </SetTopicAttributesResponse>`)
}

func (m *mockSetTopicAttributes) TestPolicySuccess() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "AttributeName", policy)
	mockAttributeValue :=
		`{"mockPolicy":"mockPolicy"}`
	m.WithQuery(m.c, "AttributeValue", mockAttributeValue)

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <SetTopicAttributesResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    <ResponseMetadata>
        <RequestId>MOCK_REQUEST_ID</RequestId>
    </ResponseMetadata>
    </SetTopicAttributesResponse>`)
}

func (m *mockSetTopicAttributes) TestInvalidAttributeName() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "AttributeName", "MOCK_INVALID_ATTRIBUTE_NAME")
	m.WithQuery(m.c, "AttributeValue", "MOCK_ATTRIBUTE_VALUE")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
	    <Error>
	        <Type>Sender</Type>
	        <Code>InvalidParameter</Code>
	        <Message>Invalid parameter</Message>
	    </Error>
	    <RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockSetTopicAttributes) TestInvalidDeliveryPolicy() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "AttributeName", deliveryPolicy)
	m.WithQuery(m.c, "AttributeValue", "MOCK_INVALID_ATTRIBUTE_VALUE")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
	    <Error>
	        <Type>Sender</Type>
	        <Code>InvalidParameter</Code>
	        <Message>invalid character 'M' looking for beginning of value</Message>
	    </Error>
	    <RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockSetTopicAttributes) TestInvalidPolicy() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "AttributeName", policy)
	m.WithQuery(m.c, "AttributeValue", "MOCK_INVALID_ATTRIBUTE_VALUE")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
	    <Error>
	        <Type>Sender</Type>
	        <Code>InvalidParameter</Code>
	        <Message>Invalid parameter</Message>
	    </Error>
	    <RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockSetTopicAttributes) TestSetTopicAttributesModuleFail() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "AttributeName", displayName)
	m.WithQuery(m.c, "AttributeValue", "MOCK_ATTRIBUTE_VALUE")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(errors.New("MOCK_ERROR_MSG"))
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
    <ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
	    <Error>
	        <Type>Sender</Type>
	        <Code>InternalError</Code>
	        <Message>MOCK_ERROR_MSG</Message>
	    </Error>
	    <RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockSetTopicAttributes) TestEmptyAttributeName() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	// m.WithQuery(m.c, "AttributeName", "MOCK_ATTRIBUTE_NAME")
	m.WithQuery(m.c, "AttributeValue", "MOCK_ATTRIBUTE_VALUE")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(m.w.Result().StatusCode, http.StatusBadRequest)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
		<Type>Sender</Type>
		<Code>InvalidParameter</Code>
		<Message>Key: 'SetTopicAttributesInput.AttributeName' Error:Field validation for 'AttributeName' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockSetTopicAttributes) TestEmptyTopicArn() {
	// m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID", "MOCK_TOPIC_NAME"}, ":"))
	m.WithQuery(m.c, "AttributeValue", "MOCK_ATTRIBUTE_VALUE")
	m.WithQuery(m.c, "AttributeName", "MOCK_ATTRIBUTE_NAME")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(m.w.Result().StatusCode, http.StatusBadRequest)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
		<Type>Sender</Type>
		<Code>InvalidParameter</Code>
		<Message>Key: 'SetTopicAttributesInput.TopicArn' Error:Field validation for 'TopicArn' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockSetTopicAttributes) TestInvalidTopicArn() {
	m.WithQuery(m.c, "TopicArn", strings.Join([]string{"MOCK_PREFIX", "MOCK_PARTITION", "sns", "MOCK_REGION", "MOCK_PID"}, ":"))
	m.WithQuery(m.c, "AttributeValue", "MOCK_ATTRIBUTE_VALUE")
	m.WithQuery(m.c, "AttributeName", "MOCK_ATTRIBUTE_NAME")

	mockOp := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockOp.On("SetTopicAttributes", mock.Anything).Return(nil)
	sns.ReplaceGlobal(mockOp)

	SetTopicAttributes(m.c)

	m.Equal(m.w.Result().StatusCode, http.StatusBadRequest)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
		<Type>Sender</Type>
		<Code>InvalidParameter</Code>
		<Message>Arn format not match, Arn:MOCK_PREFIX:MOCK_PARTITION:sns:MOCK_REGION:MOCK_PID</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}
