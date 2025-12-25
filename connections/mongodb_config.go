package connections

import "github.com/kelseyhightower/envconfig"

// MongoDBConfig contains MongoDB connection settings
type MongoDBConfig struct {
	URI      string `envconfig:"MONGO_URI" required:"true"`
	Database string `envconfig:"MONGO_DATABASE" required:"true"`
}

// @@wire-name@@ name:"ConnectionSet"
func ProvideMongoDBConfig() (conf MongoDBConfig) {
	envconfig.MustProcess("", &conf)
	return
}
