package operation

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/views"
)

// ListTopicJoinSubscription ...
func (o Operation) ListTopicJoinSubscription(input *common.ListTopicJoinSubscriptionInput) (output *common.ListTopicJoinSubscriptionOutput, err error) {
	limit := -1
	offset := 0
	// set the default list all
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}
	output = &common.ListTopicJoinSubscriptionOutput{}
	whereCondition := &common.ListTopicJoinSubscriptionInput{ProjectID: input.ProjectID}
	if err = o.conn.Model(&views.TopicJoinSubscription{}).Limit(limit).Offset(offset).Where(queryConvertion(*whereCondition)).Find(&output.TopicJoinSubscriptionInfos).Error; err != nil {
		return nil, err
	}
	return output, nil
}
