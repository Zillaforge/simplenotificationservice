package operation

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/tables"

	"go.uber.org/zap"
)

// CountSubscriptionStatus ...
func (o Operation) CountSubscriptionStatus(input *common.CountSubscriptionStatusInput) (output *common.CountSubscriptionStatusOutput, err error) {
	// SQL example : SELECT topic_id, SUM(pending), SUM(confirmed), SUM(deleted) FROM subscription WHERE topic_id = 2 GROUP BY topic_id;

	zap.L().With(zap.String(cnt.Storage, "CountSubscriptionStatus")).Debug(cnt.StorageWork)
	result := &common.CountSubscriptionStatusOutput{}
	inputValue := queryConvertion(*input)

	if err = o.conn.Select("topic_id, SUM(pending) as count_pending, SUM(confirmed) as count_confirmed, SUM(deleted) as count_deleted").Model(&tables.Subscription{}).Where(inputValue).Group("topic_id").Find(&result).Error; err != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.Select(...).Model(...).Where(...).Group(...).Find(...).Error"),
			zap.String("table name", GetTableName(&tables.Subscription{})),
		).Error(err.Error())
		return nil, err
	}

	return &common.CountSubscriptionStatusOutput{
		CountConfirmed: result.CountConfirmed,
		CountDeleted:   result.CountDeleted,
		CountPending:   result.CountPending,
	}, err
}
