package sns

import (
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage/common"
)

func (mo mockOperations) GetSubscription(input *common.GetSubscriptionInput) (output *common.GetSubscriptionOutput, err error) {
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

func (mo mockOperations) GetTopic(input *common.GetTopicInput) (output *common.GetTopicOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.GetTopicOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.GetTopicOutput), args.Get(1).(error)
	}
}

func (m mockOperations) SendConfirmMessage(input *mqOps.SendConfirmMessageInput) (resp *mqOps.SNSResponse, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*mqOps.SNSResponse), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*mqOps.SNSResponse), args.Get(1).(error)
	}
}

func (mo mockOperations) CheckTopic(input *common.CheckTopicInput) (output *common.CheckTopicOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.CheckTopicOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.CheckTopicOutput), args.Get(1).(error)
	}
}

func (mo mockOperations) CreateTopic(input *common.CreateTopicInput) (output *common.CreateTopicOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.CreateTopicOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.CreateTopicOutput), args.Get(1).(error)
	}
}
