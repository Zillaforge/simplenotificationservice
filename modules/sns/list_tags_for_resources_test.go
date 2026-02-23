package sns

import (
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockListTagsForResources struct {
	tests.BaseSuite
}

func TestListTagsForResourcesSuite(t *testing.T) {
	s := &mockListTagsForResources{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockListTagsForResources) TestListTagsForResourcesSuccess() {
	mockOp := mockOperations{}
	mockProjectID := "mockProjectID"
	mockTopicName := "mockTopicName"
	mockTopic := "mockTopic"
	mockOp.On("GetTopic", &common.GetTopicInput{
		ProjectID: &mockProjectID,
		Name:      &mockTopicName}).Return(&common.GetTopicOutput{
		ID:  mockTopic,
		Tag: []byte("[{\"Key\":\"keyA\", \"Value\":\"valueA\"}, {\"Key\":\"keyB\", \"Value\":\"valueB\"}]"),
	}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := &SNS{}
	output, err := s.ListTagsForResources(&ListTagsForResourcesInput{
		InputBase: InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}},
		TopicName: mockTopicName})
	m.NotNil(output)
	m.Nil(err)
	expectedListTagsForResourcesOutput := &ListTagsForResourcesOutput{
		Tags: []ctl.TagEntity{
			{Key: "keyA", Value: "valueA"},
			{Key: "keyB", Value: "valueB"}},
	}
	m.EqualValues(expectedListTagsForResourcesOutput, output)
}

func (m *mockListTagsForResources) TestTopicNotExist() {
	mockOp := mockOperations{}
	mockProjectID := "mockProjectID"
	mockTopicName := "mockTopicName"
	mockOp.On("GetTopic", &common.GetTopicInput{
		ProjectID: &mockProjectID,
		Name:      &mockTopicName}).Return(nil, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	s := &SNS{}
	output, err := s.ListTagsForResources(&ListTagsForResourcesInput{
		InputBase: InputBase{BaseInfo: BaseInfo{ProjectID: mockProjectID}},
		TopicName: mockTopicName})
	m.Nil(output)
	m.NotNil(err)
	m.EqualError(err, fmt.Sprintf(_topicNotExistError, mockTopicName, mockProjectID))
}
