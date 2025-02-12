package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/views"
)

// CountTopicJoinSubscription ...
func (o Operation) CountTopicJoinSubscription(input *common.CountTopicJoinSubscriptionInput) (output *common.CountTopicJoinSubscriptionOutput, err error) {
	var count int64
	if err = o.conn.Model(&views.TopicJoinSubscription{}).Where(queryConvertion(*input)).Count(&count).Error; err != nil {
		return nil, err
	}
	return &common.CountTopicJoinSubscriptionOutput{
		Count: count,
	}, err
}
