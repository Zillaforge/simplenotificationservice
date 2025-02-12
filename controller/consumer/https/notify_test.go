package https

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/msgqueue"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage/common"
	"errors"
	"fmt"
	h "net/http"
	"regexp"

	"github.com/stretchr/testify/mock"
)

func (m *mockHTTPs) TestCheckHeaders() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   "MOCK_MESSAGE_ID",
			MessageType: msgOP.NotificationType,
		},
	}
	https := &HTTPS{}
	hdrs := https.headers(c, "MOCK_TOPIC_ARN", "MOCK_SUBSCRIPTION_ARN")
	m.Equal("MOCK_MESSAGE_ID", hdrs["x-amz-sns-message-id"])
	m.Equal("MOCK_TOPIC_ARN", hdrs["x-amz-sns-topic-arn"])
	m.Equal("MOCK_SUBSCRIPTION_ARN", hdrs["x-amz-sns-subscription-arn"])
	m.Equal("Notification", hdrs["x-amz-sns-message-type"])
}

func (m *mockHTTPs) TestNotifyWithConfirmationType() {
	// setup mock function
	https := &HTTPS{}
	mOps := &mockHTTPsOps{}
	mOps.On("SendRequest", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]byte(""), nil, 200, nil)
	sendRequest = mOps.SendRequest

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{
		PrivateKey: _privPEM,
	})
	c.SetTarget(_mockSubscriptionArn)
	c.Set(_mockSubscriptionArn, &common.SubscriptionInfo{ID: _mockSubscriptionID})
	err := https.Notify(c)

	m.Nil(err)
}

func (m *mockHTTPs) TestConfirmationWithGetTopicFailed() {
	// setup mock function
	https := &HTTPS{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := https.confirmation(c)

	m.Equal(fmt.Sprintf(cnt.SubscriptionNotFoundErr, c.GetTarget()), err.Error())
}

func (m *mockHTTPs) TestConfirmationWithGetTopicNotFound() {
	// setup mock function
	https := &HTTPS{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			TopicID:     _mockTopicID,
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
		},
		RawBody: []byte(_mockRawBody),
	}
	err := https.confirmation(c)

	m.Equal(fmt.Sprintf(cnt.TopicNotFoundErr, c.Header.TopicID), err.Error())
}

func (m *mockHTTPs) TestConfirmationWithSubscriptionNotFound() {
	// setup mock function
	https := &HTTPS{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			TopicID:     _mockTopicID,
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := https.confirmation(c)

	m.Equal(fmt.Sprintf(cnt.SubscriptionNotFoundErr, c.GetTarget()), err.Error())
}

func (m *mockHTTPs) TestNotifyWithNotificationType() {
	// setup mock function
	https := &HTTPS{}
	mOps := &mockHTTPsOps{}
	mOps.On("SendRequest", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]byte(""), nil, 200, nil)
	sendRequest = mOps.SendRequest

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.NotificationType,
			MsgAttrsStr: "{}",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{
		PrivateKey: _privPEM,
	})
	c.SetTarget(_mockSubscriptionArn)
	c.Set(_mockSubscriptionArn, &common.SubscriptionInfo{ID: _mockSubscriptionID})
	err := https.Notify(c)

	m.Nil(err)
}

func (m *mockHTTPs) TestNotificationWithGetTopicFailed() {
	// setup mock function
	https := &HTTPS{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
		},
		RawBody: []byte(_mockRawBody),
	}
	err := https.notification(c)

	m.Equal(fmt.Sprintf(cnt.TopicNotFoundErr, c.Header.TopicID), err.Error())
}

func (m *mockHTTPs) TestNotificationWithGetTopicNotFound() {
	// setup mock function
	https := &HTTPS{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			TopicID:     _mockTopicID,
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
		},
		RawBody: []byte(_mockRawBody),
	}
	err := https.notification(c)

	m.Equal(fmt.Sprintf(cnt.TopicNotFoundErr, c.Header.TopicID), err.Error())
}

func (m *mockHTTPs) TestnotificationWithSubscriptionNotFound() {
	// setup mock function
	https := &HTTPS{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			TopicID:     _mockTopicID,
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := https.notification(c)

	m.Equal(fmt.Sprintf(cnt.SubscriptionNotFoundErr, c.GetTarget()), err.Error())
}

func (m *mockHTTPs) TestMakeConfirmationBody() {
	https := &HTTPS{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			TopicID:     "25530904-5af0-4e39-97af-3aa80d477caf",
			MessageID:   "MOCK_MESSAGE_ID",
			MessageType: msgOP.ConfirmationType,
		},
	}
	b, err := https.makeConfirmationBody(c, "MOCK_TOKEN", "MOCK_TOPIC_ARN", _privPEM)
	m.NoError(err)
	m.Equal("SubscriptionConfirmation", b.Type)
	m.Equal("MOCK_MESSAGE_ID", b.MessageID)
	m.Equal("MOCK_TOKEN", b.Token)
	m.Equal("MOCK_TOPIC_ARN", b.TopicArn)
	m.Equal(`You have chosen to subscribe to the topic MOCK_TOPIC_ARN.
To confirm the subscription, visit the SubscribeURL included in this message.`,
		b.Message)
	m.Equal(_snsSignatureVersion, b.SignatureVersion)
	m.Regexp(
		regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\+[0-9]{2}:[0-9]{2}$`),
		b.Timestamp)
	m.NotEmpty(b.Signature)
	m.Equal(
		"MOCK_HOST_DOMAIN_NAME/?Action=ConfirmSubscription&TopicArn=MOCK_TOPIC_ARN&Token=MOCK_TOKEN",
		b.SubscribeURL)
	m.Equal(
		"MOCK_HOST_DOMAIN_NAME/SimpleNotificationService-255309045af04e3997af3aa80d477caf.pem",
		b.SigningCertURL)
}

func (m *mockHTTPs) TestMakeConfirmationBodySignatureFail() {
	https := &HTTPS{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: "MOCK_MESSAGE_ID",
		},
	}
	b, err := https.makeConfirmationBody(c, "MOCK_TOKEN", "MOCK_TOPIC_ARN", "MOCK_PRIVATE_KEY")
	m.EqualError(err, "signature message fail")
	m.Nil(b)
}

func (m *mockHTTPs) TestSendWithCodeAndError() {
	https := &HTTPS{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: "MOCK_MESSAGE_ID",
		},
	}
	sendRequest = func(method, url string, headers map[string]string, body interface{}) ([]byte, h.Header, int, error) {
		return []byte{}, nil, 199, nil
	}
	https.send(c, "MOCK_ENDPOINT", "MOCK_TOPIC_ARN", "MOCK_SUBSCRIPTION_ARN", "")

	sendRequest = func(method, url string, headers map[string]string, body interface{}) ([]byte, h.Header, int, error) {
		return []byte{}, nil, 300, nil
	}
	https.send(c, "MOCK_ENDPOINT", "MOCK_TOPIC_ARN", "MOCK_SUBSCRIPTION_ARN", "")

	sendRequest = func(method, url string, headers map[string]string, body interface{}) ([]byte, h.Header, int, error) {
		return []byte{}, nil, 200, errors.New("eee")
	}
	https.send(c, "MOCK_ENDPOINT", "MOCK_TOPIC_ARN", "MOCK_SUBSCRIPTION_ARN", "")
}

func (m *mockHTTPs) TestNonMessageStructureMessage() {
	https := &HTTPS{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: "MOCK_MESSAGE_ID",
		},
		RawBody: []byte("MOCK_MESSAGE_BODY"),
	}
	b, e := https.getMessageBody(c)
	m.Nil(e)
	m.Equal("MOCK_MESSAGE_BODY", b)
}

func (m *mockHTTPs) TestMessageStructureHttpsMessage() {
	https := &HTTPS{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:        "MOCK_MESSAGE_ID",
			MessageStructure: "json",
		},
		RawBody: []byte("{\"default\":\"MOCK_DEFAULT_MESSAGE\", \"https\":\"MOCK_HTTPS_MESSAGE\"}"),
	}
	b, e := https.getMessageBody(c)
	m.Nil(e)
	m.Equal("MOCK_HTTPS_MESSAGE", b)
}

func (m *mockHTTPs) TestMessageStructureDefaultMessage() {
	https := &HTTPS{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:        "MOCK_MESSAGE_ID",
			MessageStructure: "json",
		},
		RawBody: []byte("{\"default\":\"MOCK_DEFAULT_MESSAGE\"}"),
	}
	b, e := https.getMessageBody(c)
	m.Nil(e)
	m.Equal("MOCK_DEFAULT_MESSAGE", b)
}

func (m *mockHTTPs) TestMessageStructureType() {
	https := &HTTPS{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:        "MOCK_MESSAGE_ID",
			MessageStructure: "MOCK_TYPO_VALUE",
		},
		RawBody: []byte("MOCK_MESSAGE"),
	}
	b, e := https.getMessageBody(c)
	m.Nil(e)
	m.Equal("MOCK_MESSAGE", b)
}

func (m *mockHTTPs) TestMessageStructureUnJSON() {
	https := &HTTPS{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:        "MOCK_MESSAGE_ID",
			MessageStructure: "json",
		},
		RawBody: []byte("MOCK_MESSAGE"),
	}
	b, e := https.getMessageBody(c)
	m.Error(e)
	m.Equal("", b)
}
