package consumer

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/msgqueue"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/utility"
	"fmt"
	"reflect"
	"regexp"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

type MsgAttributes struct {
	Endpoints []string `json:"_endpoints"`
}

const (
	// error
	_topicNotFoundErrMessage = "topic not found, id: %d"

	// private const
	_dynamicEndpoint     = "_endpoint"
	_snsSignatureVersion = "1"
	_true                = "true"

	// params: topicArn, confirmSubscriptionURL, supportURL
	_confirmationMessageHTML = `<html>
	<body>
		<p>You have chosen to subscribe to the topic: 
		<br /><b>%s</b></p>
		<p>To confirm this subscription, click or visit the link below (If this was in error no action is necessary): 
		<br /><a href="%s">Confirm subscription</a></p>
		<p><small>Please do not reply directly to this email. If you wish to remove yourself from receiving all future SNS subscription confirmation requests please send an email to <a href="%s">sns-opt-out</a></small></p>
	</body>
</html>
`
	// params: topicArn
	_confirmationMessageJSON = `You have chosen to subscribe to the topic %s.\nTo confirm the subscription, visit the SubscribeURL included in this message.`
	// params: rawBody, unsubscribeURL, supportURL
	_notificationMessageText = "%s\r\n\r\n--\r\nIf you wish to stop receiving notifications from this topic, please click or visit the link below to unsubscribe:\r\n%s\r\n\r\nPlease do not reply directly to this email. If you have any questions or comments regarding this email, please contact us at %s"
	// params: rawBody, supportURL
	_notificationDynamicMessageText = "%s\r\n\r\n--\r\n\r\nPlease do not reply directly to this email. If you have any questions or comments regarding this email, please contact us at %s"
	// params: content-type, date, message-id
	_confirmationHeaders = "MIME-Version: 1.0\r\nContent-Type: %s; charset=UTF-8\r\nDate: %s\r\nx-amz-sns-message-id: %s\r\n"
	// params: date, message-id, subscription-arn
	_notificationHeaders = "MIME-Version: 1.0\r\nContent-Type: %s; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\nDate: %s\r\nx-amz-sns-message-id: %s\r\nx-amz-sns-subscription-arn: %s\r\n"
)

func IsEmail(val string) bool {
	return isEmail(val)
}

func isEmail(val string) bool {
	// validate input endpoint
	re := regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+\\/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
	return re.MatchString(val)
}

func SigningCertURL(c *msgqueue.Context) string {
	return signingCertURL(c)
}

func signingCertURL(c *msgqueue.Context) string {
	fn, err := utility.GetCertFilename(c.Header.TopicID)
	if err != nil {
		zap.L().With(zap.String(cnt.ControllerConsumer, "subscriptionURL(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).Error(err.Error())
		return ""
	}
	return fmt.Sprintf("%s/SimpleNotificationService-%s.pem",
		mviper.GetString("simple_notification_service.host_domain_name"),
		fn,
	)
}

func UnsubscribeURL(c *msgqueue.Context, subscriptionArn string) string {
	return unsubscribeURL(c, subscriptionArn)
}

func unsubscribeURL(c *msgqueue.Context, subscriptionArn string) string {
	return fmt.Sprintf("%s/Action=Unsubscribe&SubscriptionArn=%s",
		mviper.GetString("simple_notification_service.host_domain_name"),
		subscriptionArn,
	)
}

func SubscribeURL(c *msgqueue.Context, topicArn string, token string) string {
	return subscribeURL(c, topicArn, token)
}

func subscribeURL(c *msgqueue.Context, topicArn string, token string) string {
	return fmt.Sprintf(
		"%s/?Action=ConfirmSubscription&TopicArn=%s&Token=%s",
		mviper.GetString("simple_notification_service.host_domain_name"),
		topicArn,
		token,
	)
}

func GetSubscription(c *msgqueue.Context) *common.SubscriptionInfo {
	return getSubscription(c)
}

func getSubscription(c *msgqueue.Context) *common.SubscriptionInfo {
	zap.L().With(zap.String(cnt.ControllerConsumer, "getSubscription(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID),
		zap.String(cnt.SubscriptionID, c.GetTarget())).
		Debug(cnt.ControllerWork)

	subInf, exist := c.Get(c.GetTarget())
	if !exist {
		zap.L().With(zap.String(cnt.ControllerConsumer, "c.Get(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String(cnt.SubscriptionID, c.GetTarget())).
			Error("subscription info not exist")
		return nil
	}

	sub, ok := subInf.(*common.SubscriptionInfo)
	if !ok {
		zap.L().With(zap.String(cnt.ControllerConsumer, "subInf.(*common.SubscriptionInfo)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String("Info-Type", reflect.TypeOf(subInf).String())).
			Error("invalid subscription info type")
		return nil
	}
	return sub

}

func GetTopic(c *msgqueue.Context) *common.GetTopicOutput {
	return getTopic(c)
}

func getTopic(c *msgqueue.Context) *common.GetTopicOutput {
	zap.L().With(zap.String(cnt.ControllerConsumer, "getTopic(...)"),
		zap.String(cnt.RequestID, c.Header.RequestID),
		zap.String(cnt.MessageID, c.Header.MessageID),
		zap.String(cnt.TopicID, c.Header.TopicID)).
		Debug(cnt.ControllerWork)

	topicInf, exist := c.Get(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID))
	if !exist {
		zap.L().With(zap.String(cnt.ControllerConsumer, "c.Get(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String(cnt.TopicID, c.Header.TopicID)).
			Error("topic info not exist")
		return nil
	}

	topic, ok := topicInf.(*common.GetTopicOutput)
	if !ok {
		zap.L().With(zap.String(cnt.ControllerConsumer, "topicInf.(*common.GetTopicOutput)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID),
			zap.String("Info-Type", reflect.TypeOf(topicInf).String())).
			Error("invalid topic info type")
		return nil
	}
	return topic

}
