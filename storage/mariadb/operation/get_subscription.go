package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
	"errors"

	"gorm.io/gorm"
)

// GetSubscription ...
func (o Operation) GetSubscription(input *common.GetSubscriptionInput) (output *common.GetSubscriptionOutput, err error) {
	output = &common.GetSubscriptionOutput{}
	if err := o.conn.Model(&tables.Subscription{}).Where(queryConvertion(*input)).First(output).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return output, nil
}
