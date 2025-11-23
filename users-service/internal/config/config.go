package config

import (
	"os"

	"gopkg.in/yaml.v2"
)

// Config holds service configuration
type Config struct {
	Service struct {
		Name     string `yaml:"name"`
		HttpPort int    `yaml:"http_port"`
		GrpcPort int    `yaml:"grpc_port"`
	} `yaml:"service"`

	Database struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
		SSLMode  string `yaml:"sslmode"`
	} `yaml:"database"`

	Auth struct {
		JWTSecret string `yaml:"jwt_secret"`
	} `yaml:"auth"`

	Observability struct {
		JaegerEndpoint        string `yaml:"jaeger_endpoint"`
		PrometheusMetricsPath string `yaml:"prometheus_metrics_path"`
	} `yaml:"observability"`

	Logging struct {
		Level  string `yaml:"level"`
		Format string `yaml:"format"`
	} `yaml:"logging"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
