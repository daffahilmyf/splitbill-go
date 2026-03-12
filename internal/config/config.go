package config

import (
    "fmt"
    "strings"

    "github.com/spf13/viper"
)

type Config struct {
    Env      string
    LogLevel string
    Server   ServerConfig
    Database DatabaseConfig
    JWT      JWTConfig
    NATS     NATSConfig
    S3       S3Config
    SMTP     SMTPConfig
    OCR      OCRConfig
    Webhook  WebhookConfig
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
    PrivateKeyPath string
    PublicKeyPath  string
}

type NATSConfig struct {
    URL string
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
    Host     string
    Port     int
    Username string
    Password string
    From     string
}

type OCRConfig struct {
    TesseractPath string
    Language      string
}

type WebhookConfig struct {
    Secret string
}

func Load(path string) (*Config, error) {
    v := viper.New()
    v.SetConfigType("yaml")
    v.SetEnvPrefix("SPLITBILL")
    v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    v.AutomaticEnv()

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
    v.SetDefault("s3.region", "us-east-1")
    v.SetDefault("s3.usessl", false)

    v.SetDefault("smtp.port", 587)
    v.SetDefault("ocr.language", "eng")
    v.SetDefault("webhook.secret", "")
}
