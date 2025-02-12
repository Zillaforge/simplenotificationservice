package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
	"errors"

	"gorm.io/gorm"
)

// CheckTopic ...
func (o Operation) CheckTopic(input *common.CheckTopicInput) (output *common.CheckTopicOutput, err error) {
	topicInfo := &tables.Topic{}
	if err := o.conn.Where(queryConvertion(*input)).First(topicInfo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &common.CheckTopicOutput{
				Exist: false,
			}, nil
		}
		return nil, err
	}
	return &common.CheckTopicOutput{
		Exist: true,
	}, nil

}
