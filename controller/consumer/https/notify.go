package https

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/controller/consumer"
	"SimpleNotificationService/modules/converter"
	"SimpleNotificationService/modules/deliverypolicy"
	"SimpleNotificationService/modules/msgqueue"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
)

func (m *HTTPS) Notify(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *HTTPS) Notify(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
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

func (m *HTTPS) confirmation(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *HTTPS) confirmation(...)"),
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
	token, err := utility.GetConfirmToken(&utility.ConfirmTokenInfo{TopicID: topicItm.ID, ProjectID: topicItm.ProjectID, SubscribeID: c.GetTarget()})
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "utility.GetConfirmToken(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("get confirm token fail: " + err.Error())
		return errors.New("get confirm token fail")
	}
	msg, err := m.makeConfirmationBody(c, token, topicArn, topicItm.PrivateKey)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "m.makeConfirmationBody(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("make confirmation message fail: " + err.Error())
		return errors.New("make confirmation message fail")
	}
	m.send(c, subItm.Endpoint, topicArn, "", msg)
	return nil
}

func (m *HTTPS) makeConfirmationBody(c *msgqueue.Context, token string, topicArn string, privateKey string) (*HTTPsConfirmation, error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *HTTPS) makeConfirmationBody(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	msg := &HTTPsConfirmation{
		Type:             c.Header.MessageType,
		MessageID:        c.Header.MessageID,
		Token:            token,
		TopicArn:         topicArn,
		Message:          fmt.Sprintf("You have chosen to subscribe to the topic %s.\nTo confirm the subscription, visit the SubscribeURL included in this message.", topicArn),
		SubscribeURL:     consumer.SubscribeURL(c, topicArn, token),
		Timestamp:        time.Now().Format(time.RFC3339),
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

func (m *HTTPS) notification(c *msgqueue.Context) error {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *HTTPS) notification(...)"),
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

	msg, err := m.makeNotificationBody(c, topicArn, subscriptionArn, topicItm.PrivateKey)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "m.makeConfirmationBody(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("make notification message fail: " + err.Error())
		return errors.New("make notification message fail")
	}

	msg.MessageAttributes, err = converter.ReverseMessageAttributes([]byte(c.Header.MsgAttrsStr))
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "converter.ReverseMessageAttributes(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String("MessageAttribute", c.Header.MsgAttrsStr)).
			Error("reverse message attribute failed: " + err.Error())
		return errors.New("reverse message attribute failed")
	}

	if m.RawMessageDeliverySupported() && subItm.RawMessageDelivery {
		m.send(c, subItm.Endpoint, topicArn, subscriptionArn, msg.Message)
		return nil
	}
	m.send(c, subItm.Endpoint, topicArn, subscriptionArn, msg)
	return nil
}

func (m *HTTPS) getMessageBody(c *msgqueue.Context) (string, error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *HTTPS) getMessageBody(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	if c.Header.MessageStructure == "json" {
		msg := &struct {
			Default string  `json:"default"`
			Https   *string `json:"https"`
		}{}
		if err := json.Unmarshal(c.RawBody, msg); err != nil {
			zap.L().With(zap.String(cnt.ControllerConsumer, "json.Unmarshal(...)"),
				zap.String(cnt.RequestID, c.Header.RequestID),
				zap.String(cnt.MessageID, c.Header.MessageID)).
				Error("unmarshal message with message structure fail: " + err.Error())
			return "", err
		}

		if msg.Https == nil {
			return msg.Default, nil
		}
		return *msg.Https, nil
	}
	return string(c.RawBody), nil
}

func (m *HTTPS) makeNotificationBody(c *msgqueue.Context, topicArn string, subscriptionArn string, privateKey string) (*HTTPsNotification, error) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *HTTPS) makeNotificationBody(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	msg := &HTTPsNotification{
		Type:             c.Header.MessageType,
		MessageID:        c.Header.MessageID,
		TopicArn:         topicArn,
		Timestamp:        time.Now().Format(time.RFC3339),
		SignatureVersion: _snsSignatureVersion,
		SigningCertURL:   consumer.SigningCertURL(c),
		UnsubscribeURL:   consumer.UnsubscribeURL(c, subscriptionArn),
	}

	body, err := m.getMessageBody(c)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "m.getMessageBody(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("get message fail: " + err.Error())
		return nil, errors.New("get message fail" + err.Error())
	}
	msg.Message = body

	signB64, err := utility.SignMessageB64(msg, privateKey)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "utility.SignMessageB64(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("signature message fail: " + err.Error())
		return nil, errors.New("signature message fail" + err.Error())
	}
	msg.Signature = signB64

	return msg, nil
}

func (m *HTTPS) send(c *msgqueue.Context, endpoint string, topicArn string, subscriptionArn string, msg interface{}) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *HTTPS) send(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	hdrs := m.headers(c, topicArn, subscriptionArn)
	_, _, code, err := sendRequest("POST", endpoint, hdrs, msg)
	if err != nil || code < 200 || code >= 300 {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "sendRequest(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error(fmt.Sprintf("send protocol of http fail: error(%s), code(%d)", err, code))
		m.resend(c)
	}
}

func (m *HTTPS) headers(c *msgqueue.Context, topicArn string, subscriptionArn string) (hdrs map[string]string) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *HTTPS) headers(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	hdrs = make(map[string]string)
	hdrs["x-amz-sns-message-type"] = c.Header.MessageType
	if c.Header.MessageType != msgOP.ConfirmationType {
		hdrs["x-amz-sns-subscription-arn"] = subscriptionArn
	}
	hdrs["x-amz-sns-topic-arn"] = topicArn
	hdrs["x-amz-sns-message-id"] = c.Header.MessageID

	return
}

func (m *HTTPS) resend(c *msgqueue.Context) {
	zap.L().With(
		zap.String(cnt.ControllerConsumer, "(m *HTTPS) resend(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID)).
		Debug(cnt.ConsumerWork)
	subItm := consumer.GetSubscription(c)
	if subItm == nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "getSubscription(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("subscription not found")
		return
	}

	topicItm := consumer.GetTopic(c)
	if topicItm == nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "consumer.GetTopic(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("topic not found")
		return
	}

	topicDP := &deliverypolicy.TopicDeliveryPolicy{}
	topicEffectiveDeliveryPolicy, err := topicDP.GetTopicEffectiveDeliveryPolicy(topicItm.DeliveryPolicy.String())
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSNS, "(*deliverypolicy.TopicDeliveryPolicy).GetTopicEffectiveDeliveryPolicy(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.Any("input", topicItm.DeliveryPolicy.String())).
			Error(err.Error())
		return
	}
	subDP := &deliverypolicy.SubscriptionDeliveryPolicy{}
	subscriptionEffectiveDeliveryPolicy, err := subDP.GetSubscriptionEffectiveDeliveryPolicy(subItm.DeliveryPolicy.String(), topicEffectiveDeliveryPolicy)
	if err != nil {
		zap.L().With(zap.String(cnt.ModuleSNS, "getSubscriptionEffectiveDeliveryPolicy(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.Any("subscriptionDeliveryPolicy", subItm.DeliveryPolicy.String()),
			zap.Any("topicDeliveryPolicy", topicEffectiveDeliveryPolicy)).
			Error(err.Error())
		return
	}

	if err := subDP.UnmarshalJSON([]byte(subscriptionEffectiveDeliveryPolicy)); err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "(*SubscriptionDeliveryPolicy).UnmarshalJSON(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("unmarshal delivery policy failed: " + err.Error())
		return
	}

	dp := &deliverypolicy.DeliveryPolicy{}
	stage, delay, err := dp.GetDelayDuration(c.Header.NumRetried, subDP)
	c.Header.RetryStage = int(stage)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "(*deliverypolicy.DeliveryPolicy) GetDelayDuration(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("get retry stage failed: " + err.Error())
		return
	}

	_, err = msgOP.ResendMessage(&msgOP.ResendMessageInput{
		Header: &msgOP.ResendMessageHeader{
			TopicID:          c.Header.TopicID,
			SubscriptionID:   subItm.ID,
			EmailSubject:     c.Header.EmailSubject,
			MessageStructure: c.Header.MessageStructure,
			SenderID:         c.Header.SenderID,
			RetryStage:       c.Header.RetryStage,
			Delay:            fmt.Sprintf("%d", delay),
			NumRetried:       c.Header.NumRetried + 1,
			KmsMasterKeyID:   c.Header.KmsMasterKeyID,
			MsgAttrsStr:      c.Header.MsgAttrsStr,
			RequestID:        c.Header.RequestID,
		},
		Body: c.RawBody,
	})
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "msgOP.ResendMessage(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error(err.Error())
	}
}
