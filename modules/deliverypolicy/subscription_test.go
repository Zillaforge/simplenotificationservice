package deliverypolicy

import (
	cnt "SimpleNotificationService/constants"
	"testing"

	"github.com/stretchr/testify/suite"
)

type mockSubscriptionDeliveryPolicy struct {
	suite.Suite
}

func TestSubscriptionDeliveryPolicySuite(t *testing.T) {
	suite.Run(t, new(mockSubscriptionDeliveryPolicy))
}

func (suite *mockSubscriptionDeliveryPolicy) SetupTest() {

}

func (suite *mockSubscriptionDeliveryPolicy) TestSuccessUnmarshalJSON() {
	testcases := []struct {
		Name   string
		Policy string
	}{
		{
			Name: "case 1",
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"throttlePolicy":{"maxReceivesPerSecond":1}}`,
		},
		{
			Name: "case 2",
			// valid lack "backoffFunction":"linear"
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0},"throttlePolicy":{"maxReceivesPerSecond":1}}`,
		},
		{
			Name: "case 3",
			// valid lack "throttlePolicy":{"maxReceivesPerSecond":1}
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0},"throttlePolicy":{}}`,
		},
		{
			Name: "case 4",
			// valid lack "throttlePolicy":{"maxReceivesPerSecond":1}
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0}}`,
		},
	}

	expected := SubscriptionDeliveryPolicy{}
	expected.HealthyRetryPolicy.NumRetries = 3
	expected.HealthyRetryPolicy.NumNoDelayRetries = 0
	expected.HealthyRetryPolicy.MinDelayTarget = 20
	expected.HealthyRetryPolicy.MaxDelayTarget = 20
	expected.HealthyRetryPolicy.NumMinDelayRetries = 0
	expected.HealthyRetryPolicy.NumMaxDelayRetries = 0
	expected.HealthyRetryPolicy.BackoffFunction = BackOffLinear

	expected.ThrottlePolicy = SubscriptionDeliveryPolicy{ThrottlePolicy: &struct {
		MaxReceivesPerSecond int "json:\"maxReceivesPerSecond,omitempty\""
	}{}}.ThrottlePolicy
	expected.ThrottlePolicy.MaxReceivesPerSecond = 1

	tdp := SubscriptionDeliveryPolicy{ThrottlePolicy: &struct {
		MaxReceivesPerSecond int "json:\"maxReceivesPerSecond,omitempty\""
	}{}}

	for _, test := range testcases {
		suite.Run(test.Name, func() {
			bValue := []byte(test.Policy)

			err := tdp.UnmarshalJSON(bValue)

			suite.Nil(err)
			suite.Equal(expected, tdp)
		})
	}
}

func (suite *mockSubscriptionDeliveryPolicy) TestLackRequiredFieldUnmarshalJSON() {
	testcases := []struct {
		Name     string
		Policy   string
		ErrorMsg string
	}{
		{
			Name: "case 1",
			// invalid lack "numRetries":3
			Policy: `{"healthyRetryPolicy":{"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":26,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"}}`,
			ErrorMsg: cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :HealthyRetryPolicy.NumRetries must be specified",
		},
		{
			Name: "case 2",
			// invalid lack "MinDelayTarget":20
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"}}`,
			ErrorMsg: cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :HealthyRetryPolicy.MinDelayTarget must be specified",
		},
		{
			Name: "case 3",
			// invalid lack "MaxDelayTarget":20
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"}}`,
			ErrorMsg: cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :HealthyRetryPolicy.MaxDelayTarget must be specified",
		},
		{
			Name: "case 4",
			// invalid lack "healthyRetryPolicy"
			Policy:   `{}`,
			ErrorMsg: cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :HealthyRetryPolicy is nil",
		},
		{
			Name: "case 5",
			// maxReceivesPerSecond<1
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"throttlePolicy":{"maxReceivesPerSecond":0}}`,

			ErrorMsg: cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :throttlePolicy.MaxReceivesPerSecond must be >= 1",
		},
	}

	for _, test := range testcases {
		suite.Run(test.Name, func() {
			var errMsg string
			bValue := []byte(test.Policy)
			tdp := SubscriptionDeliveryPolicy{}
			err := tdp.UnmarshalJSON(bValue)
			if err != nil {
				errMsg = err.Error()
			}

			suite.Equal(test.ErrorMsg, errMsg)
		})
	}
}

func (suite *mockSubscriptionDeliveryPolicy) TestFailFormatUnmarshalJSON() {
	testcases := []struct {
		Name   string
		Policy string
	}{
		{
			Name: "case 1",
			// maxDelayTarget with a string value
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":"26","numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"}}`,
		},
		{
			Name: "case 2",
			// maxDelayTarget less than minDelayTarget
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":18,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"}}`,
		},
		{
			Name: "case 3",
			// numRetries greater than 100
			Policy: `{"healthyRetryPolicy":{"numRetries":101,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":26,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"}}`,
		},
		{
			Name: "case 4",
			// backoffFunction with unexpected value
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"hello"}}`,
		},
		{
			Name: "case 5",
			// disallowed field "test":"aaa"
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear","test":"aaa"}}`,
		},
	}

	for _, test := range testcases {
		suite.Run(test.Name, func() {
			bValue := []byte(test.Policy)
			tdp := SubscriptionDeliveryPolicy{}
			err := tdp.UnmarshalJSON(bValue)

			suite.NotNil(err)
		})
	}
}

func (suite *mockSubscriptionDeliveryPolicy) TestSuccessValid() {
	testcases := []struct {
		Name   string
		Policy string
	}{
		{
			Name: "case 1",
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"}}`,
		},
		{
			//  "throttlePolicy":{"maxReceivesPerSecond":5}
			Name: "case 2",
			Policy: `{"healthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"throttlePolicy":{"maxReceivesPerSecond":5}}`,
		},
		{
			Name:   "case 3",
			Policy: `{}`,
		},
	}

	for _, test := range testcases {
		suite.Run(test.Name, func() {
			bValue := []byte(test.Policy)
			tdp := SubscriptionDeliveryPolicy{}
			err := tdp.Valid(bValue)

			suite.Nil(err)
		})
	}
}

func (suite *mockSubscriptionDeliveryPolicy) TestGetSubscriptionEffectiveDeliveryPolicy() {
	subPolicy := "{\"healthyRetryPolicy\": {\"minDelayTarget\": 2,\"maxDelayTarget\": 20,\"numRetries\": 10,\"numNoDelayRetries\": 2,\"numMinDelayRetries\": 2,\"numMaxDelayRetries\": 2,\"backoffFunction\": \"linear\"},\"throttlePolicy\": {\"maxReceivesPerSecond\": 10}}"
	topicEffectiveDeliveryPolicy := "{\"http\": {\"defaultHealthyRetryPolicy\": {\"minDelayTarget\": 1,\"maxDelayTarget\": 30,\"numRetries\": 20,\"numMaxDelayRetries\": 2,\"numNoDelayRetries\": 5,\"numMinDelayRetries\": 5,\"backoffFunction\": \"linear\"},\"disableSubscriptionOverrides\": true}}"
	topicPolicy := "{\"healthyRetryPolicy\": {\"minDelayTarget\": 1,\"maxDelayTarget\": 30,\"numRetries\": 20,\"numNoDelayRetries\": 5,\"numMinDelayRetries\": 5,\"numMaxDelayRetries\": 2,\"backoffFunction\": \"linear\"},\"throttlePolicy\": {\"maxReceivesPerSecond\": 10}}"
	sdp := SubscriptionDeliveryPolicy{}
	sedp, err := sdp.GetSubscriptionEffectiveDeliveryPolicy(subPolicy, topicEffectiveDeliveryPolicy)

	suite.Nil(err)
	suite.Equal(topicPolicy, sedp)
}
