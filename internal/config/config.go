package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Env       string
	LogLevel  string
	Server    ServerConfig
	Database  DatabaseConfig
	JWT       JWTConfig
	NATS      NATSConfig
	S3        S3Config
	SMTP      SMTPConfig
	OCR       OCRConfig
	Webhook   WebhookConfig
	Telemetry TelemetryConfig
	RateLimit RateLimitConfig
}

type ServerConfig struct {
	HTTPAddr string
	GRPCAddr string
}

type DatabaseConfig struct {
	DSN string
}

type JWTConfig struct {
	Issuer         string
	Audience       string
	AccessTTLMin   int
	RefreshTTLDays int
	PrivateKeyPath string `mapstructure:"private_key_path"`
	PublicKeyPath  string `mapstructure:"public_key_path"`
}

type NATSConfig struct {
	URL        string
	Stream     string
	Consumer   string
	DLQ        string
	MaxDeliver int
}

type S3Config struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
	UseSSL    bool
}

type SMTPConfig struct {
	Enabled      bool
	NoopLogLevel string `mapstructure:"noop_loglevel"`
	Host         string
	Port         int
	Username     string
	Password     string
	From         string
}

type OCRConfig struct {
	TesseractPath string `mapstructure:"tesseract_path"`
	Language      string
}

type WebhookConfig struct {
	Secret string
}

type TelemetryConfig struct {
	ServiceName     string `mapstructure:"service_name"`
	OTLPEndpoint    string
	OTLPInsecure    bool    `mapstructure:"otlp_insecure"`
	MetricsEndpoint string  `mapstructure:"metrics_endpoint"`
	SamplingRatio   float64 `mapstructure:"sampling_ratio"`
}

type RateLimitConfig struct {
	Enabled   bool
	AuthRPS   float64 `mapstructure:"auth_rps"`
	AuthBurst int     `mapstructure:"auth_burst"`
	ScanRPS   float64 `mapstructure:"scan_rps"`
	ScanBurst int     `mapstructure:"scan_burst"`
}

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	v.SetEnvPrefix("SPLITBILL")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	bindEnv(v)

	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	setDefaults(v)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) ValidateAPI() error {
	var errs []string
	if c.Database.DSN == "" {
		errs = append(errs, "database.dsn is required")
	}
	if c.JWT.PrivateKeyPath == "" || c.JWT.PublicKeyPath == "" {
		errs = append(errs, "jwt.private_key_path and jwt.public_key_path are required")
	}
	if c.S3.Endpoint == "" || c.S3.Bucket == "" {
		errs = append(errs, "s3.endpoint and s3.bucket are required")
	}
	if c.NATS.URL == "" {
		errs = append(errs, "nats.url is required")
	}
	return joinErrs(errs)
}

func (c *Config) ValidateWorker() error {
	var errs []string
	if c.Database.DSN == "" {
		errs = append(errs, "database.dsn is required")
	}
	if c.S3.Endpoint == "" || c.S3.Bucket == "" {
		errs = append(errs, "s3.endpoint and s3.bucket are required")
	}
	if c.NATS.URL == "" {
		errs = append(errs, "nats.url is required")
	}
	return joinErrs(errs)
}

func (c *Config) ValidateMigrate() error {
	if c.Database.DSN == "" {
		return errors.New("database.dsn is required")
	}
	return nil
}

func joinErrs(errs []string) error {
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "; "))
}

func bindEnv(v *viper.Viper) {
	keys := []string{
		"env",
		"loglevel",
		"server.httpaddr",
		"server.grpcaddr",
		"database.dsn",
		"jwt.issuer",
		"jwt.audience",
		"jwt.accessttlmin",
		"jwt.refreshttldays",
		"jwt.private_key_path",
		"jwt.public_key_path",
		"nats.url",
		"nats.stream",
		"nats.consumer",
		"nats.dlq",
		"nats.maxdeliver",
		"s3.endpoint",
		"s3.region",
		"s3.bucket",
		"s3.accesskey",
		"s3.secretkey",
		"s3.usessl",
		"smtp.enabled",
		"smtp.noop_loglevel",
		"smtp.host",
		"smtp.port",
		"smtp.username",
		"smtp.password",
		"smtp.from",
		"ocr.tesseract_path",
		"ocr.language",
		"webhook.secret",
		"telemetry.service_name",
		"telemetry.otlpendpoint",
		"telemetry.otlp_insecure",
		"telemetry.metrics_endpoint",
		"telemetry.sampling_ratio",
		"rate_limit.enabled",
		"rate_limit.auth_rps",
		"rate_limit.auth_burst",
		"rate_limit.scan_rps",
		"rate_limit.scan_burst",
	}

	for _, key := range keys {
		_ = v.BindEnv(key)
	}
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("env", "development")
	v.SetDefault("loglevel", "info")

	v.SetDefault("server.httpaddr", ":8080")
	v.SetDefault("server.grpcaddr", ":9090")

	v.SetDefault("jwt.issuer", "splitbill")
	v.SetDefault("jwt.audience", "splitbill")
	v.SetDefault("jwt.accessttlmin", 15)
	v.SetDefault("jwt.refreshttldays", 30)

	v.SetDefault("nats.url", "nats://localhost:4222")
	v.SetDefault("nats.stream", "splitbill")
	v.SetDefault("nats.consumer", "splitbill-worker")
	v.SetDefault("nats.dlq", "scan.ocr.dlq")
	v.SetDefault("nats.maxdeliver", 5)

	v.SetDefault("s3.region", "us-east-1")
	v.SetDefault("s3.usessl", false)

	v.SetDefault("smtp.enabled", false)
	v.SetDefault("smtp.noop_loglevel", "info")
	v.SetDefault("smtp.port", 587)
	v.SetDefault("ocr.language", "eng")
	v.SetDefault("webhook.secret", "")

	v.SetDefault("telemetry.service_name", "splitbill")
	v.SetDefault("telemetry.metrics_endpoint", "/metrics")
	v.SetDefault("telemetry.sampling_ratio", 1.0)

	v.SetDefault("rate_limit.enabled", true)
	v.SetDefault("rate_limit.auth_rps", 5.0)
	v.SetDefault("rate_limit.auth_burst", 10)
	v.SetDefault("rate_limit.scan_rps", 2.0)
	v.SetDefault("rate_limit.scan_burst", 5)
}
