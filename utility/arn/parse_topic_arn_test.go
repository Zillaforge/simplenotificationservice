package arn

import (
	"SimpleNotificationService/constants"
	"testing"

	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockParseTopicArn struct {
	tests.BaseSuite
}

func TestParseTopicArn(t *testing.T) {
	s := &mockParseTopicArn{}
	s.Origin = s
	suite.Run(t, s)
}

func (suite *mockParseTopicArn) SetupSuite() {
	Init("arn", "aws", "sns", "default")
}

func (m *mockParseTopicArn) TestSuccessParseTopicArn() {
	arn, err := ParseTopicArn("arn:aws:sns:default:698519295917:My-Topic")

	m.Equal("698519295917", arn.ProjectID)
	m.Equal("My-Topic", arn.TopicName)

	m.Equal(nil, err)
}

func (m *mockParseTopicArn) TestEmptyTopicName() {
	_, err := ParseTopicArn("arn:aws:sns:default:698519295917:")

	m.Contains(err.Error(), constants.ArnFormatErr)
}

func (m *mockParseTopicArn) TestEmptyProjectID() {
	arn, err := ParseTopicArn("arn:aws:sns:default::My-Topic")

	m.Equal("", arn.ProjectID)
	m.Contains(err.Error(), constants.ArnFormatErr)
}

func (m *mockParseTopicArn) TestErrorArn() {
	_, err := ParseTopicArn("MOCK_ARN:aws:sns:default:698519295917:My-Topic")

	m.Contains(err.Error(), constants.ArnFormatErr)
}

func (m *mockParseTopicArn) TestErrorPartition() {
	_, err := ParseTopicArn("arn:MOCK_PARTITION!:sns:MOCK_REGION:MOCK_PROJECT_ID:MOCK_TOPIC_NAME")

	m.Contains(err.Error(), constants.ArnFormatErr)
}

func (m *mockParseTopicArn) TestErrorService() {
	_, err := ParseTopicArn("arn:aws:MOCK_SERVICE!:default:MOCK_PROJECT_ID:MOCK_TOPIC_NAME")

	m.Contains(err.Error(), constants.ArnFormatErr)
}
