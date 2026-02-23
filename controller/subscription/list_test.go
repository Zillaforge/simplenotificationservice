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

type mockListSubscriptions struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestListSubscriptionsSuite(t *testing.T) {
	s := &mockListSubscriptions{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockListSubscriptions) SetupTest() {
	listSubscriptionInitArnInfo()
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
}

func listSubscriptionInitArnInfo() {
	mviper.Set("simple_notification_service.arn.prefix", "arn")
	mviper.Set("simple_notification_service.arn.partition", "aws")
	mviper.Set("simple_notification_service.arn.region", "default")
	arn.Init("arn", "aws", "sns", "default")
}

// ListSubscriptions ...
func (mo mockModules) ListSubscriptions(input *sns.ListSubscriptionsInput) (output *sns.ListSubscriptionsOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.ListSubscriptionsOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.ListSubscriptionsOutput), args.Get(1).(error)
	}
}
func (m *mockListSubscriptions) TestNextTokenIncorrect() {
	m.WithQuery(m.c, "NextToken", "MOCK_NEXT_TOKEN")
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	ListSubscriptions(m.c)
	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    	<Error>
        	<Type>Sender</Type>
        	<Code>InvalidParameter</Code>
        	<Message>Invalid parameter: NextToken</Message>
    	</Error>
    	<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>
	`)
}

func (m *mockListSubscriptions) TestNoSubscription() {
	// set requestID
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	// set module output
	mockMod := mockModules{}
	mockMod.On("ListSubscriptions", mock.Anything).Return(&sns.ListSubscriptionsOutput{}, nil)
	// replace module
	sns.ReplaceGlobal(mockMod)
	// call controller
	ListSubscriptions(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListSubscriptionsResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
      <ListSubscriptionsResult>
	    <Subscriptions></Subscriptions>
	  </ListSubscriptionsResult>
	  <ResponseMetadata>
	    <RequestId>MOCK_REQUEST_ID</RequestId>
	  </ResponseMetadata>
	</ListSubscriptionsResponse>
	`)
}

func (m *mockListSubscriptions) TestNextTokenOutputFormat() {
	// set requestID
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	// set module output
	mockMod := mockModules{}
	mockMod.On("ListSubscriptions", mock.Anything).Return(&sns.ListSubscriptionsOutput{
		NextToken: "MOCK_NEXT_TOKEN",
	}, nil)
	// replace module
	sns.ReplaceGlobal(mockMod)
	// call controller
	ListSubscriptions(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListSubscriptionsResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
  		<ListSubscriptionsResult>
			<Subscriptions></Subscriptions>
			<NextToken>MOCK_NEXT_TOKEN</NextToken>
  		</ListSubscriptionsResult>
  		<ResponseMetadata>
    		<RequestId>MOCK_REQUEST_ID</RequestId>
  		</ResponseMetadata>
	</ListSubscriptionsResponse>
	`)
}

func (m *mockListSubscriptions) TestPendingConfirm() {
	// set requestID
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	// set module output
	listSubscriptionsOutput := &sns.ListSubscriptionsOutput{}
	listSubscriptionsOutput.Member = append(listSubscriptionsOutput.Member, sns.TopicJoinSubscriptions{
		ID:        "MOCK_TOPIC_ID",
		TopicName: "MOCK_TOPIC_NAME",
		ProjectID: "MOCK_PROJECT_ID",
		Protocol:  "MOCK_PROTOCOL",
		Endpoint:  "MOCK_ENDPOINT",
		Pending:   true,
		Creator:   "MOCK_CREATOR",
	})
	mockMod := mockModules{}
	mockMod.On("ListSubscriptions", mock.Anything).Return(listSubscriptionsOutput, nil)
	// replace module
	sns.ReplaceGlobal(mockMod)
	// call controller
	ListSubscriptions(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListSubscriptionsResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
  		<ListSubscriptionsResult>
			<Subscriptions>
				<member>
				  <Endpoint>MOCK_ENDPOINT</Endpoint>
				  <Owner>MOCK_CREATOR</Owner>
				  <Protocol>MOCK_PROTOCOL</Protocol>
				  <SubscriptionArn>PendingConfirmation</SubscriptionArn>
				  <TopicArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME</TopicArn>
				</member>
			</Subscriptions>
  		</ListSubscriptionsResult>
  		<ResponseMetadata>
    		<RequestId>MOCK_REQUEST_ID</RequestId>
  		</ResponseMetadata>
	</ListSubscriptionsResponse>
	`)
}

func (m *mockListSubscriptions) TestDeleted() {
	// set requestID
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	// set module output
	listSubscriptionsOutput := &sns.ListSubscriptionsOutput{}
	listSubscriptionsOutput.Member = append(listSubscriptionsOutput.Member, sns.TopicJoinSubscriptions{
		ID:        "MOCK_TOPIC_ID",
		TopicName: "MOCK_TOPIC_NAME",
		ProjectID: "MOCK_PROJECT_ID",
		Protocol:  "MOCK_PROTOCOL",
		Endpoint:  "MOCK_ENDPOINT",
		Deleted:   true,
		Creator:   "MOCK_CREATOR",
	})
	mockMod := mockModules{}
	mockMod.On("ListSubscriptions", mock.Anything).Return(listSubscriptionsOutput, nil)
	// replace module
	sns.ReplaceGlobal(mockMod)
	// call controller
	ListSubscriptions(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListSubscriptionsResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
  		<ListSubscriptionsResult>
			<Subscriptions>
				<member>
				  <Endpoint>MOCK_ENDPOINT</Endpoint>
				  <Owner>MOCK_CREATOR</Owner>
				  <Protocol>MOCK_PROTOCOL</Protocol>
				  <SubscriptionArn>Deleted</SubscriptionArn>
				  <TopicArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME</TopicArn>
				</member>
			</Subscriptions>
  		</ListSubscriptionsResult>
  		<ResponseMetadata>
    		<RequestId>MOCK_REQUEST_ID</RequestId>
  		</ResponseMetadata>
	</ListSubscriptionsResponse>
	`)
}

func (m *mockListSubscriptions) TestConfirm() {
	// set requestID
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	// set module output
	listSubscriptionsOutput := &sns.ListSubscriptionsOutput{}
	listSubscriptionsOutput.Member = append(listSubscriptionsOutput.Member, sns.TopicJoinSubscriptions{
		ID:             "MOCK_TOPIC_ID",
		TopicName:      "MOCK_TOPIC_NAME",
		ProjectID:      "MOCK_PROJECT_ID",
		SubscriptionID: "MOCK_SUBSCRIPTION_ID",
		Protocol:       "MOCK_PROTOCOL",
		Endpoint:       "MOCK_ENDPOINT",
		Confirmed:      true,
		Creator:        "MOCK_CREATOR",
	})
	mockMod := mockModules{}
	mockMod.On("ListSubscriptions", mock.Anything).Return(listSubscriptionsOutput, nil)
	// replace module
	sns.ReplaceGlobal(mockMod)
	// call controller
	ListSubscriptions(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListSubscriptionsResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
  		<ListSubscriptionsResult>
			<Subscriptions>
				<member>
				  <Endpoint>MOCK_ENDPOINT</Endpoint>
				  <Owner>MOCK_CREATOR</Owner>
				  <Protocol>MOCK_PROTOCOL</Protocol>
				  <SubscriptionArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID</SubscriptionArn>
				  <TopicArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME</TopicArn>
				</member>
			</Subscriptions>
  		</ListSubscriptionsResult>
  		<ResponseMetadata>
    		<RequestId>MOCK_REQUEST_ID</RequestId>
  		</ResponseMetadata>
	</ListSubscriptionsResponse>
	`)
}

func (m *mockListSubscriptions) TestSuccess() {
	// set requestID
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	// set projectID、userID
	m.c.Set(cnt.CtxProjectID, "MOCK_PROJECT_ID")
	m.c.Set(cnt.CtxUserID, "MOCK_USER_ID")
	// set module output
	listSubscriptionsOutput := &sns.ListSubscriptionsOutput{}
	listSubscriptionsOutput.Member = []sns.TopicJoinSubscriptions{
		{
			ID:             "MOCK_TOPIC_ID",
			TopicName:      "MOCK_TOPIC_NAME",
			ProjectID:      "MOCK_PROJECT_ID",
			SubscriptionID: "MOCK_SUBSCRIPTION_ID",
			Protocol:       "MOCK_PROTOCOL",
			Endpoint:       "MOCK_ENDPOINT",
			Confirmed:      true,
			Creator:        "MOCK_CREATOR",
		},
		{
			ID:             "MOCK_TOPIC_ID2",
			TopicName:      "MOCK_TOPIC_NAME2",
			ProjectID:      "MOCK_PROJECT_ID",
			SubscriptionID: "MOCK_SUBSCRIPTION_ID2",
			Protocol:       "MOCK_PROTOCOL",
			Endpoint:       "MOCK_ENDPOINT",
			Pending:        true,
			Creator:        "MOCK_CREATOR",
		},
		{
			ID:             "MOCK_TOPIC_ID3",
			TopicName:      "MOCK_TOPIC_NAME3",
			ProjectID:      "MOCK_PROJECT_ID",
			SubscriptionID: "MOCK_SUBSCRIPTION_ID3",
			Protocol:       "MOCK_PROTOCOL",
			Endpoint:       "MOCK_ENDPOINT",
			Deleted:        true,
			Creator:        "MOCK_CREATOR",
		},
	}
	inputbase := sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: "MOCK_PROJECT_ID", UserID: "MOCK_USER_ID", RequestID: "MOCK_REQUEST_ID"}}
	mockMod := mockModules{}
	mockMod.On("ListSubscriptions", &sns.ListSubscriptionsInput{InputBase: inputbase}).Return(listSubscriptionsOutput, nil)
	// replace module
	sns.ReplaceGlobal(mockMod)
	// call controller
	ListSubscriptions(m.c)
	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ListSubscriptionsResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
  		<ListSubscriptionsResult>
			<Subscriptions>
				<member>
				  <Endpoint>MOCK_ENDPOINT</Endpoint>
				  <Owner>MOCK_CREATOR</Owner>
				  <Protocol>MOCK_PROTOCOL</Protocol>
				  <SubscriptionArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID</SubscriptionArn>
				  <TopicArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME</TopicArn>
				</member>
				<member>
				  <Endpoint>MOCK_ENDPOINT</Endpoint>
				  <Owner>MOCK_CREATOR</Owner>
				  <Protocol>MOCK_PROTOCOL</Protocol>
				  <SubscriptionArn>PendingConfirmation</SubscriptionArn>
				  <TopicArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME2</TopicArn>
				</member>
				<member>
				  <Endpoint>MOCK_ENDPOINT</Endpoint>
				  <Owner>MOCK_CREATOR</Owner>
				  <Protocol>MOCK_PROTOCOL</Protocol>
				  <SubscriptionArn>Deleted</SubscriptionArn>
				  <TopicArn>arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME3</TopicArn>
				</member>
			</Subscriptions>
  		</ListSubscriptionsResult>
  		<ResponseMetadata>
    		<RequestId>MOCK_REQUEST_ID</RequestId>
  		</ResponseMetadata>
	</ListSubscriptionsResponse>
	`)
}

func (m *mockListSubscriptions) TestListSubscriptionsModuleError() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	mockMod := mockModules{}
	mockMod.On("ListSubscriptions", mock.Anything).Return(nil, errors.New("Module Occur Error"))
	// replace module
	sns.ReplaceGlobal(mockMod)
	ListSubscriptions(m.c)
	m.Equal(http.StatusInternalServerError, m.w.Result().StatusCode)
	m.XMLAssertf(m.w.Body.String(), `
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
    	<Error>
        	<Type>Sender</Type>
        	<Code>Internal Server Error</Code>
        	<Message>Module Occur Error</Message>
    	</Error>
    	<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>
	`)
}
