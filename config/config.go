package config

import (
	"context"
	"fmt"
	"os"

	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/config"

	log "github.com/sirupsen/logrus"
)

var (
	// Environment is a global variable of the application environment
	// according to the environment variable `ENVIRONMENT`.
	Environment string

	// Values is a global variable containing the fields of all
	// environment-specific configuration values for the application.
	Values values
)

// These constants are environment types.
const (
	Local                  = "application"
	Production             = "production"
	UnspecifiedEnvironment = ""
)

// values contains the non-secret configuration fields for the application.
type values struct {
	ServerAddress string `yaml:"server_address"`
	LoggerLevel   string `yaml:"logger_level" default:"info"`
}

func LoadConfigs() {
	Environment = os.Getenv("ENVIRONMENT")
	if Environment == UnspecifiedEnvironment {
		Environment = Local
	}
	Values = loadConfigurationValues(fmt.Sprintf("config/%s.yaml", Environment))
}

func loadConfigurationValues(filePath string) values {
	v := values{}
	var ctx = context.Background()
	err := config.Load(ctx, &v,
		config.WithEnv(""),
		config.WithYaml(filePath),
	)
	if err != nil {
		log.WithError(err).Panic("failed to load configuration.")
	}
	return v
}
