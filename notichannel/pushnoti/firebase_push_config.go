package pushnoti

import (
	"github.com/kelseyhightower/envconfig"
)

type FirebasePushConfig struct {
	CredentialsFile string `envconfig:"FIREBASE_CREDENTIALS_FILE" required:"true"`
	ProjectID       string `envconfig:"FIREBASE_PROJECT_ID" required:"true"`
}

func NewFirebasePushConfig() (conf FirebasePushConfig) {
	envconfig.MustProcess("", &conf)
	return
}
