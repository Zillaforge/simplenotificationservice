package emaildynamic

import (
	smtpMod "SimpleNotificationService/modules/smtp"

	"github.com/Zillaforge/toolkits/mviper"
)

func (m *EmailDynamic) InitPlugin() bool {
	m.SmtpInfo = &smtpMod.SmtpServerInfo{
		SenderEmail:       mviper.GetString("subscription.constants.sender_mail"),
		SenderDisplayName: mviper.GetString("subscription.constants.sender_display_name"),
		Host:              m.Host,
		Username:          m.Username,
		Password:          m.Password,
		Insecure:          m.Insecure,
		TLS:               m.TLS,
	}

	return true
}
