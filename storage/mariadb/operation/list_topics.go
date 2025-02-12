package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
)

// ListTopics ...
func (o Operation) ListTopics(input *common.ListTopicsInput) (output *common.ListTopicsOutput, err error) {
	output = &common.ListTopicsOutput{}
	whereCondition := &common.ListTopicsInput{
		ProjectID: input.ProjectID,
	}

	if err := o.conn.Model(&tables.Topic{}).Limit(input.Limit).Offset(input.Offset).Where(queryConvertion(*whereCondition)).Find(&output.Topics).Error; err != nil {
		return nil, err
	}
	return output, nil
}
