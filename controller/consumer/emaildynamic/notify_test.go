package emaildynamic

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/msgqueue"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"fmt"

	"github.com/stretchr/testify/mock"
)

func (m *mockEmailDynamic) TestNotifyWithNotificationType() {
	// setup mock function
	emailDynamic := &EmailDynamic{}
	mOps := &mockOps{}
	mOps.On("Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	emailDynamic.SmtpInfo = mOps
	storage.Replace(storage.Provider{
		Op: mOps,
	})

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.NotificationType,
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := emailDynamic.Notify(c)

	m.Nil(err)
}

func (m *mockEmailDynamic) TestNotificationTypeWithGetTopicError() {
	// setup mock function
	emailDynamic := &EmailDynamic{}
	mOps := &mockOps{}
	emailDynamic.SmtpInfo = mOps
	storage.Replace(storage.Provider{
		Op: mOps,
	})

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.NotificationType,
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	err := emailDynamic.Notify(c)

	m.Equal(fmt.Sprintf(cnt.TopicNotFoundErr, c.Header.TopicID), err.Error())
}

func (m *mockEmailDynamic) TestNotificationTypeWithTopicNotFound() {
	// setup mock function
	emailDynamic := &EmailDynamic{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			TopicID:     _mockTopicID,
			MessageID:   _mockMessageID,
			MessageType: msgOP.NotificationType,
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	err := emailDynamic.Notify(c)

	m.Equal(fmt.Sprintf(cnt.TopicNotFoundErr, c.Header.TopicID), err.Error())
}

func (m *mockEmailDynamic) TestNotificationTypeWithMakeBodyError() {
	// setup mock function
	emailDynamic := &EmailDynamic{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:        _mockMessageID,
			MessageType:      msgOP.NotificationType,
			MsgAttrsStr:      "{\"_endpoints\": [\"aaa@asus.com\"]}",
			MessageStructure: "json",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := emailDynamic.Notify(c)

	m.Equal("make notification body failed", err.Error())
}

func (m *mockEmailDynamic) TestNotificationTypeWithUnmarshalMsgAttrsError() {
	// setup mock function
	emailDynamic := &EmailDynamic{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.NotificationType,
			MsgAttrsStr: "{_endpoints: [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := emailDynamic.Notify(c)

	m.Equal("marshal json failed", err.Error())
}

func (m *mockEmailDynamic) TestNotificationTypeWithInvalidEndpoint() {
	// setup mock function
	emailDynamic := &EmailDynamic{}
	mOps := &mockOps{}
	mOps.On("Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	emailDynamic.SmtpInfo = mOps

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.NotificationType,
			MsgAttrsStr: "{\"_endpoints\": [\"www.asus.com\",\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := emailDynamic.Notify(c)

	m.Nil(err)
}

func (m *mockEmailDynamic) TestNotificationTypeWithSendEmailError() {
	// setup mock function
	emailDynamic := &EmailDynamic{}
	mOps := &mockOps{}
	mOps.On("Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(fmt.Errorf(_mockInternalServerError))
	emailDynamic.SmtpInfo = mOps

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.NotificationType,
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := emailDynamic.Notify(c)

	m.Equal("send email failed", err.Error())
}

func (m *mockEmailDynamic) TestNotifyWithConfirmationType() {
	// setup mock function
	emailDynamic := &EmailDynamic{}
	mOps := &mockOps{}
	mOps.On("Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	emailDynamic.SmtpInfo = mOps

	// setup mock modules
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
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	c.SetTarget(_mockSubscriptionArn)
	c.Set(_mockSubscriptionArn, &common.SubscriptionInfo{ID: _mockSubscriptionID})
	err := emailDynamic.Notify(c)

	m.Nil(err)
}

func (m *mockEmailDynamic) TestConfirmationTypeWithGetTopicError() {
	// setup mock function
	emailDynamic := &EmailDynamic{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	err := emailDynamic.Notify(c)

	m.Equal(fmt.Sprintf(cnt.TopicNotFoundErr, c.Header.TopicID), err.Error())
}

func (m *mockEmailDynamic) TestConfirmationTypeWitTopicNotFound() {
	// setup mock function
	emailDynamic := &EmailDynamic{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			TopicID:     _mockTopicID,
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	err := emailDynamic.Notify(c)

	m.Equal(fmt.Sprintf(cnt.TopicNotFoundErr, c.Header.TopicID), err.Error())
}

func (m *mockEmailDynamic) TestConfirmationTypeWitSubscriptionNotExist() {
	// setup mock function
	emailDynamic := &EmailDynamic{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			TopicID:        _mockTopicID,
			SubscriptionID: _mockSubscriptionID,
			MessageID:      _mockMessageID,
			MessageType:    msgOP.ConfirmationType,
			MsgAttrsStr:    "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	err := emailDynamic.Notify(c)

	m.Equal(fmt.Sprintf(cnt.SubscriptionNotFoundErr, c.GetTarget()), err.Error())
}

func (m *mockEmailDynamic) TestConfirmationTypeWithConfirmSubscriptionError() {
	// setup mock function
	emailDynamic := &EmailDynamic{}
	mOps := &mockOps{}
	mOps.On("Send", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	emailDynamic.SmtpInfo = mOps
	storage.Replace(storage.Provider{
		Op: mOps,
	})

	// setup mock modules
	mMods := &mockModules{
		SNSInterface: &sns.SNS{},
	}
	mMods.On("ConfirmSubscription", mock.Anything).Return(nil, fmt.Errorf(_mockInternalServerError))
	sns.ReplaceGlobal(mMods)

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: msgOP.ConfirmationType,
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), &common.GetTopicOutput{})
	c.SetTarget(_mockSubscriptionArn)
	c.Set(_mockSubscriptionArn, &common.SubscriptionInfo{ID: _mockSubscriptionID})
	err := emailDynamic.Notify(c)

	m.Equal("confirm email-dynamic failed", err.Error())
}

func (m *mockEmailDynamic) TestNotifyWithInvalidType() {
	// setup mock function
	emailDynamic := &EmailDynamic{}

	// exec Notify function
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:   _mockMessageID,
			MessageType: "",
			MsgAttrsStr: "{\"_endpoints\": [\"aaa@asus.com\"]}",
		},
		RawBody: []byte(_mockRawBody),
	}

	err := emailDynamic.Notify(c)

	m.Equal("invalid message type", err.Error())
}

func (m *mockEmailDynamic) TestIsEmailSuccess() {
	emailDynamic := &EmailDynamic{}

	b := emailDynamic.isEmail("aaa@asus.com")
	m.Equal(true, b)
}

func (m *mockEmailDynamic) TestIsEmailWithInvalidEndpoint() {
	emailDynamic := &EmailDynamic{}

	b := emailDynamic.isEmail("http://aaa.asus.com")
	m.Equal(false, b)
}

func (m *mockEmailDynamic) TestGetMessageBodySuccess() {
	emailDynamic := &EmailDynamic{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:        _mockMessageID,
			MessageStructure: "",
		},
		RawBody: []byte(_mockJSONStructureBody),
	}
	body, err := emailDynamic.getMessageBody(c)

	m.Equal(_mockJSONStructureBody, body)
	m.Nil(err)
}

func (m *mockEmailDynamic) TestGetMessageBodyWithJson() {
	emailDynamic := &EmailDynamic{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:        _mockMessageID,
			MessageStructure: "json",
		},
		RawBody: []byte(_mockJSONStructureBody),
	}
	body, err := emailDynamic.getMessageBody(c)

	m.Equal("email-dynamic", body)
	m.Nil(err)
}

func (m *mockEmailDynamic) TestGetMessageBodyWithJsonAndDefaultKey() {
	emailDynamic := &EmailDynamic{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:        _mockMessageID,
			MessageStructure: "json",
		},
		RawBody: []byte("{\"default\":\"default\"}"),
	}
	body, err := emailDynamic.getMessageBody(c)

	m.Equal("default", body)
	m.Nil(err)
}

func (m *mockEmailDynamic) TestGetMessageBodyWithJsonAndInvalidJsonType() {
	emailDynamic := &EmailDynamic{}
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID:        _mockMessageID,
			MessageStructure: "json",
		},
		RawBody: []byte("{default:default}"),
	}
	_, err := emailDynamic.getMessageBody(c)

	m.Equal("invalid character 'd' looking for beginning of object key string", err.Error())
}

func (m *mockEmailDynamic) TestMakeNotificationBody() {
	c := &msgqueue.Context{
		Header: msgOP.SNSHeader{
			MessageID: _mockMessageID,
		},
		RawBody: []byte(_mockRawBody),
	}
	emailDynamic := &EmailDynamic{}
	body, err := emailDynamic.makeNotificationBody(c, _mockSubscriptionArn)

	m.Nil(err)
	m.Equal(fmt.Sprintf("MOCK_RAW_BODY\r\n\r\n--\r\n\r\nPlease do not reply directly to this email. If you have any questions or comments regarding this email, please contact us at %s", _mockSupportURL), body)
}
