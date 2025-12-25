package handler

import (
	"github.com/domesama/notification/httpserverwrapper"
	"github.com/gin-gonic/gin"
)

func ProvideRouterCustomizer(handler NotificationHandler) httpserverwrapper.RouterCustomizer {
	return handler
}

func (c NotificationHandler) Configure(builder *httpserverwrapper.HTTPServerBuilder) error {
	builder.WithMiddleware(gin.Recovery(), gin.Logger())
	return nil
}

func (c NotificationHandler) RegisterRoutes(engine *gin.Engine) error {
	notificationGroup := engine.Group("/noti")
	{
		notificationGroup.POST("/chat", c.HandleChatNotification)
		notificationGroup.POST("/purchase", c.HandlePurchaseNotification)
		notificationGroup.POST("/shipping-update", c.HandleShippingUpdateNotification)
		notificationGroup.POST("/payment-reminder", c.HandlePaymentReminderNotification)

	}
	return nil
}
