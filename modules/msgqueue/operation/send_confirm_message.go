package operation

import (
	cnt "SimpleNotificationService/constants"
	mqExec "SimpleNotificationService/modules/msgqueue/execution"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SendConfirmMessageInput struct {
	Header *SendConfirmMessageHeader
}

type SendConfirmMessageHeader struct {
	TopicID        string `json:"topicId"`
	SubscriptionID string `json:"subscriptionId"`
	RequestID      string `json:"requestId"`

	// internal
	MessageID   string `json:"messageId"`
	MessageType string `json:"messageType"`
	Timestamp   string `json:"timestamp"`
}

func (r *RMQCore) SendConfirmMessage(input *SendConfirmMessageInput) (resp *SNSResponse, err error) {
	zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "SendConfirmMessage"), zap.String(cnt.RequestID, input.Header.RequestID)).Debug(cnt.ModuleWork)

	input.Header.MessageID = uuid.New().String()
	input.Header.MessageType = ConfirmationType
	input.Header.Timestamp = time.Now().Format(time.RFC3339)

	// send confirm message to rabbitmq
	if err := mqExec.MsgHandler().Queue().SendMessage(cnt.SNSExchangeName, input.Header.MessageID, input.Header.MessageID, nil, toMap(input.Header)); err != nil {
		zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "mq.Queue().SendMessage"), zap.String(cnt.RequestID, input.Header.RequestID), zap.String("ExchangeName", cnt.SNSExchangeName)).Error(fmt.Sprintf("send message to rabbitmq failed: %v", err))
		return nil, err
	}

	resp = &SNSResponse{
		MessageID: input.Header.MessageID,
	}
	return resp, nil
}

func SendConfirmMessage(input *SendConfirmMessageInput) (resp *SNSResponse, err error) {
	return globalRMQClient.SendConfirmMessage(input)
}
