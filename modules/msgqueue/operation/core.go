package operation

import (
	"encoding/json"

	"github.com/Zillaforge/pegasusmsgqueueclient/msgqueue/common"
)

const (
	ConfirmationType = "SubscriptionConfirmation"
	NotificationType = "Notification"
	UnsubscribeType  = "UnsubscribeConfirmation"
)

type RMQFuncs interface {
	SendMessage(input *SendMessageInput) (resp *SNSResponse, err error)
	SendConfirmMessage(input *SendConfirmMessageInput) (resp *SNSResponse, err error)
	SendUnsubscribeMessage(input *SendUnsubscribeMessageInput) (resp *SNSResponse, err error)
	ResendMessage(input *ResendMessageInput) (resp *SNSResponse, err error)
	Consume(id int, queueName string, msgsFunc func(common.Headers, common.Body) error)
	GetShardingQueue() (queues []*common.Queue, err error)
}

type RMQCore struct{}

type SNSHeader struct {
	TopicID          string `json:"topicId"`
	SubscriptionID   string `json:"subscriptionId"`
	EmailSubject     string `json:"emailSubject"`
	MessageStructure string `json:"messageStructure"`
	SenderID         string `json:"senderId"`
	RetryStage       int    `json:"retryStage"`
	NumRetried       int    `json:"numRetried"`
	KmsMasterKeyID   string `json:"kmsMasterKeyId"`
	MsgAttrsStr      string `json:"msgAttrsStr"`
	RequestID        string `json:"requestID"`

	// internal
	MessageID   string `json:"messageId"`
	MessageType string `json:"messageType"`
	Timestamp   string `json:"timestamp"`
}

type SNSResponse struct {
	MessageID string `json:"messageId"`
}

var globalRMQClient RMQFuncs = &RMQCore{}

func ReplaceGlobals(rmqClient RMQFuncs) {
	globalRMQClient = rmqClient
}

func toMap(v interface{}) (hmap map[string]interface{}) {
	inrec, _ := json.Marshal(v)
	json.Unmarshal(inrec, &hmap)
	return
}
