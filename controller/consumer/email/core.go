package email

import (
	smtpMod "SimpleNotificationService/modules/smtp"
)

const (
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
	// params: rawBody, unsubscribeURL, supportURL
	_notificationMessageText = "%s\r\n\r\n--\r\nIf you wish to stop receiving notifications from this topic, please click or visit the link below to unsubscribe:\r\n%s\r\n\r\nPlease do not reply directly to this email. If you have any questions or comments regarding this email, please contact us at %s"
	// params: content-type, date, message-id
	_confirmationHeaders = "MIME-Version: 1.0\r\nContent-Type: %s; charset=UTF-8\r\nDate: %s\r\nx-amz-sns-message-id: %s\r\n"
	// params: date, message-id, subscription-arn
	_notificationHeaders = "MIME-Version: 1.0\r\nContent-Type: %s; charset=UTF-8\r\nDate: %s\r\nx-amz-sns-message-id: %s\r\nx-amz-sns-subscription-arn: %s\r\n"
)

type Email struct {
	SmtpInfo smtpMod.SmtpServerOps

	Host     string `yaml:"host"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Insecure bool   `yaml:"insecure"`
	TLS      bool   `yaml:"tls"`
}
