package utility

import (
	"testing"

	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockCertificationName struct {
	tests.BaseSuite
}

func TestCertificationName(t *testing.T) {
	s := &mockCertificationName{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockCertificationName) TestSuccessGetCertTopicID() {
	fileName, err := GetCertFilename("25530904-5af0-4e39-97af-3aa80d477caf")
	m.Nil(err)
	m.Equal("255309045af04e3997af3aa80d477caf", fileName)
}

func (m *mockCertificationName) TestODDStringLengthInput() {
	topicID, err := GetCertTopicID("255309045af04e3997af3aa80d477caf")
	m.Nil(err)
	m.Equal("25530904-5af0-4e39-97af-3aa80d477caf", topicID)
}

func (m *mockCertificationName) TestNonBreakCharater() {
	topicID, err := GetCertTopicID("MOCK_FILE_NAME")
	m.Equal("", topicID)
	m.EqualError(err, "invalid input: invalid UUID length: 14")
}
