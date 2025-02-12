package operation

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"

	"go.uber.org/zap"
)

// CreateTopic ...
func (o Operation) CreateTopic(input *common.CreateTopicInput) (output *common.CreateTopicOutput, err error) {
	zap.L().With(zap.String(cnt.Storage, "CreateTopic")).Debug(cnt.StorageWork)

	createInput := &tables.Topic{
		ID:             input.ID,
		Name:           input.Name,
		Creator:        input.Creator,
		ProjectID:      input.ProjectID,
		Tag:            input.Tag,
		KmsMasterKeyID: input.KmsMasterKeyID,
		DisplayName:    input.DisplayName,
		Certificate:    input.Certificate,
		PrivateKey:     input.PrivateKey,
		DeliveryPolicy: input.DeliveryPolicy,
		Policy:         input.Policy,
	}
	if err = o.conn.Create(createInput).Error; err != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.Table(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.Topic{})),
			zap.Any("createInput", createInput),
		).Error(err.Error())
		return nil, err
	}
	return nil, nil
}
