package consumer

import (
	"SimpleNotificationService/authentication"
	authComm "SimpleNotificationService/authentication/common"
	smtpMod "SimpleNotificationService/modules/smtp"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/storage/common"
	"fmt"

	"github.com/stretchr/testify/mock"
)

const (
	_mockHostDomainName      = "MOCK_HOST_DOMAIN_NAME"
	_mockMessageID           = "MOCK_MESSAGE_ID"
	_mockMessageType         = "MOCK_MESSAGE_TYPE"
	_mockToken               = "MOCK_TOKEN"
	_mockTopicArn            = "MOCK_TOPIC_ARN"
	_mockSubscriptionArn     = "MOCK_SUBSCRIPTION_ARN"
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

	_privPEM = `-----BEGIN RSA PRIVATE KEY-----
MIIEogIBAAKCAQEA+JwZnn48E8AHZQrrOTIWod4JZNk6yCAuzPCcnyt6+VKvY2vo
YiF7fbcjkFeYCTutKTx2SwiBX8GVL6jZxem9d8yHPDF3UFQ30Dk/xQ77y0jGqgJL
ivaMrL5eEJ80wibywgyjLAkMvguBzcwnI4OqJYCApYzQWzn7bpyefKDzE1WZP6CZ
5xs6Ah71npua7TQc9JIjUoOZyPlAhN3dNbhyWUDyO6tOnW8qvOlMfHCHDxLmOiia
RKHhh2XhfyXCyXKNGp68uT14l3VOTNipar0G3CFPHU3uqk0jzOYZACNB6gLJuB3y
9pdhnBNfgwS93iu6o46uKExexVSfjtxWfmDu8wIDAQABAoIBAFEBO+/Cnfypcz9f
IWnPgkRXvqPXjCmtItKwC7hpSHZ4lKFGhb+DvWMnCzV69RT9Ftz60Gh+avkycFPJ
Jrwv/wZL5DyeuYu5BT6ZiMfCrBR+sAyxFsA+uXOHy8qKtXwViL/lsj0k7bv2r+LI
hHAz9HqntkM68KDo8Z4G9jURlGJVu2PXw+XtyFn92N4S+3l28gwAXAAcvRXBFss5
/cHunnsIhnOiqv5oZr+fZV2oqU0JddHgIV+c5SHKFz+tdGLvts/8fEai3JWMeuV3
8RueK3YSdoaZAJCMTsW5QjD4zghaBj53jERGrJuxiJETLE7LKgIJrGGMYqm3+N4R
/706sKECgYEA/XnpSuxSeB2esBlv+br/Z3DpjrF8YgvF+4Q1hCwIYjBLihJFdnDP
KyRXfDhs2uYzHSuoSU7ex+hVPE3fjhZ6Sz0MsSwe10/7RY8E/QkjLAfeVVKJgcz4
4c642GgWkI2z+w/7U+FDzXoTFPlHbeCVvrA+0tklXMFp+llfua/wsikCgYEA+xXI
3NRy/Ta9L62lIBmNgDn/O4y2BJ1bZmwi1VWX/EmUNhKCtHXC6zEDHayNgOKc86vc
hBTheD/c0awTKJYNdK0GpBodCGwf2ie/Bb96jVt3sYmOXh/OZ1MHus0AmLLW3kij
ZFF/NK1Hz43LcTLkf53QiPVTgZgua7AqX93f07sCgYAHTF5SQPGy8a9jBKh7uU2n
TdH7wNKDBDHEJy9fSeFH6noSVKpZWbAtXtOCCSHhP6WTHnGvAq1ZdjAWF2vrbGxD
BFP8Off9XRkwDIkpO/0eRG+7Zy/8Y8l6vvgFiyGzMdFP1kr3RFIudWhdPzw2RrQp
FGwKqCPyQsNpaO9fqlg02QKBgDij8WvfgREeCA95XIahPQpwCuOkGmtwE+5G9pSp
el+vOX/5LQMIjbAAnnNTOZiZhk5xto0VKMe3oFisOKYvM1nermDWgzYjLgxIaw8g
4sSAnb+vCC6zfhxQ3q2FEV1g+peqSzGWMNvxOwHXOs2ObX1cXG6I6Q2TBuXEF8sI
gjWBAoGAWiFe7fmF1dfL262NN/c+Pu+gQY+QG0WTakLOLnfypeRkcAJSr/rRtNiz
YXQCi1gaue3KxRE9NC1wFTy92frNh22z+osydYuIM95UYNzZwhxy0i9WRv+7gIdb
KvS8DOh3SryX882y5x2bVHPf8eIaxQuEpO1O2CJavvYh+f/EXxU=
-----END RSA PRIVATE KEY-----`
)

var (
	_mockSubscribeURL   = fmt.Sprintf("%s/?Action=ConfirmSubscription&TopicArn=%s&Token=%s", _mockHostDomainName, _mockTopicArn, _mockToken)
	_mockUnsubscribeURL = fmt.Sprintf("%s/Action=Unsubscribe&SubscriptionArn=%s", _mockHostDomainName, _mockSubscriptionArn)
)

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

func (m *mockOps) GetTopic(input *common.GetTopicInput) (output *common.GetTopicOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.GetTopicOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.GetTopicOutput), args.Get(1).(error)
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
