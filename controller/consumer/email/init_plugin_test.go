package email

import (
	smtpMod "SimpleNotificationService/modules/smtp"
	"fmt"
)

func (m *mockEmail) TestInitPluginWithInvalidYamlFormat() {
	conf := []byte("yaml")

	email := &Email{}

	email.SetConfig(conf)
	email.InitPlugin()

	m.Equal(&smtpMod.SmtpServerInfo{
		SenderEmail:       _mockSenderMail,
		SenderDisplayName: _mockSenderDisplayName,
	}, email.SmtpInfo)
}

func (m *mockEmail) TestInitPluginSuccess() {
	conf := []byte(fmt.Sprintf("protocol: email\nhost: %s\nusername: %s\npassword: %s\ntls: true\ninsecure: true", _mockSmtpHost, _mockSmtpUsername, _mockSmtpPassword))

	email := &Email{}

	email.SetConfig(conf)
	email.InitPlugin()

	m.Equal(&smtpMod.SmtpServerInfo{
		SenderEmail:       _mockSenderMail,
		SenderDisplayName: _mockSenderDisplayName,
		Host:              _mockSmtpHost,
		Username:          _mockSmtpUsername,
		Password:          _mockSmtpPassword,
		Insecure:          true,
		TLS:               true,
	}, email.SmtpInfo)
}
