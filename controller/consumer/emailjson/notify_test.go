package emailjson

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/controller/consumer"
	"SimpleNotificationService/modules/msgqueue"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage/common"
	"fmt"

	"github.com/stretchr/testify/mock"
)

func (m *mockEmailJSON) TestNotifyWithNotificationType() {
	// setup mock function
	emailJSON := &EmailJSON{}

	mOps := &mockOps{}
	mOps.On("Send", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	emailJSON.SmtpInfo = mOps

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.NotificationType,
		},
		RawBody: []byte(_mockJsonRawBody),
	}
	c.SetTarget(_mockSubscriptionID)
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{
		ProjectID:  "MOCK_PROJECT_ID",
		Name:       "MOCK_NAME",
		PrivateKey: _privPEM,
	})
	c.Set(_mockSubscriptionID, &common.SubscriptionInfo{})
	err := emailJSON.Notify(c)

	m.Nil(err)
}

func (m *mockEmailJSON) TestNotifyWithConfirmationType() {
	// setup mock function
	emailJSON := &EmailJSON{}

	mOps := &mockOps{}
	mOps.On("Send", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	emailJSON.SmtpInfo = mOps

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
		},
		RawBody: []byte(_mockJsonRawBody),
	}
	c.SetTarget(_mockSubscriptionID)
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{
		ProjectID:  "MOCK_PROJECT_ID",
		Name:       "MOCK_NAME",
		PrivateKey: _privPEM,
	})
	c.Set(_mockSubscriptionID, &common.SubscriptionInfo{})
	err := emailJSON.Notify(c)

	m.Nil(err)
}

func (m *mockEmailJSON) TestMakeConfirmationHeaders() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: _mockMessageID,
		},
	}
	emailJSON := EmailJSON{}
	headers := emailJSON.makeConfirmationHeaders(c)

	m.Contains(headers, "MIME-Version: 1.0", "Content-Type: text/html; charset=\"UTF-8\"", "date", "x-amz-sns-message-id: MOCK_MESSAGE_ID")
}

func (m *mockEmailJSON) TestMakeNotificationBody() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:    _mockMessageID,
			MessageType:  _mockMessageType,
			EmailSubject: _mockEmailSubject,
		},
		RawBody: []byte(_mockRawBody),
	}
	emailJSON := EmailJSON{}
	body, err := emailJSON.makeNotificationBody(c, _mockTopicArn, _mockSubscriptionArn, _privPEM)

	m.Nil(err)
	m.Equal(_mockMessageType, body.Type)
	m.Equal(_mockMessageID, body.MessageID)
	m.Equal(_mockTopicArn, body.TopicArn)
	m.Equal(_mockEmailSubject, body.Subject)
	m.Equal(_mockRawBody, body.Message)
	m.Equal(_snsSignatureVersion, body.SignatureVersion)
	m.Equal(consumer.SigningCertURL(c), body.SigningCertURL)
	m.Equal(consumer.UnsubscribeURL(c, _mockSubscriptionArn), body.UnsubscribeURL)
}

func (m *mockEmailJSON) TestMakeNotificationHeaders() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: _mockMessageID,
		},
	}
	emailJSON := EmailJSON{}
	headers := emailJSON.makeNotificationHeaders(c, _mockSubscriptionArn)

	m.Contains(headers, "MIME-Version: 1.0", "Content-Type: text/html; charset=\"UTF-8\"", "date", "x-amz-sns-message-id: MOCK_MESSAGE_ID", "x-amz-sns-subscription-arn: MOCK_EMAIL_SUBSCRIPTION_ARN")
}
