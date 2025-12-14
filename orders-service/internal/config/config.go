package config

import (
	"strings"

	"github.com/spf13/viper"
)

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
	Kafka struct {
		Broker string `mapstructure:"broker"`
	} `mapstructure:"kafka"`
	Observability struct {
		JaegerEndpoint        string `mapstructure:"jaeger_endpoint"`
		PrometheusMetricsPath string `mapstructure:"prometheus_metrics_path"`
	} `mapstructure:"observability"`
	Logging struct {
		Level  string `mapstructure:"level"`
		Format string `mapstructure:"format"`
	} `mapstructure:"logging"`
	ExternalServices struct {
		UsersServiceAddr string `mapstructure:"users_service_addr"`
	} `mapstructure:"external_services"`
}

func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
