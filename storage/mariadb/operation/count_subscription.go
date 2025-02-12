package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
)

// CountSubscription ...
func (o Operation) CountSubscription(input *common.CountSubscriptionInput) (output *common.CountSubscriptionOutput, err error) {
	var count int64
	if err = o.conn.Model(&tables.Subscription{}).Where(queryConvertion(*input)).Count(&count).Error; err != nil {
		return nil, err
	}
	return &common.CountSubscriptionOutput{
		Count: count,
	}, err
}
