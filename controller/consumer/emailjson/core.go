package emailjson

import (
	smtpMod "SimpleNotificationService/modules/smtp"
)

const (
	// private const
	_snsSignatureVersion = "1"

	// params: topicArn
	_confirmationMessageJSON = `You have chosen to subscribe to the topic %s.\nTo confirm the subscription, visit the SubscribeURL included in this message.`
	// params: content-type, date, message-id
	_confirmationHeaders = "MIME-Version: 1.0\r\nContent-Type: %s; charset=UTF-8\r\nDate: %s\r\nx-amz-sns-message-id: %s\r\n"
	// params: date, message-id, subscription-arn
	_notificationHeaders = "MIME-Version: 1.0\r\nContent-Type: %s; charset=UTF-8\r\nDate: %s\r\nx-amz-sns-message-id: %s\r\nx-amz-sns-subscription-arn: %s\r\n"
)

type EmailNotification struct {
	Type             string `json:"Type"`
	MessageID        string `json:"MessageId"`
	TopicArn         string `json:"TopicArn"`
	Subject          string `json:"Subject"`
	Message          string `json:"Message"`
	Timestamp        string `json:"Timestamp"`
	SignatureVersion string `json:"SignatureVersion"`
	Signature        string `json:"Signature"`
	SigningCertURL   string `json:"SigningCertURL"`
	UnsubscribeURL   string `json:"UnsubscribeURL"`
}

type EmailConfirmation struct {
	Type             string `json:"Type"`
	MessageID        string `json:"MessageId"`
	Token            string `json:"Token"`
	TopicArn         string `json:"TopicArn"`
	Message          string `json:"Message"`
	SubscribeURL     string `json:"SubscribeURL"`
	Timestamp        string `json:"Timestamp"`
	SignatureVersion string `json:"SignatureVersion"`
	Signature        string `json:"Signature"`
	SigningCertURL   string `json:"SigningCertURL"`
}

type EmailJSON struct {
	SmtpInfo smtpMod.SmtpServerOps

	Host     string `yaml:"host"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Insecure bool   `yaml:"insecure"`
	TLS      bool   `yaml:"tls"`
}
