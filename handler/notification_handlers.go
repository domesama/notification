package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/domesama/notification/notichannel"
	"github.com/domesama/notification/notification"
	"github.com/domesama/notification/service"
	"github.com/domesama/notification/utils"
	"github.com/gin-gonic/gin"
)

// @@wire-struct@@
type NotificationHandler struct {
	ChatNotificationService            service.ChatNotificationService
	PurchaseNotificationService        service.PurchaseNotificationService
	PaymentReminderNotificationService service.PaymentReminderNotificationService
	ShippingUpdateNotificationService  service.ShippingUpdateNotificationService
}

func handleNotification[T any](gctx *gin.Context, notifyFunc func(context.Context, T) error) {
	var payload T
	if err := gctx.ShouldBindJSON(&payload); err != nil {
		gctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := notifyFunc(gctx.Request.Context(), payload)

	multiErr := utils.ToMultiError(err)
	if multiErr.ErrorOrNil() == nil {
		gctx.JSON(http.StatusOK, gin.H{})
		return
	}

	if errors.Is(multiErr.Unwrap(), notification.ErrorAllChannelsFailed) {
		gctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	failedChannels := make([]notichannel.ChannelError, 0)
	for _, e := range multiErr.Errors {
		var channelErr notichannel.ChannelError
		if errors.As(e, &channelErr) {
			failedChannels = append(failedChannels, channelErr)
		}
	}

	gctx.JSON(
		http.StatusPartialContent, gin.H{"failed_channels": failedChannels},
	)
}

func (c NotificationHandler) HandleChatNotification(gctx *gin.Context) {
	handleNotification(
		gctx,
		c.ChatNotificationService.NotifyChatMessageToAllChannels,
	)
}

func (c NotificationHandler) HandlePurchaseNotification(gctx *gin.Context) {
	handleNotification(
		gctx,
		c.PurchaseNotificationService.NotifyPurchaseUpdateToAllChannels,
	)
}

func (c NotificationHandler) HandlePaymentReminderNotification(gctx *gin.Context) {
	handleNotification(
		gctx,
		c.PaymentReminderNotificationService.NotifyPaymentReminderToAllChannels,
	)
}

func (c NotificationHandler) HandleShippingUpdateNotification(gctx *gin.Context) {
	handleNotification(
		gctx,
		c.ShippingUpdateNotificationService.NotifyShippingUpdateToAllChannels,
	)
}
