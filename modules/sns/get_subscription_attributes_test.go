package sns

import (
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/datatypes"
	"github.com/Zillaforge/toolkits/mviper"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockGetSubscriptionAttributes struct {
	tests.BaseSuite
}

func TestGetSubscriptionAttributesSuite(t *testing.T) {
	s := &mockGetSubscriptionAttributes{}
	s.Origin = s
	suite.Run(t, s)
}

func (suite *mockGetSubscriptionAttributes) SetupSuite() {
	mviper.Set("policy.subscription_delivery_policy", []byte(`{"healthyRetryPolicy":{"minDelayTarget":20,"maxDelayTarget":20,"numRetries":3,"numMaxDelayRetries":0,"numNoDelayRetries":0,"numMinDelayRetries":0,"backoffFunction":"linear"},"sicklyRetryPolicy":null,"throttlePolicy":null,"guaranteed":false}`))
}

func (m *mockGetSubscriptionAttributes) TestGetSubscriptionAttributesSuccess() {
	mockOp := mockOperations{}
	projectID := "MOCK_PROJECT_ID"
	user := "MOCK_USER"
	topicName := "MOCK_TOPIC_NAME"
	topicID := "MOCK_TOPIC_ID"
	topicDeliveryPolicy := `{"http":{"defaultHealthyRetryPolicy":{"numRetries":3,"numNoDelayRetries":0,"minDelayTarget":20,"maxDelayTarget":20,"numMinDelayRetries":0,"numMaxDelayRetries":0,"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`
	subcriptionID := "MOCK_SUBSCRIPTION_ID"
	mockPolicy := `{}`
	subscriptionDeliveryPolicy := `{"healthyRetryPolicy":{"minDelayTarget":20,"maxDelayTarget":20,"numRetries":3,"numMaxDelayRetries":0,"numNoDelayRetries":0,"numMinDelayRetries":0,"backoffFunction":"linear"},"sicklyRetryPolicy":null,"throttlePolicy":null,"guaranteed":false}`

	// define GetSubscription output
	getSubcriptionOutput := &common.GetSubscriptionOutput{
		ID:                 subcriptionID,
		TopicID:            topicID,
		FilterPolicy:       datatypes.JSON([]byte(mockPolicy)),
		DeliveryPolicy:     datatypes.JSON([]byte(mockPolicy)),
		RedrivePolicy:      datatypes.JSON([]byte(mockPolicy)),
		RawMessageDelivery: false,
		Confirmed:          false,
		Pending:            false,
		Creator:            user,
	}
	mockOp.On("GetSubscription", &common.GetSubscriptionInput{ID: &subcriptionID}).Return(getSubcriptionOutput, nil)
	// define GetTopic output
	getTopicOutput := &common.GetTopicOutput{
		ID:             topicID,
		Name:           topicName,
		DeliveryPolicy: datatypes.JSON([]byte(topicDeliveryPolicy)),
	}
	mockOp.On("GetTopic", &common.GetTopicInput{ProjectID: &projectID, ID: &topicID}).Return(getTopicOutput, nil)

	// define storage provider
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	inputbase := InputBase{BaseInfo: BaseInfo{ProjectID: projectID}}
	getSubscriptionAttributesOutput, err := s.GetSubscriptionAttributes(&GetSubscriptionAttributesInput{InputBase: inputbase, SubscriptionID: subcriptionID})
	exptSubscriptionAttributes := &GetSubscriptionAttributesOutput{}
	exptSubscriptionAttributes.Attributes.ConfirmationWasAuthenticated = "false"
	exptSubscriptionAttributes.Attributes.PendingConfirmation = "false"
	exptSubscriptionAttributes.Attributes.DeliveryPolicy = mockPolicy
	exptSubscriptionAttributes.Attributes.FilterPolicy = mockPolicy
	exptSubscriptionAttributes.Attributes.Owner = user
	exptSubscriptionAttributes.Attributes.RawMessageDelivery = "false"
	exptSubscriptionAttributes.Attributes.RedrivePolicy = mockPolicy
	exptSubscriptionAttributes.Attributes.SubscriptionID = subcriptionID
	exptSubscriptionAttributes.Attributes.TopicName = topicName
	exptSubscriptionAttributes.Attributes.EffectiveDeliveryPolicy = subscriptionDeliveryPolicy

	assert.Equal(m.T(), exptSubscriptionAttributes, getSubscriptionAttributesOutput)
	assert.Nil(m.T(), err)
}

func (m *mockGetSubscriptionAttributes) TestSubcriptionNotExist() {
	mockOp := mockOperations{}
	subcriptionID := "MOCK_SUBSCRIPTION_ID"

	// suppose subscription does not exist, return ID is empty string
	mockOp.On("GetSubscription", &common.GetSubscriptionInput{ID: &subcriptionID}).Return(nil, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})

	s := SNS{}
	_, err := s.GetSubscriptionAttributes(&GetSubscriptionAttributesInput{SubscriptionID: subcriptionID})
	assert.EqualError(m.T(), err, "subscription does not exist")
}
