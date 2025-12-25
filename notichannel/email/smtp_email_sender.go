package email

import (
	"github.com/wneessen/go-mail"
)

type SMTPEmailSender struct {
	SMTPEmailConfig
	*mail.Client
}

func NewSMTPEmailSender(conf SMTPEmailConfig) (mailSender SMTPEmailSender, cleanUp func(), err error) {

	mailClient, err := mail.NewClient(
		conf.SMTPHost,
		mail.WithPort(conf.SMTPPort),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(conf.SMTPUsername),
		mail.WithPassword(conf.SMTPPassword),
	)
	if err != nil {
		return
	}

	mailSender = SMTPEmailSender{SMTPEmailConfig: conf, Client: mailClient}
	cleanUp = func() {
		_ = mailClient.Close()
	}

	return
}
