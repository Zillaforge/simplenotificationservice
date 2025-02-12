package sns

import (
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"pegasus-cloud.com/aes/toolkits/mviper"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockGetTopicAttributes struct {
	tests.BaseSuite
}

func (mo mockOperations) CountSubscriptionStatus(input *common.CountSubscriptionStatusInput) (output *common.CountSubscriptionStatusOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*common.CountSubscriptionStatusOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*common.CountSubscriptionStatusOutput), args.Get(1).(error)
	}
}

func TestGetTopicAttributesSuite(t *testing.T) {
	s := &mockGetTopicAttributes{}
	s.Origin = s
	suite.Run(t, s)
}

func (suite *mockGetTopicAttributes) SetupSuite() {
	mviper.Set("policy.topic_delivery_policy", []byte(`{"http":{"defaultHealthyRetryPolicy":{"minDelayTarget":20,"maxDelayTarget":20,"numRetries":3,"numMaxDelayRetries":0,"numNoDelayRetries":0,"numMinDelayRetries":0,"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`))
}

func (m *mockGetTopicAttributes) TestSuccess() {
	mockOp := mockOperations{}
	projectID := "MOCK_PROJECT_ID"
	topicName := "MOCK_TOPIC_NAME"
	topicID := "MOCK_TOPIC_ID"

	// define GetTopic
	getTopicOutput := &common.GetTopicOutput{
		ID:             topicID,
		Name:           topicName,
		Creator:        "",
		ProjectID:      projectID,
		Tag:            []byte("{}"),
		KmsMasterKeyID: "",
		DisplayName:    "",
		DeliveryPolicy: []byte("{}"),
		Policy:         []byte("{}"),
		Certificate:    "",
		PrivateKey:     "",
	}
	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &projectID, Name: &topicName}).Return(getTopicOutput, nil)

	// define CountSubscriptionStatus
	mockOp.On("CountSubscriptionStatus", &common.CountSubscriptionStatusInput{TopicID: &topicID}).Return(&common.CountSubscriptionStatusOutput{
		CountConfirmed: 1,
		CountDeleted:   2,
		CountPending:   3,
	}, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: projectID}}
	result, err := s.GetTopicAttributes(&GetTopicAttributesInput{InputBase: inputbase, TopicName: topicName})
	exptListTopics := &GetTopicAttributesOutput{
		TopicName: topicName,
		Attributes: AttributesInfo{
			DeliveryPolicy:          nil,
			DisplayName:             "",
			Owner:                   "",
			Policy:                  "{}",
			SubscriptionsConfirmed:  strconv.Itoa(1),
			SubscriptionsDeleted:    strconv.Itoa(2),
			SubscriptionsPending:    strconv.Itoa(3),
			TopicArn:                "::::MOCK_PROJECT_ID:MOCK_TOPIC_NAME",
			EffectiveDeliveryPolicy: string([]byte(`{"http":{"defaultHealthyRetryPolicy":{"minDelayTarget":20,"maxDelayTarget":20,"numRetries":3,"numMaxDelayRetries":0,"numNoDelayRetries":0,"numMinDelayRetries":0,"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`)),
			KmsMasterKeyId:          new(string),
		},
	}
	assert.Equal(m.T(), exptListTopics, result)
	assert.Nil(m.T(), err)
}

func (m *mockGetTopicAttributes) TestTopicNotExist() {
	mockOp := mockOperations{}
	projectID := "MOCK_PROJECT_ID"
	topicName := "MOCK_TOPIC_NAME"

	// define GetTopic, 假設找不到資料
	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &projectID, Name: &topicName}).Return(nil, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: projectID}}
	_, err := s.GetTopicAttributes(&GetTopicAttributesInput{InputBase: inputbase, TopicName: topicName})
	assert.EqualError(m.T(), err, "topic is not exist")
}
