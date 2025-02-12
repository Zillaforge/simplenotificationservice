package smtp

import (
	"SimpleNotificationService/modules/smtp/core"
	"fmt"
	"mime"
	"net"
	"net/url"
	"strings"
)

var (
	_escapeChars = map[string]string{
		"\\u0026": "&",
		"\\u003c": "<",
		"\\u003e": ">"}
)

type SmtpServerOps interface {
	Send(toEmail string, subject string, headers string, body string) error
}

type SmtpServerInfo struct {
	SenderEmail       string
	SenderDisplayName string
	Host              string
	Username          string
	Password          string
	Insecure          bool
	// Deprecated: smtp發送指令會自動偵測 TLS
	TLS  bool
	auth core.Auth
}

func (s *SmtpServerInfo) sender() string {
	return fmt.Sprintf("%s <%s>", s.SenderDisplayName, s.SenderEmail)
}

func (s *SmtpServerInfo) Send(toEmail string, subject string, headers string, body string) error {
	if s.Username == "" && s.Password == "" {
		s.auth = core.NonAuth(s.Insecure)
	} else {
		_, err := url.Parse(s.Host)
		if err != nil {
			return err
		}

		host, _, _ := net.SplitHostPort(s.Host)
		s.auth = core.PlainAuth("", s.Username, s.Password, host, s.Insecure)
	}
	return s.send(s.from(toEmail, subject, headers, s.escape(body)), toEmail)
}

func (s *SmtpServerInfo) from(toEmail string, subject string, headers string, body string) string {
	return fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\n%s\n%s",
		s.sender(),
		toEmail,
		mime.QEncoding.Encode("utf-8", subject),
		headers,
		body)
}

func (s *SmtpServerInfo) send(emailForm string, toEmail string) error {
	return core.SendMail(s.Host, s.auth, s.SenderEmail, []string{toEmail}, []byte(emailForm))
}

func (s *SmtpServerInfo) escape(raw string) string {
	for key, value := range _escapeChars {
		raw = strings.Replace(raw, key, value, -1)
	}
	return raw
}
