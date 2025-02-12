package emailjson

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/controller/consumer"
	"SimpleNotificationService/modules/msgqueue"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func (m *EmailJSON) Notify(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailJSON) Notify(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID),
		zap.String(cnt.SubscriptionID, c.GetTarget()),
		zap.String("Message-Type", c.Header.MessageType)).
		Debug(cnt.ConsumerWork)
	switch c.Header.MessageType {
	case msgOP.NotificationType:
		return m.notification(c)
	case msgOP.ConfirmationType:
		return m.confirmation(c)
	default:
		return fmt.Errorf("invalid message type")
	}
}

func (m *EmailJSON) send(c *msgqueue.Context, endpoint string, headerStr string, msg interface{}) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailJSON) send(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID),
		zap.String("Endpoint", endpoint)).
		Debug(cnt.ConsumerWork)

	b, err := json.MarshalIndent(msg, "", "  ")
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "json.MarshalIndent(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.Any("Message", msg)).
			Error("marshal to json failed: " + err.Error())
		return err
	}
	if err := m.SmtpInfo.Send(endpoint, c.Header.EmailSubject, headerStr, string(b)); err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "smtpInfo.Ops.Send(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String("Endpoint", endpoint)).
			Error("send to smtp failed: " + err.Error())
		return err
	}

	return nil
}

func (m *EmailJSON) notification(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailJSON) notification(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)

	topicItm := consumer.GetTopic(c)
	if topicItm == nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "consumer.GetTopic(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error(fmt.Sprintf(cnt.TopicNotFoundErr, c.Header.TopicID))
		return fmt.Errorf(cnt.TopicNotFoundErr, c.Header.TopicID)
	}
	subItm := consumer.GetSubscription(c)
	if subItm == nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "consumer.GetSubscription(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error(fmt.Sprintf(cnt.SubscriptionNotFoundErr, c.GetTarget()))
		return fmt.Errorf(cnt.SubscriptionNotFoundErr, c.GetTarget())
	}

	topicArn := arn.NewTopicArn(topicItm.ProjectID, topicItm.Name)
	subscriptionArn := arn.NewSubscriptionArn(topicArn, c.GetTarget())

	if c.Header.EmailSubject == "" {
		c.Header.EmailSubject = mviper.GetString("subscription.constants.publish_mail_subject")
	}

	msg, err := m.makeNotificationBody(c, topicArn, subscriptionArn, topicItm.PrivateKey)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "m.makeConfirmationBody(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("make confirmation body failed: " + err.Error())
		return errors.New("make confirmation body failed")
	}

	if err := m.send(c, subItm.Endpoint, m.makeNotificationHeaders(c, subscriptionArn), msg); err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "m.send(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String("Endpoint", subItm.Endpoint)).
			Error("send email failed: " + err.Error())
		return errors.New("send email failed")
	}
	return nil
}

func (m *EmailJSON) makeNotificationHeaders(c *msgqueue.Context, subscriptionArn string) (headers string) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailJSON) makeNotificationHeaders(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)

	return fmt.Sprintf(_notificationHeaders, "text/plain", time.Now().Format(time.RFC1123Z), c.Header.MessageID, subscriptionArn)
}

func (m *EmailJSON) getMessageBody(c *msgqueue.Context) (string, error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailJSON) getMessageBody(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	if c.Header.MessageStructure == "json" {
		msg := &struct {
			Default   string  `json:"default"`
			EmailJSON *string `json:"email-json"`
		}{}
		if err := json.Unmarshal(c.RawBody, msg); err != nil {
			zap.L().With(zap.String(cnt.ControllerConsumer, "json.Unmarshal(...)"),
				zap.String(cnt.RequestID, c.Header.RequestID),
				zap.String(cnt.MessageID, c.Header.MessageID)).
				Error("unmarshal message with message structure fail: " + err.Error())
			return "", err
		}

		if msg.EmailJSON == nil {
			return msg.Default, nil
		}
		return *msg.EmailJSON, nil
	}
	return string(c.RawBody), nil
}

func (m *EmailJSON) makeNotificationBody(c *msgqueue.Context, topicArn string, subscriptionArn string, privateKey string) (msg *EmailNotification, err error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailJSON) makeNotificationBody(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)

	rawBody, err := m.getMessageBody(c)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "m.getMessageBody(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("get raw body failed: " + err.Error())
		return nil, errors.New("get raw body failed")
	}

	msg = &EmailNotification{
		Type:             c.Header.MessageType,
		MessageID:        c.Header.MessageID,
		TopicArn:         topicArn,
		Subject:          c.Header.EmailSubject,
		Message:          rawBody,
		Timestamp:        time.Now().Format("2006-01-02T15:04:05.999Z"),
		SignatureVersion: _snsSignatureVersion,
		SigningCertURL:   consumer.SigningCertURL(c),
		UnsubscribeURL:   consumer.UnsubscribeURL(c, subscriptionArn),
	}

	signB64, err := utility.SignMessageB64(msg, privateKey)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "utility.SignMessageB64(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("signature message fail: " + err.Error())
		return nil, errors.New("signature message fail")
	}
	msg.Signature = signB64

	return msg, nil
}

func (m *EmailJSON) confirmation(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailJSON) confirmation(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	topicItm := consumer.GetTopic(c)
	if topicItm == nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "consumer.GetTopic(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("topic not found")
		return errors.New("topic not found")
	}
	subItm := consumer.GetSubscription(c)
	if subItm == nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "consumer.GetSubscription(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("get subscription is nil")
		return errors.New("get subscription is nil")
	}
	topicArn := arn.NewTopicArn(topicItm.ProjectID, topicItm.Name)
	token, err := utility.GetConfirmToken(&utility.ConfirmTokenInfo{TopicID: topicItm.ID, ProjectID: topicItm.ProjectID, SubscribeID: c.GetTarget()})
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "utility.GetConfirmToken(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("get confirm token fail: " + err.Error())
		return errors.New("get confirm token fail")
	}

	c.Header.EmailSubject = mviper.GetString("subscription.constants.confirm_mail_subject")

	msg, err := m.makeConfirmationBody(c, token, topicArn, topicItm.PrivateKey)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "m.makeConfirmationBody(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("make confirmation body failed: " + err.Error())
		return errors.New("make confirmation body failed")
	}
	if err := m.send(c, subItm.Endpoint, m.makeConfirmationHeaders(c), msg); err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "m.send(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String("Endpoint", subItm.Endpoint)).
			Error("send email failed: " + err.Error())
		return errors.New("send email failed")
	}
	return nil
}

func (m *EmailJSON) makeConfirmationHeaders(c *msgqueue.Context) (headers string) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailJSON) makeConfirmationHeaders(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)

	return fmt.Sprintf(_confirmationHeaders, "text/plain", time.Now().Format(time.RFC1123Z), c.Header.MessageID)
}

func (m *EmailJSON) makeConfirmationBody(c *msgqueue.Context, token string, topicArn string, privateKey string) (msg *EmailConfirmation, err error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailJSON) makeConfirmationBody(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)

	msg = &EmailConfirmation{
		Type:             "SubscriptionConfirmation",
		MessageID:        c.Header.MessageID,
		Token:            token,
		TopicArn:         topicArn,
		Message:          fmt.Sprintf(_confirmationMessageJSON, topicArn),
		SubscribeURL:     consumer.SubscribeURL(c, topicArn, token),
		Timestamp:        time.Now().Format("2006-01-02T15:04:05.999Z"),
		SignatureVersion: _snsSignatureVersion,
		SigningCertURL:   consumer.SigningCertURL(c),
	}

	signB64, err := utility.SignMessageB64(msg, privateKey)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "utility.SignMessageB64(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("signature message fail: " + err.Error())
		return nil, errors.New("signature message fail")
	}
	msg.Signature = signB64

	return msg, nil
}
