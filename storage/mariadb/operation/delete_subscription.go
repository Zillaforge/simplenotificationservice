package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
)

// DeleteSubscription ...
func (o Operation) DeleteSubscription(input *common.DeleteSubscriptionInput) (output *common.DeleteSubscriptionOutput, err error) {
	return nil, o.conn.Where("id = ?", input.ID).Delete(&tables.Subscription{}).Error
}
