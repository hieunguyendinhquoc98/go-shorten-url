package config

import (
	"context"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"

	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/config"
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
	ServerAddress string `yaml:"server_address" default:":3000" envconfig:"SERVER_ADDRESS"`
	BaseURL       string `yaml:"base_url" default:"http://localhost:3000/" envconfig:"BASE_URL"`
	LoggerLevel   string `yaml:"logger_level" default:"info"`
	DatabaseURL   string `envconfig:"DATABASE_URL" default:"postgres://postgres:123456@localhost:5432/gsudb?sslmode=disable"`
	Redis         Redis  `yaml:"redis"`
	SlugLength    int    `default:"6"`
	SecretKey     uint64 `yaml:"secret_key" envconfig:"SECRET_KEY"`
	RateFormat    string `default:"5-S"`
}

type Redis struct {
	Host     string `yaml:"host" envconfig:"REDIS_HOST"`
	Port     int    `yaml:"port" default:"6379" envconfig:"REDIS_PORT"`
	Password string `yaml:"password" envconfig:"REDIS_PASSWORD"`
}

func LoadConfigs() {
	Environment = os.Getenv("ENVIRONMENT")
	if Environment == UnspecifiedEnvironment {
		Environment = Local
	}
	Values = loadConfigurationValues(fmt.Sprintf("config/%s.yaml", Environment))
}

// loadConfigurationValues loads YAML first then applies environment variable overrides.
// This allows container deployments to override values without editing bundled YAML.
func loadConfigurationValues(filePath string) values {
	v := values{}
	ctx := context.Background()
	err := config.Load(ctx, &v,
		config.WithEnv(""),
		config.WithYaml(filePath),
	)
	if err != nil {
		log.WithError(err).Panic("failed to load configuration.")
	}
	return v
}

func IsProdEnv() bool {
	return Environment == Production
}

func GetGinMode() string {
	if IsProdEnv() {
		return gin.ReleaseMode
	}
	return gin.DebugMode
}
