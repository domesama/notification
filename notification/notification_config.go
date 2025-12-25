package notification

import (
	"github.com/domesama/notification/notichannel"
	"github.com/kelseyhightower/envconfig"
)

type NotificationConfig struct {
	NotificationChannels []notichannel.ChannelType `envconfig:"NOTIFICATION_CHANNELS" required:"true"`
}

func NewNotificationConfig(name string) (conf NotificationConfig) {
	envconfig.MustProcess(name, &conf)
	return
}
