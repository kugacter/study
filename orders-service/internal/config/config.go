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
	MessageBroker struct {
		Type     string         `mapstructure:"type"` // kafka, nats, nsq, rabbitmq
		Kafka    KafkaConfig    `mapstructure:"kafka"`
		NATS     NATSConfig     `mapstructure:"nats"`
		NSQ      NSQConfig      `mapstructure:"nsq"`
		RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`
		Outbox   OutboxConfig   `mapstructure:"outbox"`
		Saga     SagaConfig     `mapstructure:"saga"`
	} `mapstructure:"message_broker"`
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

type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	GroupID string   `mapstructure:"group_id"`
}

type NATSConfig struct {
	URL          string `mapstructure:"url"`
	StreamName   string `mapstructure:"stream_name"`
	ConsumerName string `mapstructure:"consumer_name"`
}

type NSQConfig struct {
	NsqdAddress       string `mapstructure:"nsqd_address"`
	NsqlookupdAddress string `mapstructure:"nsqlookupd_address"`
	Channel           string `mapstructure:"channel"`
}

type RabbitMQConfig struct {
	URL          string `mapstructure:"url"`
	Exchange     string `mapstructure:"exchange"`
	ExchangeType string `mapstructure:"exchange_type"`
	Queue        string `mapstructure:"queue"`
}

type OutboxConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	TableName       string `mapstructure:"table_name"`
	PollInterval    int    `mapstructure:"poll_interval_seconds"`
	BatchSize       int    `mapstructure:"batch_size"`
	MaxRetries      int    `mapstructure:"max_retries"`
	CleanupInterval int    `mapstructure:"cleanup_interval_seconds"`
	RetentionPeriod int    `mapstructure:"retention_period_seconds"`
}

type SagaConfig struct {
	Enabled bool `mapstructure:"enabled"`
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
