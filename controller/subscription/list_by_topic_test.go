package subscription

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"github.com/Zillaforge/toolkits/mviper"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockListSubscriptionsByTopic struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestListSubscriptionsByTopicSuite(t *testing.T) {
	s := &mockListSubscriptionsByTopic{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockListSubscriptionsByTopic) SetupTest() {
	listByTopicInitArnInfo()
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
	arn.Init("arn", "aws", "sns", "default")
}

func listByTopicInitArnInfo() {
	mviper.Set("simple_notification_service.arn.prefix", "arn")
	mviper.Set("simple_notification_service.arn.partition", "aws")
	mviper.Set("simple_notification_service.arn.region", "default")
	arn.Init("arn", "aws", "sns", "default")
}

// ListSubscriptions ...
func (mo mockModules) ListSubscriptionsByTopic(input *sns.ListSubscriptionsByTopicInput) (output *sns.ListSubscriptionsByTopicOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.ListSubscriptionsByTopicOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.ListSubscriptionsByTopicOutput), args.Get(1).(error)
	}
}

func (m *mockListSubscriptionsByTopic) TestEmptyTopicArn() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	ListSubscriptionsByTopic(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>Key: 'ListSubscriptionsByTopicInput.TopicArn' Error:Field validation for 'TopicArn' failed on the 'required' tag</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockListSubscriptionsByTopic) TestTopicArnError() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.WithQuery(m.c, "TopicArn", "MOCK_TOPIC_ARN")
	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	sns.ReplaceGlobal(mockMod)
	ListSubscriptionsByTopic(m.c)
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

func (m *mockListSubscriptionsByTopic) TestTopicArnErrorWithProjectID() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "ac94ca3c-2376-43df-a5e2-2e2c39595630")
	m.WithQuery(m.c, "TopicArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC")
	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	sns.ReplaceGlobal(mockMod)
	ListSubscriptionsByTopic(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>MalformedInput</Code>
			<Message>TopicArn ProjectID is incorrect</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockListSubscriptionsByTopic) TestTopicNameNotExist() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.WithQuery(m.c, "TopicArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC")
	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockMod.On("ListSubscriptionsByTopic", mock.Anything).Return(&sns.ListSubscriptionsByTopicOutput{}, errors.New("topic is not exist"))
	sns.ReplaceGlobal(mockMod)
	ListSubscriptionsByTopic(m.c)
	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
		<Error>
			<Type>Sender</Type>
			<Code>Internal Server Error</Code>
			<Message>topic is not exist</Message>
		</Error>
		<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>`)
}

func (m *mockListSubscriptionsByTopic) TestNextTokenOutput() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.WithQuery(m.c, "TopicArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME")
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	mockMod.On("ListSubscriptionsByTopic", mock.Anything).Return(&sns.ListSubscriptionsByTopicOutput{
		NextToken: "MOCK_NEXT_TOKEN",
	}, nil)
	sns.ReplaceGlobal(mockMod)
	ListSubscriptionsByTopic(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListSubscriptionsByTopicResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
	  <ListSubscriptionsByTopicResult>
	    <Subscriptions></Subscriptions>
	    <NextToken>MOCK_NEXT_TOKEN</NextToken>
	  </ListSubscriptionsByTopicResult>
	  <ResponseMetadata>
	    <RequestId>MOCK_REQUEST_ID</RequestId>
	  </ResponseMetadata>
     </ListSubscriptionsByTopicResponse>
	`)
}

func (m *mockListSubscriptionsByTopic) TestSuccess() {
	mockNextToken := "NP+BAwEBCU5leHRUb2tlbgH/ggABAgEGT2Zmc2V0AQQAAQ1Vbml4VGltZXN0YW1wAQQAAAAG/4IB/8gA"
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.CtxUserID, "MOCK_USER_ID")
	m.WithQuery(m.c, "NextToken", mockNextToken)
	m.WithQuery(m.c, "TopicArn", "arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME")
	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	inputbase := sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: "MOCK_PROJECT_ID", UserID: "MOCK_USER_ID", RequestID: "MOCK_REQUEST_ID"}}
	listSubscriptionsByTopicOutput := &sns.ListSubscriptionsByTopicOutput{}
	listSubscriptionsByTopicOutput.Member = append(listSubscriptionsByTopicOutput.Member, sns.Subscription{
		TopicID:        "MOCK_TOPIC_ID",
		SubscriptionID: "MOCK_SUBSCRIPTION_ID",
		Endpoint:       "MOCK_ENDPOINT",
		Protocol:       "MOCK_PROTOCOL",
		Owner:          "MOCK_OWNER",
	})
	listSubscriptionsByTopicOutput.NextToken = mockNextToken
	mockMod.On("ListSubscriptionsByTopic", &sns.ListSubscriptionsByTopicInput{
		InputBase: inputbase,
		NextToken: mockNextToken,
		TopicName: "MOCK_TOPIC_NAME"}).Return(listSubscriptionsByTopicOutput, nil)
	sns.ReplaceGlobal(mockMod)
	ListSubscriptionsByTopic(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListSubscriptionsByTopicResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
	  <ListSubscriptionsByTopicResult>
	     <Subscriptions>
	        <member>
	         <Endpoint>MOCK_ENDPOINT</Endpoint>
	         <Owner>MOCK_OWNER</Owner>
	         <Protocol>MOCK_PROTOCOL</Protocol>
	         <SubscriptionArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID</SubscriptionArn>
	         <TopicArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME</TopicArn>
	        </member>
	      </Subscriptions>
	      <NextToken>NP+BAwEBCU5leHRUb2tlbgH/ggABAgEGT2Zmc2V0AQQAAQ1Vbml4VGltZXN0YW1wAQQAAAAG/4IB/8gA</NextToken>
	  </ListSubscriptionsByTopicResult>
	  <ResponseMetadata>
	    <RequestId>MOCK_REQUEST_ID</RequestId>
	  </ResponseMetadata>
     </ListSubscriptionsByTopicResponse>
	`)
}

func (m *mockListSubscriptionsByTopic) TestInvalidNextToken() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.WithQuery(m.c, "TopicArn", "MOCK_TOPIC_ARN")
	m.WithQuery(m.c, "NextToken", "MOCK_NEXT_TOKEN")
	mockMod := mockModules{
		SNSInterface: &sns.SNS{},
	}
	sns.ReplaceGlobal(mockMod)
	ListSubscriptionsByTopic(m.c)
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
