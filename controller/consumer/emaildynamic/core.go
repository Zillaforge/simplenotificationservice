package emaildynamic

import (
	smtpMod "SimpleNotificationService/modules/smtp"
)

const (
	// private const
	_dynamicEndpoint = "_endpoint"
	// params: rawBody, supportURL
	_notificationDynamicMessageText = "%s\r\n\r\n"
	// params: date, message-id, subscription-arn
	_notificationHeaders = "MIME-Version: 1.0\r\nContent-Type: %s; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\nDate: %s\r\nx-amz-sns-message-id: %s\r\nx-amz-sns-subscription-arn: %s\r\n"
)

type EmailDynamic struct {
	SmtpInfo smtpMod.SmtpServerOps

	Host     string `yaml:"host"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Insecure bool   `yaml:"insecure"`
	TLS      bool   `yaml:"tls"`
}

type MsgAttributes struct {
	Endpoints []string `json:"_endpoints"`
}
