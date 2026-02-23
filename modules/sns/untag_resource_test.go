package sns

import (
	"SimpleNotificationService/controller"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockUntagResource struct {
	tests.BaseSuite
}

func TestUntagResourceSuite(t *testing.T) {
	s := &mockUntagResource{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockUntagResource) TestUntagResourceSuccessful() {
	mockOp := mockOperations{}
	projectID := "MOCK_PROJECTID"
	topicID := "MOCK_TOPIC_ID"
	topicName := "MOCK_TOPIC_NAME"

	// define storage GetTopic
	dbGetTopicOutput := &common.GetTopicOutput{
		ID:        topicID,
		Name:      topicName,
		ProjectID: projectID,
		Tag:       []byte("{}"),
	}
	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &projectID, Name: &topicName}).Return(dbGetTopicOutput, nil)

	// define storage UpdateTopic
	mockOp.On("UpdateTopic", mock.Anything).Return(&common.UpdateTopicOutput{}, nil)

	// define storage provider
	storage.Replace(storage.Provider{Op: mockOp})

	s := SNS{}
	err := s.UntagResource(&UntagResourceInput{
		InputBase: InputBase{BaseInfo: BaseInfo{ProjectID: projectID}},
		TopicName: topicName,
		TagKeys: []controller.TagKeyEntity{
			{
				Key: "MOCK_KEY_1",
			},
			{
				Key: "MOCK_KEY_2",
			},
		},
	})
	assert.Nil(m.T(), err)
}
