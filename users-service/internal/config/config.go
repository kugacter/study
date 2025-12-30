package config

import (
	"strings"

	"github.com/spf13/viper"
)

// Config holds service configuration
type Config struct {
	Service struct {
		Name     string `mapstructure:"name"`
		HttpPort int    `mapstructure:"http_port"`
		GrpcPort int    `mapstructure:"grpc_port"`
	} `mapstructure:"service"`

	Database struct {
		Host     string `mapstructure:"host"`
		Port     int    `mapstructure:"port"`
		User     string `mapstructure:"user"`
		Password string `mapstructure:"password"`
		Name     string `mapstructure:"name"`
		SSLMode  string `mapstructure:"sslmode"`
	} `mapstructure:"database"`

	Auth struct {
		JWTSecret string `mapstructure:"jwt_secret"`
	} `mapstructure:"auth"`

	Observability struct {
		JaegerEndpoint        string `mapstructure:"jaeger_endpoint"`
		PrometheusMetricsPath string `mapstructure:"prometheus_metrics_path"`
	} `mapstructure:"observability"`

	Logging struct {
		Level  string `mapstructure:"level"`
		Format string `mapstructure:"format"`
	} `mapstructure:"logging"`

	Kafka struct {
		Broker string `mapstructure:"broker"`
	} `mapstructure:"kafka"`
}

func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile(path)

	// Enable environment variable overriding
	viper.AutomaticEnv()
	// DATABASE_HOST will override database.host
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read the config file
	if err := viper.ReadInConfig(); err != nil {
		// It's okay if the config file is not found, we can rely on env vars.
		// We only return an error if it's a different kind of error.
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	// Unmarshal the final configuration (merged from file and env) into the struct
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
