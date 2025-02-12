package sns

import (
	"SimpleNotificationService/controller"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockTagResource struct {
	tests.BaseSuite
}

func TestTagResourceSuite(t *testing.T) {
	s := &mockTagResource{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockTagResource) TestSuccess() {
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
	err := s.TagResource(&TagResourceInput{
		InputBase: InputBase{BaseInfo: BaseInfo{ProjectID: projectID}},
		TopicName: topicName,
		Tags: []controller.TagEntity{
			{
				Key:   "MOCK_KEY_1",
				Value: "MOCK_VALUE_1",
			},
			{
				Key:   "MOCK_KEY_2",
				Value: "MOCK_VALUE_2",
			},
		},
	})
	assert.Nil(m.T(), err)
}

func (m *mockTagResource) TestDuplicateTags() {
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
	err := s.TagResource(&TagResourceInput{
		InputBase: InputBase{BaseInfo: BaseInfo{ProjectID: projectID}},
		TopicName: topicName,
		Tags: []controller.TagEntity{
			{
				Key:   "MOCK_KEY_1",
				Value: "MOCK_VALUE_1",
			},
			{
				Key:   "MOCK_KEY_1",
				Value: "MOCK_VALUE_2",
			},
		},
	})
	assert.Equal(m.T(), "Invalid parameter: Duplicated keys are not allowed", err.Error())
}
