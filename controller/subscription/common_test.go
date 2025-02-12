package subscription

import (
	"SimpleNotificationService/modules/sns"

	"github.com/stretchr/testify/mock"
)

type mockModules struct {
	mock.Mock
	sns.SNSInterface
}

func (m mockModules) ConfirmSubscription(input *sns.ConfirmSubscriptionInput) (output *sns.ConfirmSubscriptionOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.ConfirmSubscriptionOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.ConfirmSubscriptionOutput), args.Get(1).(error)
	}
}

func (m mockModules) Subscribe(input *sns.SubscribeInput) (output *sns.SubscribeOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.SubscribeOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.SubscribeOutput), args.Get(1).(error)
	}
}

func (m mockModules) Unsubscribe(input *sns.UnsubscribeInput) (err error) {
	args := m.Called(input)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(error)
}
