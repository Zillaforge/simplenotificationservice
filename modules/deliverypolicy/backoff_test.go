package deliverypolicy

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type mockBackoffFunc struct {
	suite.Suite
}

func TestBackoffFuncSuite(t *testing.T) {
	suite.Run(t, new(mockBackoffFunc))
}

func (suite *mockBackoffFunc) SetupTest() {}

func (suite *mockBackoffFunc) TestCalculateBackoffIndex() {
	dp := DeliveryPolicy{}

	sub := &SubscriptionDeliveryPolicy{}
	sub.HealthyRetryPolicy.NumRetries = 20
	sub.HealthyRetryPolicy.NumNoDelayRetries = 5
	sub.HealthyRetryPolicy.NumMinDelayRetries = 3
	sub.HealthyRetryPolicy.NumMaxDelayRetries = 3
	idx := dp.CalculateBackoffIndex(sub)

	suite.Equal(9, idx)
}

func (suite *mockBackoffFunc) TestBackoffFunction() {
	dp := DeliveryPolicy{}

	sub := &SubscriptionDeliveryPolicy{}
	sub.HealthyRetryPolicy.NumRetries = 20
	sub.HealthyRetryPolicy.NumNoDelayRetries = 5
	sub.HealthyRetryPolicy.NumMinDelayRetries = 3
	sub.HealthyRetryPolicy.NumMaxDelayRetries = 3
	sub.HealthyRetryPolicy.BackoffFunction = BackOffLinear
	sub.HealthyRetryPolicy.MaxDelayTarget = 30
	sub.HealthyRetryPolicy.MinDelayTarget = 2

	delay, err := dp.BackoffFunction(sub)

	suite.Nil(err)
	suite.Equal(time.Duration(3*time.Second), delay)
}

func (suite *mockBackoffFunc) TestBackoffFunctionWithInvalidBackoffFunc() {
	dp := DeliveryPolicy{}

	sub := &SubscriptionDeliveryPolicy{}
	sub.HealthyRetryPolicy.NumRetries = 20
	sub.HealthyRetryPolicy.NumNoDelayRetries = 5
	sub.HealthyRetryPolicy.NumMinDelayRetries = 3
	sub.HealthyRetryPolicy.NumMaxDelayRetries = 3
	sub.HealthyRetryPolicy.BackoffFunction = BackOffGeometric
	sub.HealthyRetryPolicy.MaxDelayTarget = 30
	sub.HealthyRetryPolicy.MinDelayTarget = 2

	delay, err := dp.BackoffFunction(sub)

	suite.Equal("invalid backoff function: geometric", err.Error())
	suite.Equal(time.Duration(0), delay)
}
