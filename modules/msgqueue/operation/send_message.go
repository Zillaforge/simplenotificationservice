package operation

import (
	cnt "SimpleNotificationService/constants"
	mqExec "SimpleNotificationService/modules/msgqueue/execution"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SendMessageInput struct {
	Header *SendMessageHeader
	Body   []byte
}

type SendMessageHeader struct {
	TopicID          string `json:"topicId"`
	EmailSubject     string `json:"emailSubject"`
	MessageStructure string `json:"messageStructure"`
	SenderID         string `json:"senderId"`
	KmsMasterKeyID   string `json:"kmsMasterKeyId"`
	MsgAttrsStr      string `json:"msgAttrsStr"`
	RequestID        string `json:"requestID"`

	// internal
	MessageID   string `json:"messageId"`
	MessageType string `json:"messageType"`
	Timestamp   string `json:"timestamp"`
}

func (r *RMQCore) SendMessage(input *SendMessageInput) (resp *SNSResponse, err error) {
	zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "SendMessage"), zap.String(cnt.RequestID, input.Header.RequestID)).Debug(cnt.ModuleWork)

	input.Header.MessageType = NotificationType
	input.Header.Timestamp = time.Now().Format(time.RFC3339)
	input.Header.MessageID = uuid.New().String()

	// send message to rabbitmq
	if err := mqExec.MsgHandler().Queue().SendMessage(cnt.SNSExchangeName, input.Header.MessageID, input.Header.MessageID, input.Body, toMap(input.Header)); err != nil {
		zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "mq.Queue().SendMessage"), zap.String(cnt.RequestID, input.Header.RequestID), zap.String("ExchangeName", cnt.SNSExchangeName)).Error(fmt.Sprintf("send message to rabbitmq failed: %v", err))
		return nil, err
	}

	resp = &SNSResponse{
		MessageID: input.Header.MessageID,
	}
	return resp, nil
}

func SendMessage(input *SendMessageInput) (resp *SNSResponse, err error) {
	return globalRMQClient.SendMessage(input)
}
