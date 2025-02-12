package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
)

// UpdateSubscription ...
func (o Operation) UpdateSubscription(input *common.UpdateSubscriptionInput) (output *common.UpdateSubscriptionOutput, err error) {
	whereCondition := &common.UpdateSubscriptionInput{
		ID: input.ID,
	}

	return nil, o.conn.Model(&tables.Subscription{}).Where(queryConvertion(*whereCondition)).Updates(input.Data).Error
}
