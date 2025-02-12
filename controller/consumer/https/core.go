package https

import "SimpleNotificationService/utility"

const (
	// private const
	_snsSignatureVersion = "1"
	_true                = "true"
)

type HTTPS struct{}

var sendRequest = utility.SendRequest

type HTTPsNotification struct {
	Type              string                 `json:"Type"`
	MessageID         string                 `json:"MessageId"`
	TopicArn          string                 `json:"TopicArn"`
	Message           string                 `json:"Message"`
	Timestamp         string                 `json:"Timestamp"`
	SignatureVersion  string                 `json:"SignatureVersion"`
	Signature         string                 `json:"Signature"`
	SigningCertURL    string                 `json:"SigningCertURL"`
	UnsubscribeURL    string                 `json:"UnsubscribeURL"`
	MessageAttributes map[string]interface{} `json:"MessageAttributes"`
}

type HTTPsConfirmation struct {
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
