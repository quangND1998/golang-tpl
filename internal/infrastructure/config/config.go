package config

import (
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Logging  LoggingConfig  `yaml:"logging"`
	CORS     CORSConfig     `yaml:"cors"`
	Auth     AuthConfig     `yaml:"auth"`
}

type ServerConfig struct {
	Name            string        `yaml:"name" env:"SERVER_NAME" env-default:"go125-service"`
	PublicPort      int           `yaml:"public_port" env:"PUBLIC_PORT" env-default:"8080"`
	PrivatePort     int           `yaml:"private_port" env:"PRIVATE_PORT" env-default:"8081"`
	InternalPort    int           `yaml:"internal_port" env:"INTERNAL_PORT" env-default:"9090"`
	ReadTimeout     time.Duration `yaml:"read_timeout" env:"SERVER_READ_TIMEOUT" env-default:"30s"`
	WriteTimeout    time.Duration `yaml:"write_timeout" env:"SERVER_WRITE_TIMEOUT" env-default:"30s"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env:"SERVER_SHUTDOWN_TIMEOUT" env-default:"5s"`
	HTTPEnabled     bool          `yaml:"http_enabled" env:"HTTP_ENABLED" env-default:"true"`
	GRPCEnabled     bool          `yaml:"grpc_enabled" env:"GRPC_ENABLED" env-default:"true"`
}

type DatabaseConfig struct {
	MySQL   MySQLConfig   `yaml:"mysql"`
	MongoDB MongoDBConfig `yaml:"mongodb"`
}

type MySQLConfig struct {
	Host            string        `yaml:"host" env:"MYSQL_HOST" env-default:"localhost"`
	Port            int           `yaml:"port" env:"MYSQL_PORT" env-default:"3306"`
	Database        string        `yaml:"database" env:"MYSQL_DATABASE" env-default:"go125_db"`
	Username        string        `yaml:"username" env:"MYSQL_USER" env-default:"root"`
	Password        string        `yaml:"password" env:"MYSQL_PASSWORD" env-default:"secret"`
	MaxOpenConns    int           `yaml:"max_open_conns" env:"MYSQL_MAX_OPEN_CONNS" env-default:"25"`
	MaxIdleConns    int           `yaml:"max_idle_conns" env:"MYSQL_MAX_IDLE_CONNS" env-default:"5"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env:"MYSQL_CONN_MAX_LIFETIME" env-default:"5m"`
}

func (m MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&multiStatements=true",
		m.Username, m.Password, m.Host, m.Port, m.Database)
}

type MongoDBConfig struct {
	URI         string        `yaml:"uri" env:"MONGODB_URI" env-default:"mongodb://localhost:27017"`
	Database    string        `yaml:"database" env:"MONGODB_DATABASE" env-default:"go125_db"`
	Timeout     time.Duration `yaml:"timeout" env:"MONGODB_TIMEOUT" env-default:"10s"`
	MinPoolSize uint64        `yaml:"min_pool_size" env:"MONGODB_MIN_POOL_SIZE" env-default:"10"`
	MaxPoolSize uint64        `yaml:"max_pool_size" env:"MONGODB_MAX_POOL_SIZE" env-default:"100"`
}

type LoggingConfig struct {
	Level     string `yaml:"level" env:"LOG_LEVEL" env-default:"info"`
	Format    string `yaml:"format" env:"LOG_FORMAT" env-default:"json"`
	AddSource bool   `yaml:"add_source" env:"LOG_ADD_SOURCE" env-default:"true"`
}

type CORSConfig struct {
	AllowedOrigins   []string `yaml:"allowed_origins" env:"CORS_ALLOWED_ORIGINS"`
	AllowedMethods   []string `yaml:"allowed_methods" env:"CORS_ALLOWED_METHODS"`
	AllowedHeaders   []string `yaml:"allowed_headers" env:"CORS_ALLOWED_HEADERS"`
	ExposedHeaders   []string `yaml:"exposed_headers" env:"CORS_EXPOSED_HEADERS"`
	AllowCredentials bool     `yaml:"allow_credentials" env:"CORS_ALLOW_CREDENTIALS" env-default:"true"`
	MaxAge           int      `yaml:"max_age" env:"CORS_MAX_AGE" env-default:"86400"`
}

type AuthConfig struct {
	APIKey APIKeyConfig `yaml:"api_key"`
	JWT    JWTConfig    `yaml:"jwt"`
}

type APIKeyConfig struct {
	HeaderName string   `yaml:"header_name" env:"API_KEY_HEADER_NAME" env-default:"X-API-Key"`
	Keys       []string `yaml:"keys" env:"API_KEYS" env-list-separator:","`
}

type JWTConfig struct {
	SecretKey      string        `yaml:"secret_key" env:"JWT_SECRET_KEY"`
	Issuer         string        `yaml:"issuer" env:"JWT_ISSUER" env-default:"go125-service"`
	ExpirationTime time.Duration `yaml:"expiration_time" env:"JWT_EXPIRATION_TIME" env-default:"24h"`
}

func Load(configPath string) (*Config, error) {
	cfg := &Config{}

	err := cleanenv.ReadConfig(configPath, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	return cfg, nil
}

func LoadWithDefaults(configPath string) *Config {
	cfg, err := Load(configPath)
	if err != nil {
		// If config file not found, use environment variables and defaults
		cfg = &Config{}
		_ = cleanenv.ReadEnv(cfg)
	}

	// Validate required secrets
	if err := cfg.Validate(); err != nil {
		panic(fmt.Errorf("configuration validation failed: %w", err))
	}

	return cfg
}

// Validate validates the configuration for required secrets and security
func (c *Config) Validate() error {
	// Validate JWT Secret
	if c.Auth.JWT.SecretKey == "" {
		return fmt.Errorf("JWT_SECRET_KEY is required - set environment variable or config file")
	}

	if len(c.Auth.JWT.SecretKey) < 32 {
		return fmt.Errorf("JWT_SECRET_KEY must be at least 32 characters for security")
	}

	// Validate API Keys
	if len(c.Auth.APIKey.Keys) == 0 {
		return fmt.Errorf("API_KEYS is required - set environment variable or config file")
	}

	// Validate each API key length
	for i, key := range c.Auth.APIKey.Keys {
		if len(key) < 16 {
			return fmt.Errorf("API key %d must be at least 16 characters for security", i+1)
		}
	}

	return nil
}
