package operation

import (
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
)

func (m *msgqueueOperation) TestSendMessageSuccessful() {
	output, err := mqOps.SendMessage(&mqOps.SendMessageInput{

		Header: &mqOps.SendMessageHeader{
			TopicID:          mockTopicID,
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
