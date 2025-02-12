package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
)

// DeleteTopic ...
func (o Operation) DeleteTopic(input *common.DeleteTopicInput) (output *common.DeleteTopicOutput, err error) {
	if err = o.conn.Where(&tables.Topic{
		ProjectID: input.ProjectID,
		Name:      input.Name,
	}).Delete(&tables.Topic{}).Error; err != nil {
		return nil, err
	}
	return nil, nil
}
