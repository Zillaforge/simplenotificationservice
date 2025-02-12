package emaildynamic

import (
	"SimpleNotificationService/authentication"
	authComm "SimpleNotificationService/authentication/common"
	smtpMod "SimpleNotificationService/modules/smtp"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/storage/common"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"pegasus-cloud.com/aes/toolkits/mviper"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

const (
	_mockHostDomainName      = "MOCK_HOST_DOMAIN_NAME"
	_mockMessageID           = "MOCK_MESSAGE_ID"
	_mockMessageType         = "MOCK_MESSAGE_TYPE"
	_mockToken               = "MOCK_TOKEN"
	_mockTopicArn            = "MOCK_TOPIC_ARN"
	_mockSubscriptionArn     = "MOCK_SUBSCRIPTION_ARN"
	_mockTopicID             = "MOCK_TOPIC_ID"
	_mockSubscriptionID      = "MOCK_SUBSCRIPTION_ID"
	_mockEmailSubject        = "MOCK_EMAIL_SUBJECT"
	_mockRawBody             = "MOCK_RAW_BODY"
	_mockJsonRawBody         = "{}"
	_mockJSONStructureBody   = "{\"default\":\"default\", \"https\":\"https\", \"email\":\"email\", \"email-json\": \"email-json\", \"https-dynamic\": \"https-dynamic\", \"email-dynamic\": \"email-dynamic\"}"
	_mockOptOutMail          = "MOCK_OPT_OUT_MAIL"
	_mockSupportURL          = "MOCK_SUPPORT_URL"
	_mockSenderMail          = "MOCK_SENDER_MAIL"
	_mockSenderDisplayName   = "MOCK_SENDER_DISPLAY_NAME"
	_mockSmtpHost            = "MOCK_SMTP_HOST"
	_mockSmtpUsername        = "MOCK_SMTP_USERNAME"
	_mockSmtpPassword        = "MOCK_SMTP_PASSWORD"
	_mockInternalServerError = "MOCK_INTERNAL_SERVER_ERROR"
)

type mockEmailDynamic struct {
	tests.BaseSuite
}

func TestEmailDynamicSuite(t *testing.T) {
	s := &mockEmailDynamic{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockEmailDynamic) SetupTest() {
	mviper.Set("simple_notification_service.arn.prefix", "MOCK_ARN_PREFIX")
	mviper.Set("simple_notification_service.arn.partition", "MOCK_ARN_PARTITION")
	mviper.Set("simple_notification_service.arn.region", "MOCK_ARN_REGION")
	mviper.Set("simple_notification_service.host_domain_name", _mockHostDomainName)

	mviper.Set("subscription.constants.sender_mail", _mockSenderMail)
	mviper.Set("subscription.constants.sender_display_name", _mockSenderDisplayName)
	mviper.Set("subscription.constants.publish_mail_subject", "MOCK_PUBLISH_MAIL_SUBJECT")
	mviper.Set("subscription.constants.confirm_mail_subject", "MOCK_CONFIRM_MAIL_SUBJECT")
	mviper.Set("subscription.constants.opt_out_mail", _mockOptOutMail)
	mviper.Set("subscription.constants.support_url", _mockSupportURL)
}

type mockModules struct {
	mock.Mock
	sns.SNSInterface
}

type mockOps struct {
	mock.Mock
	common.Operations
	authentication.Provider
	smtpMod.SmtpServerOps
}

func (m *mockOps) Send(toEmail string, subject string, headers string, body string) error {
	args := m.Called(body, toEmail, subject)
	switch {
	case args.Get(0) == nil:
		return nil
	default:
		return args.Get(0).(error)
	}
}

func (m mockOps) GetUser(input *authComm.GetUserInput) (output *authComm.GetUserOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*authComm.GetUserOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*authComm.GetUserOutput), args.Get(1).(error)
	}
}

func (m mockOps) ListMembershipsByProject(input *authComm.ListMembershipsByProjectInput) (output *authComm.ListMembershipsByProjectOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*authComm.ListMembershipsByProjectOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*authComm.ListMembershipsByProjectOutput), args.Get(1).(error)
	}
}

func (m mockModules) ConfirmSubscription(input *sns.ConfirmSubscriptionInput) (output *sns.ConfirmSubscriptionOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.ConfirmSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.ConfirmSubscriptionOutput), args.Get(1).(error)
	}
}
