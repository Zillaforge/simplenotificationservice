package emailjson

import (
	smtpMod "SimpleNotificationService/modules/smtp"
	"fmt"
)

func (m *mockEmailJSON) TestInitPluginWithInvalidYamlFormat() {
	conf := []byte("yaml")

	emailJSON := &EmailJSON{}

	emailJSON.SetConfig(conf)
	emailJSON.InitPlugin()

	m.Equal(&smtpMod.SmtpServerInfo{
		SenderEmail:       _mockSenderMail,
		SenderDisplayName: _mockSenderDisplayName,
	}, emailJSON.SmtpInfo)
}

func (m *mockEmailJSON) TestInitPluginSuccess() {
	conf := []byte(fmt.Sprintf("protocol: email\nhost: %s\nusername: %s\npassword: %s\ntls: true\ninsecure: true", _mockSmtpHost, _mockSmtpUsername, _mockSmtpPassword))

	emailJSON := &EmailJSON{}

	emailJSON.SetConfig(conf)
	emailJSON.InitPlugin()

	m.Equal(&smtpMod.SmtpServerInfo{
		SenderEmail:       _mockSenderMail,
		SenderDisplayName: _mockSenderDisplayName,
		Host:              _mockSmtpHost,
		Username:          _mockSmtpUsername,
		Password:          _mockSmtpPassword,
		Insecure:          true,
		TLS:               true,
	}, emailJSON.SmtpInfo)
}
