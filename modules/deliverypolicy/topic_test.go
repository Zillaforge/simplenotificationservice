package deliverypolicy

import (
	cnt "SimpleNotificationService/constants"
	"testing"

	"github.com/stretchr/testify/suite"
)

type mockTopicDeliveryPolicy struct {
	suite.Suite
}

func TestTopicDeliveryPolicySuite(t *testing.T) {
	suite.Run(t, new(mockTopicDeliveryPolicy))
}

func (suite *mockTopicDeliveryPolicy) SetupTest() {

}

func (suite *mockTopicDeliveryPolicy) TestSuccessUnmarshalJSON() {
	testcases := []struct {
		Name   string
		Policy string
	}{
		{
			Name: "case 1",
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
		},
		{
			Name: "case 2",
			// valid lack "backoffFunction":"linear"
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0},
			"disableSubscriptionOverrides":false}}`,
		},
		{
			Name: "case 3",
			// valid lack "disableSubscriptionOverrides":false
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"}}}`,
		},
	}

	expected := TopicDeliveryPolicy{}
	expected.Http.DefaultHealthyRetryPolicy.NumRetries = 3
	expected.Http.DefaultHealthyRetryPolicy.NumNoDelayRetries = 0
	expected.Http.DefaultHealthyRetryPolicy.MinDelayTarget = 20
	expected.Http.DefaultHealthyRetryPolicy.MaxDelayTarget = 20
	expected.Http.DefaultHealthyRetryPolicy.NumMinDelayRetries = 0
	expected.Http.DefaultHealthyRetryPolicy.NumMaxDelayRetries = 0
	expected.Http.DefaultHealthyRetryPolicy.BackoffFunction = BackOffLinear
	expected.Http.DisableSubscriptionOverrides = false

	for _, test := range testcases {
		suite.Run(test.Name, func() {
			bValue := []byte(test.Policy)
			tdp := TopicDeliveryPolicy{}
			err := tdp.UnmarshalJSON(bValue)

			suite.Nil(err)
			suite.Equal(expected, tdp)
		})
	}
}

func (suite *mockTopicDeliveryPolicy) TestLackRequiredFieldUnmarshalJSON() {
	testcases := []struct {
		Name     string
		Policy   string
		ErrorMsg string
	}{
		{
			Name: "case 1",
			// invalid lack "http"
			Policy: `{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":26,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"disableSubscriptionOverrides":false}`,
			ErrorMsg: cnt.InvalidParameterErr,
		},
		{
			Name: "case 2",
			// invalid lack "numRetries":3
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":26,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
			ErrorMsg: cnt.InvalidParameterErr,
		},
		{
			Name: "case 3",
			// invalid lack "minDelayTarget":20
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
			ErrorMsg: cnt.InvalidParameterErr,
		},
	}

	for _, test := range testcases {
		suite.Run(test.Name, func() {
			var errMsg string
			bValue := []byte(test.Policy)
			tdp := TopicDeliveryPolicy{}
			err := tdp.UnmarshalJSON(bValue)
			if err != nil {
				errMsg = err.Error()
			}

			suite.Equal(test.ErrorMsg, errMsg)
		})
	}
}

func (suite *mockTopicDeliveryPolicy) TestFailFormatUnmarshalJSON() {
	testcases := []struct {
		Name   string
		Policy string
	}{
		{
			Name: "case 1",
			// invalid json format http"
			Policy: `{http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":26,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
		},
		{
			Name: "case 2",
			// maxDelayTarget with a string value
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":"26","numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
		},
		{
			Name: "case 3",
			// maxDelayTarget less than minDelayTarget
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":18,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
		},
		{
			Name: "case 4",
			// numRetries greater than 100
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":101,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":26,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
		},
		{
			Name: "case 5",
			// backoffFunction with unexpected value
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"hello"},"disableSubscriptionOverrides":false}}`,
		},
		{
			Name: "case 6",
			// disallowed field "test":"aaa"
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear","test":"aaa"},"disableSubscriptionOverrides":false}}`,
		},
	}

	for _, test := range testcases {
		suite.Run(test.Name, func() {
			bValue := []byte(test.Policy)
			tdp := TopicDeliveryPolicy{}
			err := tdp.UnmarshalJSON(bValue)

			suite.NotNil(err)
		})
	}
}

func (suite *mockTopicDeliveryPolicy) TestSuccessValid() {
	testcases := []struct {
		Name   string
		Policy string
	}{
		{
			Name: "case 1",
			Policy: `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,
			"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,
			"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`,
		},
		{
			Name:   "case 2",
			Policy: `{}`,
		},
	}

	for _, test := range testcases {
		suite.Run(test.Name, func() {
			bValue := []byte(test.Policy)
			tdp := TopicDeliveryPolicy{}
			err := tdp.Valid(bValue)

			suite.Nil(err)
		})
	}
}
