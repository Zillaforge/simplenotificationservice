package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
	"errors"

	"gorm.io/gorm"
)

// GetTopic returns all of information about topic from database
// If output and err are nil. it represents that the topic is not exist in database
func (o Operation) GetTopic(input *common.GetTopicInput) (output *common.GetTopicOutput, err error) {
	output = &common.GetTopicOutput{}
	if err = o.conn.Model(&tables.Topic{}).Where(queryConvertion(*input)).First(output).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return output, nil
}
