package email

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/msgqueue"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage/common"
	"fmt"

	"github.com/stretchr/testify/mock"
)

func (m *mockEmail) TestMakeConfirmationBody() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: "MOCK_MESSAGE_ID",
		},
	}
	email := Email{}
	body := email.makeConfirmationBody(c, _mockToken, _mockTopicArn)

	m.Equal(fmt.Sprintf("<html>\n\t<body>\n\t\t<p>You have chosen to subscribe to the topic: \n\t\t<br /><b>%s</b></p>\n\t\t<p>To confirm this subscription, click or visit the link below (If this was in error no action is necessary): \n\t\t<br /><a href=\"%s/?Action=ConfirmSubscription&TopicArn=%s&Token=%s\">Confirm subscription</a></p>\n\t\t<p><small>Please do not reply directly to this email. If you wish to remove yourself from receiving all future SNS subscription confirmation requests please send an email to <a href=\"mailto:%s\">sns-opt-out</a></small></p>\n\t</body>\n</html>\n", _mockTopicArn, _mockHostDomainName, _mockTopicArn, _mockToken, _mockOptOutMail), body)
}

func (m *mockEmail) TestMakeConfirmationHeaders() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: "MOCK_MESSAGE_ID",
		},
	}
	email := Email{}
	headers := email.makeConfirmationHeaders(c)

	m.Contains(headers, "MIME-Version: 1.0", "Content-Type: text/html; charset=\"UTF-8\"", "date", "x-amz-sns-message-id: MOCK_MESSAGE_ID")
}

func (m *mockEmail) TestMakeNotificationBody() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: "MOCK_MESSAGE_ID",
		},
		RawBody: []byte("MOCK_RAW_BODY"),
	}
	email := Email{}
	body, err := email.makeNotificationBody(c, _mockSubscriptionArn)

	m.Nil(err)
	m.Equal(fmt.Sprintf("MOCK_RAW_BODY\r\n\r\n--\r\nIf you wish to stop receiving notifications from this topic, please click or visit the link below to unsubscribe:\r\n%s\r\n\r\nPlease do not reply directly to this email. If you have any questions or comments regarding this email, please contact us at %s", _mockUnsubscribeURL, _mockSupportURL), body)
}

func (m *mockEmail) TestMakeNotificationHeaders() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: "MOCK_MESSAGE_ID",
		},
	}
	email := Email{}
	headers := email.makeNotificationHeaders(c, _mockSubscriptionArn)

	m.Contains(headers, "MIME-Version: 1.0", "Content-Type: text/html; charset=\"UTF-8\"", "date", "x-amz-sns-message-id: MOCK_MESSAGE_ID", "x-amz-sns-subscription-arn: MOCK_EMAIL_SUBSCRIPTION_ARN")
}

func (m *mockEmail) TestNotifyWithNotificationType() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   "MOCK_MESSAGE_ID",
			MessageType: msgOP.NotificationType,
		},
	}
	mOps := &mockOps{}
	mOps.On("Send", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	email := Email{}
	email.SmtpInfo = mOps

	c.SetTarget(_mockSubscriptionID)
	c.Set(_mockSubscriptionID, &common.SubscriptionInfo{})
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := email.Notify(c)

	m.Nil(err)
}

func (m *mockEmail) TestTopicNotFoundWithNotificationType() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   "MOCK_MESSAGE_ID",
			MessageType: msgOP.NotificationType,
		},
	}
	email := Email{}
	err := email.Notify(c)

	m.Equal(fmt.Sprintf(cnt.TopicNotFoundErr, c.Header.TopicID), err.Error())
}

func (m *mockEmail) TestSubscriptionNotFoundWithNotificationType() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   "MOCK_MESSAGE_ID",
			MessageType: msgOP.NotificationType,
		},
	}
	email := Email{}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := email.Notify(c)

	m.Equal(fmt.Sprintf(cnt.SubscriptionNotFoundErr, c.GetTarget()), err.Error())
}

func (m *mockEmail) TestNotifyWithConfirmationType() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   "MOCK_MESSAGE_ID",
			MessageType: msgOP.ConfirmationType,
		},
	}
	mOps := &mockOps{}
	mOps.On("Send", mock.Anything, mock.Anything, mock.Anything).Return(nil)

	email := Email{}
	email.SmtpInfo = mOps

	c.SetTarget(_mockSubscriptionID)
	c.Set(_mockSubscriptionID, &common.SubscriptionInfo{})
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := email.Notify(c)

	m.Nil(err)
}

func (m *mockEmail) TestNotifyWithInvalidType() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: "MOCK_MESSAGE_ID",
		},
	}
	email := Email{}
	err := email.Notify(c)

	m.Equal("invalid message type", err.Error())
}
