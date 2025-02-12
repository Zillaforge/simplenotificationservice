package operation

import (
	cnt "SimpleNotificationService/constants"
	mqExec "SimpleNotificationService/modules/msgqueue/execution"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ResendMessageInput struct {
	Header *ResendMessageHeader
	Body   []byte
}

type ResendMessageHeader struct {
	TopicID          string `json:"topicId"`
	SubscriptionID   string `json:"subscriptionId"`
	EmailSubject     string `json:"emailSubject"`
	MessageStructure string `json:"messageStructure"`
	SenderID         string `json:"senderId"`
	RetryStage       int    `json:"retryStage"`
	NumRetried       int    `json:"numRetried"`
	Delay            string `json:"x-delay"`
	KmsMasterKeyID   string `json:"kmsMasterKeyId"`
	MsgAttrsStr      string `json:"msgAttrsStr"`
	RequestID        string `json:"requestID"`

	// internal
	MessageID   string `json:"messageId"`
	MessageType string `json:"messageType"`
	Timestamp   string `json:"timestamp"`
}

func (r *RMQCore) ResendMessage(input *ResendMessageInput) (resp *SNSResponse, err error) {
	zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "ResendMessage"), zap.String(cnt.RequestID, input.Header.RequestID), zap.String("Delay", input.Header.Delay)).Debug(cnt.ModuleWork)
	if input.Header.SubscriptionID == "" {
		zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "ResendMessage"), zap.String(cnt.RequestID, input.Header.RequestID)).Error("header.SubscriptionID cannot empty")
		return nil, errors.New("header.SubscriptionID cannot empty")
	}

	input.Header.MessageType = NotificationType
	input.Header.MessageID = uuid.New().String()
	input.Header.Timestamp = time.Now().Format(time.RFC3339)

	// send message to rabbitmq
	if err := mqExec.MsgHandler().Queue().SendMessage(cnt.SNSDelayExchangeName, input.Header.MessageID, input.Header.MessageID, input.Body, toMap(input.Header)); err != nil {
		zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "mq.Queue().SendMessage"), zap.String(cnt.RequestID, input.Header.RequestID), zap.String("ExchangeName", cnt.SNSExchangeName)).Error(fmt.Sprintf("send message to rabbitmq failed: %v", err))
		return nil, err
	}

	resp = &SNSResponse{
		MessageID: input.Header.MessageID,
	}
	return resp, nil
}

func ResendMessage(input *ResendMessageInput) (resp *SNSResponse, err error) {
	return globalRMQClient.ResendMessage(input)
}
