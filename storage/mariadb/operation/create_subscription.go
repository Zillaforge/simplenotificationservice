package operation

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"

	"go.uber.org/zap"
)

// CreateSubscription ...
func (o Operation) CreateSubscription(input *common.CreateSubscriptionInput) (output *common.CreateSubscriptionOutput, err error) {
	zap.L().With(zap.String(cnt.Storage, "CreateSubscription")).Debug(cnt.StorageWork)

	createInput := &tables.Subscription{
		ID:                 input.ID,
		TopicID:            input.TopicID,
		Protocol:           input.Protocol,
		Endpoint:           input.Endpoint,
		FilterPolicy:       input.FilterPolicy,
		DeliveryPolicy:     input.DeliveryPolicy,
		RedrivePolicy:      input.RedrivePolicy,
		RawMessageDelivery: input.RawMessageDelivery,
		Pending:            input.Pending,
		Confirmed:          input.Confirmed,
		Deleted:            input.Deleted,
		Creator:            input.Creator,
	}
	if err = o.conn.Create(createInput).Error; err != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.Model(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.Subscription{})),
			zap.Any("createInput", createInput),
		).Error(err.Error())
		return nil, err
	}
	return &common.CreateSubscriptionOutput{ID: createInput.ID}, nil
}
