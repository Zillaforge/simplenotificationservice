package operation

import (
	cnt "SimpleNotificationService/constants"
	mqExec "SimpleNotificationService/modules/msgqueue/execution"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SendUnsubscribeMessageInput struct {
	SubscriptionID string `json:"subscriptionId"`
	RequestID      string `json:"requestID"`

	// internal
	MessageID   string `json:"messageId"`
	MessageType string `json:"messageType"`
	Timestamp   string `json:"timestamp"`
}

func (r *RMQCore) SendUnsubscribeMessage(input *SendUnsubscribeMessageInput) (resp *SNSResponse, err error) {
	zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "SendUnsubscribeMessage"), zap.String(cnt.RequestID, input.RequestID)).Debug(cnt.ModuleWork)

	input.MessageType = UnsubscribeType
	input.Timestamp = time.Now().Format(time.RFC3339)
	input.MessageID = uuid.New().String()

	// send confirm message to rabbitmq
	if err := mqExec.MsgHandler().Queue().SendMessage(cnt.SNSExchangeName, input.MessageID, input.MessageID, nil, toMap(input)); err != nil {
		zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "mq.Queue().SendMessage"), zap.String(cnt.RequestID, input.RequestID), zap.String("ExchangeName", cnt.SNSExchangeName)).Error(fmt.Sprintf("send message to rabbitmq failed: %v", err))
		return nil, err
	}

	resp = &SNSResponse{
		MessageID: input.MessageID,
	}
	return resp, nil
}

func SendUnsubscribeMessage(input *SendUnsubscribeMessageInput) (resp *SNSResponse, err error) {
	return globalRMQClient.SendUnsubscribeMessage(input)
}
