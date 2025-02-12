package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
)

// UpdateTopic ...
func (o Operation) UpdateTopic(input *common.UpdateTopicInput) (output *common.UpdateTopicOutput, err error) {
	whereCondition := &common.UpdateTopicInput{
		Name:      input.Name,
		ProjectID: input.ProjectID,
	}

	return nil, o.conn.Model(&tables.Topic{}).Where(queryConvertion(*whereCondition)).Updates(input.Data).Error
}
