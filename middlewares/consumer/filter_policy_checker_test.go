package consumer

import (
	"SimpleNotificationService/modules/filterpolicy"
	"SimpleNotificationService/modules/msgqueue"
	"SimpleNotificationService/storage/common"
	"fmt"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockFilterPolicyChecker struct {
	tests.BaseSuite
}

func TestFilterPolicyChecker(t *testing.T) {
	s := &mockFilterPolicyChecker{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockFilterPolicyChecker) SetupTest() {}

func (m *mockFilterPolicyChecker) TestValidMessageAttribute() {
	c := &msgqueue.Context{}
	c.SetTarget(mockSub)
	c.Set(mockSub, &common.SubscriptionInfo{})
	mockmod := &mockModules{}
	mockmod.On("Eval", mock.Anything, mock.Anything).Return(true, nil)
	filterpolicy.ReplaceGlobal(mockmod)

	err := FilterPolicyChecker(1)(c)

	m.Nil(err)
}

func (m *mockFilterPolicyChecker) TestInvalidMessageAttribute() {
	c := &msgqueue.Context{}
	c.SetTarget(mockSub)
	c.Set(mockSub, &common.SubscriptionInfo{})
	mockmod := &mockModules{}
	mockmod.On("Eval", mock.Anything, mock.Anything).Return(false, nil)
	filterpolicy.ReplaceGlobal(mockmod)

	err := FilterPolicyChecker(1)(c)

	m.Equal("message attributes not match", err.Error())
}

func (m *mockFilterPolicyChecker) TestTargetNotExist() {
	c := &msgqueue.Context{}

	err := FilterPolicyChecker(1)(c)

	m.Equal("subscription not found", err.Error())
}

func (m *mockFilterPolicyChecker) TestEvalfailed() {
	c := &msgqueue.Context{}
	c.SetTarget(mockSub)
	c.Set(mockSub, &common.SubscriptionInfo{})
	mockmod := &mockModules{}
	mockmod.On("Eval", mock.Anything, mock.Anything).Return(false, fmt.Errorf("internal server error"))
	filterpolicy.ReplaceGlobal(mockmod)

	err := FilterPolicyChecker(1)(c)

	m.Equal("internal server error", err.Error())
}
