package topic

import (
	"SimpleNotificationService/modules/sns"

	"github.com/stretchr/testify/mock"
)

type mockModules struct {
	mock.Mock
	sns.SNSInterface
}

func (m mockModules) CreateTopic(input *sns.CreateTopicInput) (output *sns.CreateTopicOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.CreateTopicOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.CreateTopicOutput), args.Get(1).(error)
	}
}

func (m mockModules) DeleteTopic(input *sns.DeleteTopicInput) (err error) {
	args := m.Called(input)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(error)
}

func (m mockModules) GetTopicAttributes(input *sns.GetTopicAttributesInput) (output *sns.GetTopicAttributesOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.GetTopicAttributesOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.GetTopicAttributesOutput), args.Get(1).(error)
	}
}

func (m mockModules) ListTopics(input *sns.ListTopicsInput) (output *sns.ListTopicsOutput, err error) {
	args := m.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.ListTopicsOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.ListTopicsOutput), args.Get(1).(error)
	}
}

func (m mockModules) SetTopicAttributes(input *sns.SetTopicAttributesInput) (err error) {
	args := m.Called(input)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(error)
}
