package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
)

// CountTopic returns CountTopicOutput structure which just contains Count and type is int64
func (o Operation) CountTopic(input *common.CountTopicInput) (output *common.CountTopicOutput, err error) {
	var count int64
	if err = o.conn.Model(&tables.Topic{}).Where(queryConvertion(*input)).Count(&count).Error; err != nil {
		return nil, err
	}
	return &common.CountTopicOutput{
		Count: count,
	}, err
}
