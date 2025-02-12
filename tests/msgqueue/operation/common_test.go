package operation

import (
	mqExec "SimpleNotificationService/modules/msgqueue/execution"
	"testing"

	"github.com/stretchr/testify/suite"
	"pegasus-cloud.com/aes/toolkits/mviper"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

const (
	mockMessageID         = "MOCK_MESSAGE_ID"
	mockTime              = "MOCK_TIME"
	mockTopicID           = "MOCK_TOPIC"
	mockSubscriptionID    = "MOCK_SUBSCRIPTION"
	mockUser              = "MOCK_USER"
	mockProject           = "MOCK_PROJECT"
	mockSobject           = "MOCK_SUBJECT"
	mockMessage           = "MOCK_MESSAGE"
	mockMessageStructure  = "MOCK_MESSAGE_STRUCTURE"
	mockRequestID         = "MOCK_REQUEST_ID"
	mockMessageAttributes = "{\"event\": \"order_check\"}"
)

func TestMsgqueueOperationsSuite(t *testing.T) {
	s := &msgqueueOperation{}
	s.Origin = s
	suite.Run(t, s)
}

type msgqueueOperation struct {
	tests.BaseSuite
}

func (m *msgqueueOperation) SetupTest() {
	mviper.Set("message_queue.provider", "rabbitmq")
	mviper.Set("message_queue.account", "guest")
	mviper.Set("message_queue.password", "guest")
	mviper.Set("message_queue.host", "127.0.0.1:5672")
	mviper.Set("message_queue.manage_host", "127.0.0.1:15672")
	mviper.Set("message_queue.timeout", 10)
	mviper.Set("message_queue.vhost", "/")
	mviper.Set("message_queue.operation_connection_num", 2)
	mviper.Set("message_queue.consumer_connection_num", 1)
	mviper.Set("message_queue.channel_num", 2)
	mviper.Set("message_queue.replica_num", 0)
	mviper.Set("message_queue.sharding_num", 2)
	mqExec.Connect()
}
