package smtp

import (
	"net/smtp"
	"testing"

	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

const (
	_emailFormat = "MIME-Version: 1.0;\nContent-Type: text/html; charset=UTF-8;\n"
)

type mockEmail struct {
	tests.BaseSuite
}

func TestEmailSuite(t *testing.T) {
	s := &mockEmail{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockEmail) TestTLSSuccess() {
	s := &SmtpServerInfo{
		TLS: true,
	}
	m.NotNil(s.auth)
	m.IsTypef(smtp.PlainAuth("", "", "", ""), s.auth, "")
}

func (m *mockEmail) TestSender() {
	s := &SmtpServerInfo{}
	s.SenderDisplayName = "MOCK_SENDER_DISPLAY_NAME"
	s.SenderEmail = "MOCK_EMAIL"
	v := s.sender()
	m.Equal("MOCK_SENDER_DISPLAY_NAME <MOCK_EMAIL>", v)
}

func (m *mockEmail) TestEscape() {
	s := &SmtpServerInfo{}
	v := s.escape("\\u0026")
	m.Equal("&", v)
	v = s.escape("\\u003c")
	m.Equal("<", v)
	v = s.escape("\\u003e")
	m.Equal(">", v)
	v = s.escape("MOCK_RAW_BODY")
	m.Equal("MOCK_RAW_BODY", v)
	v = s.escape("\\u0026\\u003cMOCK_RAW_BODY\\u003e")
	m.Equal("&<MOCK_RAW_BODY>", v)
}

func (m *mockEmail) TestFrom() {
	s := &SmtpServerInfo{
		SenderEmail:       "MOCK_EMAIL",
		SenderDisplayName: "MOCK_SENDER_DISPLAY_NAME",
	}
	v := s.from("MOCK_TO_EMAIL", "MOCK_SUBJECT", _emailFormat, "MOCK_BODY")
	m.Equal("From: MOCK_SENDER_DISPLAY_NAME <MOCK_EMAIL>\r\nTo: MOCK_TO_EMAIL\r\nSubject: MOCK_SUBJECT\nMIME-Version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\nMOCK_BODY", v)
}
