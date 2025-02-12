package operation

import (
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
)

func (m *msgqueueOperation) TestResendMessageSuccessful() {
	output, err := mqOps.ResendMessage(&mqOps.ResendMessageInput{
		Header: &mqOps.ResendMessageHeader{
			TopicID:          mockTopicID,
			SubscriptionID:   mockSubscriptionID,
			EmailSubject:     mockSobject,
			MessageStructure: mockMessageStructure,
			SenderID:         mockUser,
			MsgAttrsStr:      mockMessageAttributes,
			RequestID:        mockRequestID,
		},
		Body: []byte(mockMessage),
	})
	m.Nil(err)
	m.NotNil(output)
}
