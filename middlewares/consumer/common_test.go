package consumer

import (
	"SimpleNotificationService/modules/filterpolicy"
	"SimpleNotificationService/storage/common"

	"github.com/stretchr/testify/mock"
)

const (
	mockSub      = "MOCK_SUBSCRIPTION"
	mockTopicID  = "MOCK_TOPIC_ID"
	mockProtcol  = "MOCK_PROTOCOL"
	mockEndpoint = "MOCK_ENDPOINT"
)

type mockModules struct {
	mock.Mock
	common.Operations
	filterpolicy.FilterPolicyInterface
}

func (mo mockModules) GetSubscription(input *common.GetSubscriptionInput) (output *common.GetSubscriptionOutput, err error) {
	args := mo.Called(input)

	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.GetSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.GetSubscriptionOutput), args.Get(1).(error)
	}
}

func (mo mockModules) ListSubscriptions(input *common.ListSubscriptionsInput) (output *common.ListSubscriptionsOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.ListSubscriptionsOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.ListSubscriptionsOutput), args.Get(1).(error)
	}
}

func (mo *mockModules) Eval(policyStr string, input map[string]interface{}) (pass bool, err error) {
	args := mo.Called(policyStr, input)
	if args.Get(1) != nil {
		return args.Get(0).(bool), args.Get(1).(error)
	}
	return args.Get(0).(bool), nil
}
