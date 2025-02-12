package consumer

import (
	"SimpleNotificationService/modules/msgqueue"
	"testing"

	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockMessageMarshal struct {
	tests.BaseSuite
}

func TestMessageMarshal(t *testing.T) {
	s := &mockMessageMarshal{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockMessageMarshal) SetupTest() {}

func (m *mockMessageMarshal) TestMessageMarshalSuccessful() {
	c := &msgqueue.Context{
		RawHeader: map[string]interface{}{},
	}

	err := MessageMarshal(c)

	m.Nil(err)
}
