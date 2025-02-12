package httpsdynamic

import "SimpleNotificationService/utility"

const (
	// private const
	_dynamicEndpoint     = "_endpoint"
	_snsSignatureVersion = "1"
)

var sendRequest = utility.SendRequest

type HTTPSDynamic struct{}

type HTTPsDynamicNotification struct {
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

type HTTPsDynamicConfirmation struct {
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

type MsgAttributes struct {
	Endpoints []string `json:"_endpoints"`
}
