package deliverypolicy

import (
	cnt "SimpleNotificationService/constants"
	"fmt"
	"time"

	"go.uber.org/zap"
)

func (dp *DeliveryPolicy) GetDelayDuration(numRetried int, policy *SubscriptionDeliveryPolicy) (stage RetryStage, delay int64, err error) {
	zap.L().With(
		zap.String("deliverypolicy", "(*DeliveryPolicy).GetDelayDuration(...)"),
		zap.Int("NumRetried", numRetried),
		zap.Any("Policy", policy)).
		Debug(cnt.ModuleWork)

	if numRetried <= policy.HealthyRetryPolicy.NumNoDelayRetries {
		return ImmediateEnum, 0, nil
	} else if numRetried <= policy.HealthyRetryPolicy.NumNoDelayRetries+policy.HealthyRetryPolicy.NumMinDelayRetries {
		return PreBackoffEnum, int64(policy.HealthyRetryPolicy.MinDelayTarget) * time.Second.Milliseconds(), nil
	} else if numRetried <= policy.HealthyRetryPolicy.NumRetries-policy.HealthyRetryPolicy.NumMaxDelayRetries {
		dp := &DeliveryPolicy{}
		t, err := dp.BackoffFunction(policy)
		if err != nil {
			zap.L().With(
				zap.String("deliverypolicy", "(*DeliveryPolicy).BackoffFunction(...)"),
				zap.Any("Policy", policy)).
				Error("exec backoff function failed: " + err.Error())
			return BackoffEnum, delay, err
		}
		return BackoffEnum, t.Milliseconds(), nil
	} else if numRetried <= policy.HealthyRetryPolicy.NumRetries {
		return PostBackoffEnum, int64(policy.HealthyRetryPolicy.MaxDelayTarget) * time.Second.Milliseconds(), nil
	}

	return CompletedEnum, -1, fmt.Errorf("NumRetried out of range")
}
