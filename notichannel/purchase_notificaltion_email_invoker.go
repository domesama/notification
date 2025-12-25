package notichannel

import (
	"context"

	"github.com/domesama/notification/emailtemplates"
	"github.com/domesama/notification/entity"
	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel/email"
	repo "github.com/domesama/notification/repository"
	"github.com/wneessen/go-mail"
)

// @@wire-struct@@
type PurchaseEmailChannel struct {
	EmailSender email.LocalEmailSender
	EmailRepo   repo.EmailInfoRepository
}

func (c PurchaseEmailChannel) SendPurchasedEmail(ctx context.Context, purchase model.PurchaseUpdate) error {
	receiverEmailInfo, err := c.EmailRepo.FindEmailInfoByUserID(ctx, purchase.ShopOwnerID)
	if err != nil {
		return err
	}

	msg, err := generateEmailMessage(purchase, receiverEmailInfo, c.EmailSender.FromAddress)
	if err != nil {
		return err
	}

	return c.EmailSender.SimulateEmailSendingLocally(ctx, receiverEmailInfo, msg)
}

func generateEmailMessage(
	purchase model.PurchaseUpdate,
	receiverInfo entity.EmailInfo, fromEmailAddress string) (*mail.Msg, error) {

	msg := mail.NewMsg()
	if err := msg.From(fromEmailAddress); err != nil {
		return nil, err
	}

	if err := msg.To(receiverInfo.Email); err != nil {
		return nil, err
	}

	subject := emailtemplates.GenerateSubject(purchase)
	msg.Subject(subject)

	htmlBody := emailtemplates.GeneratePurchaseNotificationPage(purchase, receiverInfo)
	msg.SetBodyString(mail.TypeTextHTML, htmlBody)

	return msg, nil
}
