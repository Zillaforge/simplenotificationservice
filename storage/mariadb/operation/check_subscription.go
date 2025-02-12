package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
	"errors"

	"gorm.io/gorm"
)

// CheckSubscription ...
func (o Operation) CheckSubscription(input *common.CheckSubscriptionInput) (output *common.CheckSubscriptionOutput, err error) {
	if err := o.conn.Where(queryConvertion(*input)).First(&tables.Subscription{}).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &common.CheckSubscriptionOutput{
				Exist: false,
			}, nil
		}
		return nil, err
	}
	return &common.CheckSubscriptionOutput{
		Exist: true,
	}, nil
}
