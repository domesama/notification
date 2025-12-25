package pushnoti

import (
	"context"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

type FirebasePushNotification struct {
	FirebasePushConfig
	*messaging.Client
}

func NewFirebasePushNotification(conf FirebasePushConfig) (pushSender FirebasePushNotification, err error) {

	ctx := context.Background()

	opt := option.WithCredentialsFile(conf.CredentialsFile)
	app, err := firebase.NewApp(
		ctx, &firebase.Config{
			ProjectID: conf.ProjectID,
		}, opt,
	)
	if err != nil {
		return
	}

	messagingClient, err := app.Messaging(ctx)
	if err != nil {
		return
	}

	pushSender = FirebasePushNotification{FirebasePushConfig: conf, Client: messagingClient}
	return
}
