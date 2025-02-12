package arn

import (
	"SimpleNotificationService/constants"
	"testing"

	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockParseSubscriptionArn struct {
	tests.BaseSuite
}

func (suite *mockParseSubscriptionArn) SetupSuite() {
	Init("arn", "aws", "sns", "default")
}

func TestParseSubscriptionArn(t *testing.T) {
	s := &mockParseSubscriptionArn{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockParseSubscriptionArn) TestSuccessParseSubscriptionArn() {
	arn, err := ParseSubscriptionArn("arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID")

	m.Equal("MOCK_SUBSCRIPTION_ID", arn.SubscriptionID)
	m.Equal(nil, err)
}

func (m *mockParseSubscriptionArn) TestEmptySubscriptionID() {
	_, err := ParseSubscriptionArn("arn:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:")

	m.Contains(err.Error(), constants.ArnFormatErr)
}

func (m *mockParseSubscriptionArn) TestErrorSubscriptionArn() {
	_, err := ParseSubscriptionArn("MOCK_ARN:aws:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID")

	m.Contains(err.Error(), constants.ArnFormatErr)
}

func (m *mockParseSubscriptionArn) TestErrorSubscriptionPartition() {
	_, err := ParseSubscriptionArn("arn:awsA:sns:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID")

	m.Contains(err.Error(), constants.ArnFormatErr)
}

func (m *mockParseSubscriptionArn) TestErrorSubscriptionService() {
	_, err := ParseSubscriptionArn("arn:aws:MOCK_SERVICE:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME:MOCK_SUBSCRIPTION_ID")

	m.Contains(err.Error(), constants.ArnFormatErr)
}
