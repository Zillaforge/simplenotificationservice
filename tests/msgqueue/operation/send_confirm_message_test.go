package operation

import (
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
)

func (m *msgqueueOperation) TestSendConfirmMessageSuccessful() {
	output, err := mqOps.SendConfirmMessage(&mqOps.SendConfirmMessageInput{
		Header: &mqOps.SendConfirmMessageHeader{
			TopicID:        mockTopicID,
			SubscriptionID: mockSubscriptionID,
			RequestID:      mockRequestID,
		},
	})
	m.Nil(err)
	m.NotNil(output)
}
