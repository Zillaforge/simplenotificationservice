package consumer

import (
	"SimpleNotificationService/modules/msgqueue"
	"SimpleNotificationService/modules/msgqueue/operation"
	modSub "SimpleNotificationService/modules/subscription"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"fmt"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockSubscriptionParser struct {
	tests.BaseSuite
}

func TestSubscriptionParser(t *testing.T) {
	s := &mockSubscriptionParser{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockSubscriptionParser) SetupTest() {}

func (m *mockSubscriptionParser) TestSuccessWithSubscriptionID() {
	mockmod := mockModules{}
	SubInfo := &common.GetSubscriptionOutput{ID: mockSub, TopicID: mockTopicID, Protocol: mockProtcol}
	mockmod.On("GetSubscription", mock.Anything).Return(SubInfo, nil)
	storage.Replace(storage.Provider{
		Op: mockmod,
	})
	c := &msgqueue.Context{
		EndRouteMap: make(map[string]msgqueue.EndRouteKey),
		Header: operation.SNSHeader{
			SubscriptionID: mockSub,
		},
	}
	err := SubscriptionParser(c)

	info, _ := c.Get(mockSub)
	m.Nil(err)
	m.Equal(
		msgqueue.EndRouteKey(modSub.GetSubKey(mockProtcol)),
		c.EndRouteMap[mockSub],
	)
	m.Equal(&common.SubscriptionInfo{
		ID:       mockSub,
		TopicID:  mockTopicID,
		Protocol: mockProtcol,
	}, info)
}

func (m *mockSubscriptionParser) TestSuccessWithTopicID() {
	mockmod := mockModules{}
	SubList := &common.ListSubscriptionsOutput{
		Subscriptions: []common.SubscriptionInfo{
			{
				ID:       mockSub,
				TopicID:  mockTopicID,
				Protocol: mockProtcol,
			},
		},
	}
	mockmod.On("ListSubscriptions", mock.Anything).Return(SubList, nil)
	storage.Replace(storage.Provider{
		Op: mockmod,
	})
	c := &msgqueue.Context{
		EndRouteMap: make(map[string]msgqueue.EndRouteKey),
		Header: operation.SNSHeader{
			TopicID: mockTopicID,
		},
	}
	err := SubscriptionParser(c)

	info, _ := c.Get(mockSub)
	m.Nil(err)
	m.Equal(
		msgqueue.EndRouteKey(modSub.GetSubKey(mockProtcol)),
		c.EndRouteMap[mockSub],
	)
	m.Equal(&common.SubscriptionInfo{
		ID:       mockSub,
		TopicID:  mockTopicID,
		Protocol: mockProtcol,
	}, info)
}

func (m *mockSubscriptionParser) TestGetSubscriptionInfoFailed() {
	c := &msgqueue.Context{
		EndRouteMap: make(map[string]msgqueue.EndRouteKey),
		Header: operation.SNSHeader{
			SubscriptionID: mockSub,
		},
	}

	mockmod := mockModules{}
	SubInfo := &common.GetSubscriptionOutput{ID: mockSub, TopicID: mockTopicID, Protocol: mockProtcol}
	mockmod.On("GetSubscription", mock.Anything).Return(SubInfo, fmt.Errorf("internal server error"))
	storage.Replace(storage.Provider{
		Op: mockmod,
	})

	err := SubscriptionParser(c)

	m.NotNil(err)
	m.Equal(
		fmt.Errorf("internal server error"),
		err,
	)
}

func (m *mockSubscriptionParser) TestListSubscriptionFailed() {
	c := &msgqueue.Context{
		EndRouteMap: make(map[string]msgqueue.EndRouteKey),
		Header: operation.SNSHeader{
			TopicID: mockTopicID,
		},
	}

	mockmod := mockModules{}
	SubList := &common.ListSubscriptionsOutput{
		Subscriptions: []common.SubscriptionInfo{
			{
				ID:       mockSub,
				TopicID:  mockTopicID,
				Protocol: mockProtcol,
			},
		},
	}
	mockmod.On("ListSubscriptions", mock.Anything).Return(SubList, fmt.Errorf("internal server error"))
	storage.Replace(storage.Provider{
		Op: mockmod,
	})

	err := SubscriptionParser(c)

	m.NotNil(err)
	m.Equal(
		fmt.Errorf("internal server error"),
		err,
	)
}

func (m *mockSubscriptionParser) TestGetEmptySubscriptionInfo() {
	c := &msgqueue.Context{
		EndRouteMap: make(map[string]msgqueue.EndRouteKey),
		Header: operation.SNSHeader{
			SubscriptionID: mockSub,
		},
	}

	mockmod := mockModules{}
	mockmod.On("GetSubscription", mock.Anything).Return(nil, nil)
	storage.Replace(storage.Provider{
		Op: mockmod,
	})

	err := SubscriptionParser(c)

	m.NotNil(err)
	m.Equal(
		fmt.Errorf("subscription not found"),
		err,
	)
}
