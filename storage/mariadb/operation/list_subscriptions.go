package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"
)

// ListSubscriptions ...
func (o Operation) ListSubscriptions(input *common.ListSubscriptionsInput) (output *common.ListSubscriptionsOutput, err error) {
	limit, offset := -1, 0
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}
	output = &common.ListSubscriptionsOutput{}
	whereCondition := &common.ListSubscriptionsInput{TopicID: input.TopicID, Confirmed: input.Confirmed}
	if err = o.conn.Model(&tables.Subscription{}).Limit(limit).Offset(offset).Where(queryConvertion(*whereCondition)).Find(&output.Subscriptions).Error; err != nil {
		return nil, err
	}
	return output, nil
}
