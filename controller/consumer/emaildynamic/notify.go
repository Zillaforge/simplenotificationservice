package emaildynamic

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/controller/consumer"
	"SimpleNotificationService/modules/msgqueue"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime/quotedprintable"
	"regexp"
	"time"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/mviper"
)

// Notify should input endpoint using message attribute with key '_endpoints' and data type 'String.Array'
func (m *EmailDynamic) Notify(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailDynamic) Notify(...)"),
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

func (m *EmailDynamic) send(c *msgqueue.Context, endpoint string, headerStr string, msg string) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailDynamic) send(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID),
		zap.String("Endpoint", endpoint)).
		Debug(cnt.ConsumerWork)

	if err := m.SmtpInfo.Send(endpoint, c.Header.EmailSubject, headerStr, msg); err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "SmtpInfo.Ops.Send(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String("Endpoint", endpoint)).
			Error("send to smtp failed: " + err.Error())
		return err
	}

	return nil
}

func (m *EmailDynamic) isEmail(val string) bool {
	// validate input endpoint
	re := regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+\\/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
	return re.MatchString(val)
}

func (m *EmailDynamic) notification(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailDynamic) notification(...)"),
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

	attrs := MsgAttributes{}
	if err := json.Unmarshal([]byte(c.Header.MsgAttrsStr), &attrs); err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String("MessageAttribute string", c.Header.MsgAttrsStr)).
			Error("marshal json failed: " + err.Error())
		return errors.New("marshal json failed")
	}

	for _, endpoint := range attrs.Endpoints {
		if !m.isEmail(endpoint) {
			zap.L().With(
				zap.String(cnt.ControllerConsumer, "m.checkEndpoint(...)"),
				zap.String(cnt.RequestID, c.Header.RequestID),
				zap.String(cnt.MessageID, c.Header.MessageID),
				zap.String("Endpoint", endpoint)).
				Warn("invalid endpoint")
			continue
		}

		if err := m.send(c, endpoint, m.makeNotificationHeaders(c, subscriptionArn), msg); err != nil {
			zap.L().With(
				zap.String(cnt.ControllerConsumer, "m.send(...)"),
				zap.String(cnt.RequestID, c.Header.RequestID),
				zap.String(cnt.MessageID, c.Header.MessageID),
				zap.String("Endpoint", endpoint)).
				Error("send email failed: " + err.Error())
			return errors.New("send email failed")
		}
	}

	return nil
}

func (m *EmailDynamic) makeNotificationHeaders(c *msgqueue.Context, subscriptionArn string) (headers string) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "makeNotificationHeaders(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)

	return fmt.Sprintf(_notificationHeaders, "text/html", time.Now().Format(time.RFC1123Z), c.Header.MessageID, subscriptionArn)
}

func (m *EmailDynamic) getMessageBody(c *msgqueue.Context) (string, error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailDynamic) getMessageBody(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	if c.Header.MessageStructure == "json" {
		msg := &struct {
			Default string  `json:"default" binding:"required"`
			Email   *string `json:"email-dynamic"`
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

func (m *EmailDynamic) makeNotificationBody(c *msgqueue.Context, subscriptionArn string) (msg string, err error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailDynamic) makeNotificationBody(...)"),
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
	qpString, err := toQuotedPrintable(fmt.Sprintf(_notificationDynamicMessageText, rawBody))
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "toQuotedPrintable(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("convert to quoted printable failed: " + err.Error())
		return "", errors.New("convert to quoted printable failed")
	}
	return qpString, nil
}

func (m *EmailDynamic) confirmation(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *EmailDynamic) confirmation(...)"),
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

	if _, err := sns.ConfirmSubscription(
		&sns.ConfirmSubscriptionInput{
			InputBase: sns.InputBase{
				BaseInfo: sns.BaseInfo{
					ProjectID: topicItm.ProjectID,
					UserID:    topicItm.Creator,
					RequestID: c.Header.RequestID,
				},
			},
			TopicName:   topicItm.Name,
			TopicID:     topicItm.ID,
			SubscribeID: subItm.ID,
		},
	); err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "sns.ConfirmSubscription(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("confirm email-dynamic failed: " + err.Error())
		return errors.New("confirm email-dynamic failed")
	}

	return nil
}

func toQuotedPrintable(s string) (string, error) {
	var ac bytes.Buffer
	w := quotedprintable.NewWriter(&ac)
	_, err := w.Write([]byte(s))
	if err != nil {
		return "", err
	}
	err = w.Close()
	if err != nil {
		return "", err
	}
	return ac.String(), nil
}
