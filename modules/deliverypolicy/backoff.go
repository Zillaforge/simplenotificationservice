package deliverypolicy

import (
	"fmt"
	"time"

	"go.uber.org/zap"
)

type DeliveryPolicy struct{}

func (dp *DeliveryPolicy) CalculateBackoffIndex(policy *SubscriptionDeliveryPolicy) int {
	return policy.HealthyRetryPolicy.NumRetries - policy.HealthyRetryPolicy.NumNoDelayRetries -
		policy.HealthyRetryPolicy.NumMinDelayRetries - policy.HealthyRetryPolicy.NumMaxDelayRetries
}

func (dp *DeliveryPolicy) BackoffFunction(policy *SubscriptionDeliveryPolicy) (delay time.Duration, err error) {

	backoffIdx := dp.CalculateBackoffIndex(policy)
	switch policy.HealthyRetryPolicy.BackoffFunction {
	default:
		return 0, fmt.Errorf("invalid backoff function: %s", policy.HealthyRetryPolicy.BackoffFunction)
	case BackOffLinear:
		d := (policy.HealthyRetryPolicy.MaxDelayTarget + policy.HealthyRetryPolicy.MinDelayTarget) / backoffIdx
		zap.L().With(zap.String("deliverypolicy", "BackoffFunction"),
			zap.Any("BackoffFunction", policy.HealthyRetryPolicy.BackoffFunction),
			zap.Duration("Delay", time.Duration(d)*time.Second)).Debug("Linear Function for next retry with delay")
		return time.Duration(d) * time.Second, nil
	}
}
