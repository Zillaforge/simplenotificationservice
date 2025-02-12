package emaildynamic

import (
	smtpMod "SimpleNotificationService/modules/smtp"
	"fmt"
)

func (m *mockEmailDynamic) TestInitPluginWithInvalidYamlFormat() {
	conf := []byte("yaml")

	emailDynamic := &EmailDynamic{}
	emailDynamic.SetConfig(conf)
	emailDynamic.InitPlugin()

	m.Equal(&smtpMod.SmtpServerInfo{
		SenderEmail:       _mockSenderMail,
		SenderDisplayName: _mockSenderDisplayName,
	}, emailDynamic.SmtpInfo)
}

func (m *mockEmailDynamic) TestInitPlugin() {
	conf := []byte(fmt.Sprintf("protocol: email\nhost: %s\nusername: %s\npassword: %s\ntls: true\ninsecure: true", _mockSmtpHost, _mockSmtpUsername, _mockSmtpPassword))

	emailDynamic := &EmailDynamic{}
	emailDynamic.SetConfig(conf)
	emailDynamic.InitPlugin()

	m.Equal(&smtpMod.SmtpServerInfo{
		SenderEmail:       _mockSenderMail,
		SenderDisplayName: _mockSenderDisplayName,
		Host:              _mockSmtpHost,
		Username:          _mockSmtpUsername,
		Password:          _mockSmtpPassword,
		Insecure:          true,
		TLS:               true,
	}, emailDynamic.SmtpInfo)
}
