package deliverypolicy

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type mockRetryDuration struct {
	suite.Suite
}

func TestRetryDurationSuite(t *testing.T) {
	suite.Run(t, new(mockRetryDuration))
}

func (suite *mockRetryDuration) SetupTest() {}

func (suite *mockRetryDuration) TestGetDelayDurationInImmediateStage() {
	dp := DeliveryPolicy{}

	sub := &SubscriptionDeliveryPolicy{}
	sub.HealthyRetryPolicy.NumRetries = 20
	sub.HealthyRetryPolicy.NumNoDelayRetries = 5
	sub.HealthyRetryPolicy.NumMinDelayRetries = 3
	sub.HealthyRetryPolicy.NumMaxDelayRetries = 3
	sub.HealthyRetryPolicy.BackoffFunction = BackOffLinear
	sub.HealthyRetryPolicy.MaxDelayTarget = 30
	sub.HealthyRetryPolicy.MinDelayTarget = 2

	stage, delay, err := dp.GetDelayDuration(1, sub)

	suite.Nil(err)
	suite.Equal(ImmediateEnum, stage)
	suite.Equal(int64(0), delay)
}

func (suite *mockRetryDuration) TestGetDelayDurationInPreBackoffStage() {
	dp := DeliveryPolicy{}

	sub := &SubscriptionDeliveryPolicy{}
	sub.HealthyRetryPolicy.NumRetries = 20
	sub.HealthyRetryPolicy.NumNoDelayRetries = 5
	sub.HealthyRetryPolicy.NumMinDelayRetries = 3
	sub.HealthyRetryPolicy.NumMaxDelayRetries = 3
	sub.HealthyRetryPolicy.BackoffFunction = BackOffLinear
	sub.HealthyRetryPolicy.MaxDelayTarget = 30
	sub.HealthyRetryPolicy.MinDelayTarget = 2

	stage, delay, err := dp.GetDelayDuration(6, sub)

	suite.Nil(err)
	suite.Equal(PreBackoffEnum, stage)
	suite.Equal(int64(sub.HealthyRetryPolicy.MinDelayTarget)*time.Second.Milliseconds(), delay)
}

func (suite *mockRetryDuration) TestGetDelayDurationInBackoffStage() {
	dp := DeliveryPolicy{}

	sub := &SubscriptionDeliveryPolicy{}
	sub.HealthyRetryPolicy.NumRetries = 20
	sub.HealthyRetryPolicy.NumNoDelayRetries = 5
	sub.HealthyRetryPolicy.NumMinDelayRetries = 3
	sub.HealthyRetryPolicy.NumMaxDelayRetries = 3
	sub.HealthyRetryPolicy.BackoffFunction = BackOffLinear
	sub.HealthyRetryPolicy.MaxDelayTarget = 30
	sub.HealthyRetryPolicy.MinDelayTarget = 2

	stage, delay, err := dp.GetDelayDuration(9, sub)

	suite.Nil(err)
	suite.Equal(BackoffEnum, stage)
	suite.Equal(time.Duration(3*time.Second).Milliseconds(), delay)
}

func (suite *mockRetryDuration) TestGetDelayDurationInBackoffStageWithInvalidBackoffFunc() {
	dp := DeliveryPolicy{}

	sub := &SubscriptionDeliveryPolicy{}
	sub.HealthyRetryPolicy.NumRetries = 20
	sub.HealthyRetryPolicy.NumNoDelayRetries = 5
	sub.HealthyRetryPolicy.NumMinDelayRetries = 3
	sub.HealthyRetryPolicy.NumMaxDelayRetries = 3
	sub.HealthyRetryPolicy.BackoffFunction = BackOffGeometric
	sub.HealthyRetryPolicy.MaxDelayTarget = 30
	sub.HealthyRetryPolicy.MinDelayTarget = 2

	stage, delay, err := dp.GetDelayDuration(9, sub)

	suite.Equal("invalid backoff function: geometric", err.Error())
	suite.Equal(BackoffEnum, stage)
	suite.Equal(int64(0), delay)
}

func (suite *mockRetryDuration) TestGetDelayDurationInPostBackoffStage() {
	dp := DeliveryPolicy{}

	sub := &SubscriptionDeliveryPolicy{}
	sub.HealthyRetryPolicy.NumRetries = 20
	sub.HealthyRetryPolicy.NumNoDelayRetries = 5
	sub.HealthyRetryPolicy.NumMinDelayRetries = 3
	sub.HealthyRetryPolicy.NumMaxDelayRetries = 3
	sub.HealthyRetryPolicy.BackoffFunction = BackOffLinear
	sub.HealthyRetryPolicy.MaxDelayTarget = 30
	sub.HealthyRetryPolicy.MinDelayTarget = 2

	stage, delay, err := dp.GetDelayDuration(18, sub)

	suite.Nil(err)
	suite.Equal(PostBackoffEnum, stage)
	suite.Equal(int64(sub.HealthyRetryPolicy.MaxDelayTarget)*time.Second.Milliseconds(), delay)
}

func (suite *mockRetryDuration) TestGetDelayDurationInCompletedStage() {
	dp := DeliveryPolicy{}

	sub := &SubscriptionDeliveryPolicy{}
	sub.HealthyRetryPolicy.NumRetries = 20
	sub.HealthyRetryPolicy.NumNoDelayRetries = 5
	sub.HealthyRetryPolicy.NumMinDelayRetries = 3
	sub.HealthyRetryPolicy.NumMaxDelayRetries = 3
	sub.HealthyRetryPolicy.BackoffFunction = BackOffLinear
	sub.HealthyRetryPolicy.MaxDelayTarget = 30
	sub.HealthyRetryPolicy.MinDelayTarget = 2

	stage, delay, err := dp.GetDelayDuration(21, sub)

	suite.Equal("NumRetried out of range", err.Error())
	suite.Equal(CompletedEnum, stage)
	suite.Equal(int64(-1), delay)
}
