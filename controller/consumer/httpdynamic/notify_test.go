package httpdynamic

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/controller/consumer"
	"SimpleNotificationService/modules/msgqueue"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"errors"
	"fmt"
	h "net/http"

	"github.com/stretchr/testify/mock"
)

func (m *mockHTTPDynamic) TestNotifyWithNotificationType() {
	// setup mock function
	httpDynamic := &HTTPDynamic{}
	mOps := &mockOps{}
	mOps.On("SendRequest", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]byte(""), nil, 200, nil)
	sendRequest = mOps.SendRequest
	storage.Replace(storage.Provider{
		Op: mOps,
	})

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.NotificationType,
			MsgAttrsStr: "{\"_endpoints\": [\"http://asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{
		ProjectID:  "MOCK_PROJECT_ID",
		Name:       "MOCK_NAME",
		PrivateKey: _privPEM,
	})
	c.SetTarget(_mockSubscriptionArn)
	c.Set(_mockSubscriptionArn, &common.SubscriptionInfo{ID: _mockSubscriptionID})
	err := httpDynamic.Notify(c)

	m.Nil(err)
}

func (m *mockHTTPDynamic) TestNotifyWithConfirmationType() {
	// setup mock function
	httpDynamic := &HTTPDynamic{}
	mOps := &mockOps{}
	mOps.On("SendRequest", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]byte(""), nil, 200, nil)
	sendRequest = mOps.SendRequest
	mMods := &mockModules{
		SNSInterface: &sns.SNS{},
	}
	mMods.On("ConfirmSubscription", mock.Anything).Return(&sns.ConfirmSubscriptionOutput{
		SubscriptionID: _mockSubscriptionID,
	}, nil)
	sns.ReplaceGlobal(mMods)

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
	err := httpDynamic.Notify(c)

	m.Nil(err)
}

func (m *mockHTTPDynamic) TestNotifyWithInvalidType() {
	// setup mock function
	httpDynamic := &HTTPDynamic{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: "",
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}

	err := httpDynamic.Notify(c)

	m.Equal("invalid message type", err.Error())
}

func (m *mockHTTPDynamic) TestIsEmailSuccess() {
	httpDynamic := &HTTPDynamic{}

	b := httpDynamic.checkEndpoint("http://asus.com")
	m.Equal(true, b)
}

func (m *mockHTTPDynamic) TestMakeNotificationBody() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: _mockMessageType,
		},
		RawBody: []byte(_mockRawBody),
	}
	httpDynamic := &HTTPDynamic{}
	body, err := httpDynamic.makeNotificationBody(c, _mockTopicArn, _mockSubscriptionArn, _privPEM)

	m.Nil(err)
	m.Equal(_mockMessageType, body.Type)
	m.Equal(_mockMessageID, body.MessageID)
	m.Equal(_mockTopicArn, body.TopicArn)
	m.Equal(_mockRawBody, body.Message)
	m.Equal(_snsSignatureVersion, body.SignatureVersion)
	m.Equal(consumer.SigningCertURL(c), body.SigningCertURL)
	m.Equal(consumer.UnsubscribeURL(c, _mockSubscriptionArn), body.UnsubscribeURL)
}

func (m *mockHTTPDynamic) TestSendWithCodeAndError() {
	httpDynamic := &HTTPDynamic{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: "MOCK_MESSAGE_ID",
		},
	}
	sendRequest = func(method, url string, headers map[string]string, body interface{}) ([]byte, h.Header, int, error) {
		return []byte{}, nil, 199, nil
	}
	httpDynamic.send(c, "MOCK_ENDPOINT", "MOCK_TOPIC_ARN", "MOCK_SUBSCRIPTION_ARN", "")

	sendRequest = func(method, url string, headers map[string]string, body interface{}) ([]byte, h.Header, int, error) {
		return []byte{}, nil, 300, nil
	}
	httpDynamic.send(c, "MOCK_ENDPOINT", "MOCK_TOPIC_ARN", "MOCK_SUBSCRIPTION_ARN", "")

	sendRequest = func(method, url string, headers map[string]string, body interface{}) ([]byte, h.Header, int, error) {
		return []byte{}, nil, 200, errors.New("eee")
	}
	httpDynamic.send(c, "MOCK_ENDPOINT", "MOCK_TOPIC_ARN", "MOCK_SUBSCRIPTION_ARN", "")
}
