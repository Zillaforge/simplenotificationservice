package utility

import (
	"testing"

	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockNextToken struct {
	tests.BaseSuite
}

func TestNextToken(t *testing.T) {
	s := &mockNextToken{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockNextToken) TestNTMarshal() {
	nt := &NextToken{
		Offset:        9999,
		UnixTimestamp: 0,
	}
	str, err := NTMarshal(nt)
	m.Equal("NP+BAwEBCU5leHRUb2tlbgH/ggABAgEGT2Zmc2V0AQQAAQ1Vbml4VGltZXN0YW1wAQQAAAAH/4IB/k4eAA==", str)
	m.Equal(nil, err)
}

func (m *mockNextToken) TestNTUnmarshal() {
	nt := &NextToken{}
	err := NTUnmarshal(
		"NP+BAwEBCU5leHRUb2tlbgH/ggABAgEGT2Zmc2V0AQQAAQ1Vbml4VGltZXN0YW1wAQQAAAAH/4IB/k4eAA==",
		nt,
	)
	m.Equal(nil, err)
	m.Equal(9999, nt.Offset)
	m.Equal(int64(0), nt.UnixTimestamp)
}
