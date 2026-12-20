package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"go.yaml.in/yaml/v3"
)

var (
	ErrEmptyPath = errors.New("path to config is empty")

	ErrInvalidCertPath = errors.New("invalid path to cert file")
	ErrInvalidKeyPath  = errors.New("invalid path to key file")
)

type Config struct {
	App         App         `yaml:"app"`
	Server      Server      `yaml:"server"`
	Persistence Persistence `yaml:"persistence"`
	Cache       Cache       `yaml:"cache"`
	JWT         JWT         `yaml:"jwt"`
}

type App struct {
	Name    string `yaml:"name" validate:"required"`
	Version string `yaml:"version" validate:"required,semver"`
	Env     string `yaml:"env" validate:"required,oneof=local dev prod"`
}

type Server struct {
	HTTP     HTTP     `yaml:"http"`
	Timeouts Timeouts `yaml:"timeouts"`
}

type HTTP struct {
	Host string `yaml:"host" validate:"required,hostname_rfc1123|ip"`
	Port int    `yaml:"port" validate:"required,port"`
	TLS  TLS    `yaml:"tls"`
}

// Fields of TLS can be empty if enable is false
// They'll be checked manually
type TLS struct {
	Enable   bool   `yaml:"enable"`
	CertPath string `yaml:"cert-path" validate:"omitempty"`
	KeyPath  string `yaml:"key-path" validate:"omitempty"`
}

type Timeouts struct {
	Read  time.Duration `yaml:"read" validate:"required,min=100ms"`
	Write time.Duration `yaml:"write" validate:"required,min=100ms"`
	Idle  time.Duration `yaml:"idle" validate:"required,min=100ms"`
}

type Persistence struct {
	MigrationsPath string   `yaml:"migrations-path" validate:"required"`
	Postgres       Postgres `yaml:"postgres"`
}

type Postgres struct {
	Host        string        `yaml:"host" validate:"required,hostname_rfc1123|ip"`
	Port        int           `yaml:"port" validate:"required,port"`
	Credentials Credentials   `yaml:"credentials"`
	SSLMode     string        `yaml:"sslmode" validate:"required,oneof=disable allow prefer require verify-ca verify-full"`
	DB          string        `yaml:"db" validate:"required"`
	Conns       PostgresConns `yaml:"conns"`
}

type PostgresConns struct {
	Max         uint          `yaml:"max-idles" validate:"required,gte=1"`
	MaxIdleTime time.Duration `yaml:"max-idle-time" validate:"required,min=100ms"`
	MaxLifetime time.Duration `yaml:"max-lifetime" validate:"required,min=100ms"`
}

type Cache struct {
	UserTTL time.Duration `yaml:"user-ttl" validate:"min=0ms"`
	Redis   Redis         `yaml:"redis"`
}

type Redis struct {
	Host        string      `yaml:"host" validate:"required,hostname_rfc1123|ip"`
	Port        int         `yaml:"port" validate:"required,port"`
	Credentials Credentials `yaml:"credentials"`
	DB          int         `yaml:"db" validate:"gte=0"`
}

type Credentials struct {
	User     string `yaml:"user" validate:"required"`
	Password string `yaml:"password" validate:"omitempty"`
}

type JWT struct {
	PrivatePath string `yaml:"private-path" validate:"required"`
	PublicPath  string `yaml:"public-path" validate:"required"`
}

// ParseConfig is a function, that lets you get the config struct
// from the file by your path
//
// Calling parseConfig means that .env file was loaded
func ParseConfig(path string) (*Config, error) {
	if path == "" {
		return nil, ErrEmptyPath
	}

	content, err := loadContent(path)
	if err != nil {
		return nil, fmt.Errorf("can't load config file: %w", err)
	}

	cfg, err := parseYAML[Config](content)
	if err != nil {
		return nil, fmt.Errorf("can't parse config file: %w", err)
	}

	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("config is invalid: %w", err)
	}

	return cfg, nil
}

func validate(cfg *Config) error {
	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		return err
	}

	return validateTLS(&cfg.Server.HTTP.TLS)
}

func validateTLS(cfg *TLS) error {
	if !cfg.Enable {
		return nil
	}

	certPath := filepath.Clean(cfg.CertPath)
	if stat, err := os.Stat(certPath); err != nil || stat.IsDir() {
		return ErrInvalidCertPath
	}

	keyPath := filepath.Clean(cfg.KeyPath)
	if stat, err := os.Stat(keyPath); err != nil || stat.IsDir() {
		return ErrInvalidKeyPath
	}

	return nil
}

func loadContent(path string) ([]byte, error) {
	path = filepath.Clean(path)
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	expanded := os.Expand(string(content), func(key string) string {
		name, fallback, hasFallback := strings.Cut(key, ":-")

		value := os.Getenv(name)
		if hasFallback && value == "" {
			return fallback
		}

		return value
	})

	return []byte(expanded), nil
}

func parseYAML[T any](content []byte) (*T, error) {
	var data T
	if err := yaml.Unmarshal(content, &data); err != nil {
		return nil, err
	}

	return &data, nil
}
