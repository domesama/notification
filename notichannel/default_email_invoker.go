package notichannel

import (
	"context"

	"github.com/domesama/notification/emailtemplates"
	"github.com/domesama/notification/entity"
	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel/email"
	service "github.com/domesama/notification/repository"
	"github.com/wneessen/go-mail"
)

// @@wire-struct@@
type DefaultEmailChannel struct {
	email.LocalEmailSender
	service.EmailInfoRepository
}

func (f DefaultEmailChannel) SendEmail(
	ctx context.Context,
	payload model.CommonNotificationPayload) (err error) {

	receiverEmailInfo, err := f.FindEmailInfoByUserID(ctx, payload.ReceiverID)
	if err != nil {
		return
	}

	msg, err := GenerateMailMessage(payload, receiverEmailInfo, f.FromAddress)
	if err != nil {
		return
	}

	return f.SimulateEmailSendingLocally(ctx, receiverEmailInfo, msg)
}

func GenerateMailMessage(
	payload model.CommonNotificationPayload,
	receiverEmailInfo entity.EmailInfo, fromEmailAddress string) (
	msg *mail.Msg, err error,
) {
	msg = mail.NewMsg()
	if err = msg.From(fromEmailAddress); err != nil {
		return
	}

	if err = msg.To(receiverEmailInfo.Email); err != nil {
		return
	}

	msg.Subject(payload.Title)

	htmlBody := emailtemplates.GenerateDefaultEmailPage(payload)
	msg.SetBodyString(mail.TypeTextHTML, htmlBody)

	return
}
