package email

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
	"github.com/Zillaforge/toolkits/mviper"
)

func (m *Email) Notify(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *Email) Notify(...)"),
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

func (m *Email) send(c *msgqueue.Context, endpoint string, headerStr string, msg string) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *Email) send(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID),
		zap.String("Endpoint", endpoint)).
		Debug(cnt.ConsumerWork)

	if err := m.SmtpInfo.Send(endpoint, c.Header.EmailSubject, headerStr, msg); err != nil {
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

func (m *Email) notification(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *Email) notification(...)"),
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
			zap.String(cnt.ControllerConsumer, "getSubscription(...)"),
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

	msg, err := m.makeNotificationBody(c, subscriptionArn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "m.makeNotificationBody(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String("Message", string(c.RawBody))).
			Error("make notification body failed: " + err.Error())
		return errors.New("make notification body failed")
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

func (m *Email) makeNotificationHeaders(c *msgqueue.Context, subscriptionArn string) (headers string) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *Email) makeNotificationHeaders(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)

	return fmt.Sprintf(_notificationHeaders, "text/plain", time.Now().Format(time.RFC1123Z), c.Header.MessageID, subscriptionArn)
}

func (m *Email) getMessageBody(c *msgqueue.Context) (string, error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *Email) getMessageBody(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	if c.Header.MessageStructure == "json" {
		msg := &struct {
			Default string  `json:"default"`
			Email   *string `json:"email"`
		}{}
		if err := json.Unmarshal(c.RawBody, msg); err != nil {
			zap.L().With(zap.String(cnt.ControllerConsumer, "json.Unmarshal(...)"),
				zap.String(cnt.RequestID, c.Header.RequestID),
				zap.String(cnt.MessageID, c.Header.MessageID)).
				Error("unmarshal message with message structure fail: " + err.Error())
			return "", err
		}

		if msg.Email == nil {
			return msg.Default, nil
		}
		return *msg.Email, nil
	}
	return string(c.RawBody), nil
}

func (m *Email) makeNotificationBody(c *msgqueue.Context, subscriptionArn string) (msg string, err error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *Email) makeNotificationBody(...)"),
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
		return "", errors.New("get raw body failed")
	}

	return fmt.Sprintf(_notificationMessageText, rawBody, consumer.UnsubscribeURL(c, subscriptionArn), mviper.GetString("subscription.constants.support_url")), nil
}

func (m *Email) confirmation(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *Email) confirmation(...)"),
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
			zap.String(cnt.ControllerConsumer, "getSubscription(...)"),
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
	if err := m.send(c, subItm.Endpoint, m.makeConfirmationHeaders(c), m.makeConfirmationBody(c, token, topicArn)); err != nil {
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

func (m *Email) makeConfirmationHeaders(c *msgqueue.Context) (headers string) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *Email) makeConfirmationHeaders(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)

	return fmt.Sprintf(_confirmationHeaders, "text/html", time.Now().Format(time.RFC1123Z), c.Header.MessageID)
}

func (m *Email) makeConfirmationBody(c *msgqueue.Context, token string, topicArn string) (msg string) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *Email) makeConfirmationBody(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)

	return fmt.Sprintf(_confirmationMessageHTML, topicArn, consumer.SubscribeURL(c, topicArn, token), fmt.Sprintf("mailto:%s", mviper.GetString("subscription.constants.opt_out_mail")))
}
