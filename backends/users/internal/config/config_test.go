package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const validConfigYAML = `
app:
  name: users
  version: 1.0.0
  env: local

server:
  http:
    host: localhost
    port: 8080
    tls:
      enable: false
  timeouts:
    read: 1s
    write: 2s
    idle: 30s

persistence:
  migrations-path: ./migrations
  postgres:
    host: localhost
    port: 5432
    credentials:
      user: postgres
      password: secret
    db: ripped
    conns:
      max-idles: 2
      max-opens: 10
      max-idle-time: 1m
      max-lifetime: 1h

cache:
  user-ttl: 5m
  redis:
    host: localhost
    port: 6379
    credentials:
      user: default
    db: 0

jwt:
  private-path: ./keys/private.pem
  public-path: ./keys/public.pem
`

func writeTestFile(t *testing.T, name, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	return path
}

func newValidConfig(t *testing.T) *Config {
	t.Helper()

	cfg, err := parseYAML[Config]([]byte(validConfigYAML))
	if err != nil {
		t.Fatalf("parse valid config: %v", err)
	}

	return cfg
}

func TestParseConfig_Valid(t *testing.T) {
	path := writeTestFile(t, "config.yaml", validConfigYAML)

	cfg, err := ParseConfig(path)
	if err != nil {
		t.Fatalf("ParseConfig() error: %v", err)
	}

	if cfg.App.Name != "users" {
		t.Errorf("App.Name = %q, want users", cfg.App.Name)
	}
	if cfg.Server.HTTP.Port != 8080 {
		t.Errorf("HTTP.Port = %d, want 8080", cfg.Server.HTTP.Port)
	}
	if cfg.Server.Timeouts.Read != time.Second {
		t.Errorf("Read = %v, want 1s", cfg.Server.Timeouts.Read)
	}
	if cfg.Cache.UserTTL != 5*time.Minute {
		t.Errorf("UserTTL = %v, want 5m", cfg.Cache.UserTTL)
	}
}

func TestParseConfig_EmptyPath(t *testing.T) {
	cfg, err := ParseConfig("")

	if !errors.Is(err, ErrEmptyPath) {
		t.Fatalf("error = %v, want ErrEmptyPath", err)
	}
	if cfg != nil {
		t.Fatal("expected nil config")
	}
}

func TestParseConfig_MissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")

	cfg, err := ParseConfig(path)

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("error = %v, want os.ErrNotExist", err)
	}
	if cfg != nil {
		t.Fatal("expected nil config")
	}
}

func TestParseConfig_InvalidYAML(t *testing.T) {
	path := writeTestFile(t, "config.yaml", "app: [")

	cfg, err := ParseConfig(path)

	if err == nil {
		t.Fatal("expected YAML parsing error")
	}
	if cfg != nil {
		t.Fatal("expected nil config")
	}
}

func TestParseConfig_InvalidConfig(t *testing.T) {
	content := strings.Replace(
		validConfigYAML,
		"env: local",
		"env: staging",
		1,
	)
	path := writeTestFile(t, "config.yaml", content)

	cfg, err := ParseConfig(path)

	if err == nil {
		t.Fatal("expected validation error")
	}
	if cfg != nil {
		t.Fatal("expected nil config")
	}
}

func TestParseConfig_EnvironmentExpansion(t *testing.T) {
	t.Setenv("RIPPED_TEST_APP_NAME", "users-from-env")
	t.Setenv("RIPPED_TEST_PG_HOST", "")

	content := strings.Replace(
		validConfigYAML,
		"name: users",
		"name: ${RIPPED_TEST_APP_NAME}",
		1,
	)
	content = strings.Replace(
		content,
		"host: localhost",
		"host: ${RIPPED_TEST_PG_HOST:-localhost}",
		1,
	)

	path := writeTestFile(t, "config.yaml", content)

	cfg, err := ParseConfig(path)
	if err != nil {
		t.Fatalf("ParseConfig() error: %v", err)
	}

	if cfg.App.Name != "users-from-env" {
		t.Errorf("App.Name = %q, want users-from-env", cfg.App.Name)
	}
	if cfg.Server.HTTP.Host != "localhost" {
		t.Errorf("HTTP.Host = %q, want localhost", cfg.Server.HTTP.Host)
	}
}

func TestLoadContent_EnvironmentExpansion(t *testing.T) {
	const key = "RIPPED_CONFIG_TEST_VALUE"

	tests := []struct {
		name    string
		input   string
		value   string
		present bool
		want    string
	}{
		{
			name:    "braced variable",
			input:   "${" + key + "}",
			value:   "postgres",
			present: true,
			want:    "postgres",
		},
		{
			name:    "unbraced variable",
			input:   "$" + key,
			value:   "postgres",
			present: true,
			want:    "postgres",
		},
		{
			name:    "set value overrides fallback",
			input:   "${" + key + ":-localhost}",
			value:   "postgres",
			present: true,
			want:    "postgres",
		},
		{
			name:    "empty value uses fallback",
			input:   "${" + key + ":-localhost}",
			present: true,
			want:    "localhost",
		},
		{
			name:  "missing value uses fallback",
			input: "${" + key + ":-localhost}",
			want:  "localhost",
		},
		{
			name:  "missing value without fallback",
			input: "${" + key + "}",
			want:  "",
		},
		{
			name:  "fallback contains separator",
			input: "${" + key + ":-first:-second}",
			want:  "first:-second",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setenv also restores the original environment after the test.
			t.Setenv(key, tt.value)

			if !tt.present {
				if err := os.Unsetenv(key); err != nil {
					t.Fatalf("unset environment variable: %v", err)
				}
			}

			path := writeTestFile(t, "config.yaml", tt.input)

			got, err := loadContent(path)
			if err != nil {
				t.Fatalf("loadContent() error: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("content = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseYAML_Durations(t *testing.T) {
	type durations struct {
		Read time.Duration `yaml:"read"`
		Idle time.Duration `yaml:"idle"`
	}

	got, err := parseYAML[durations]([]byte(`
read: 100ms
idle: 1m30s
`))
	if err != nil {
		t.Fatalf("parseYAML() error: %v", err)
	}

	if got.Read != 100*time.Millisecond {
		t.Errorf("Read = %v, want 100ms", got.Read)
	}
	if got.Idle != 90*time.Second {
		t.Errorf("Idle = %v, want 1m30s", got.Idle)
	}
}

func TestParseYAML_InvalidDuration(t *testing.T) {
	type durations struct {
		Read time.Duration `yaml:"read"`
	}

	got, err := parseYAML[durations]([]byte("read: tomorrow"))

	if err == nil {
		t.Fatal("expected invalid duration error")
	}
	if got != nil {
		t.Fatal("expected nil result")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*Config)
		wantErr bool
	}{
		{
			name:   "valid config",
			change: func(*Config) {},
		},
		{
			name: "missing app name",
			change: func(c *Config) {
				c.App.Name = ""
			},
			wantErr: true,
		},
		{
			name: "invalid version",
			change: func(c *Config) {
				c.App.Version = "not-a-version"
			},
			wantErr: true,
		},
		{
			name: "invalid environment",
			change: func(c *Config) {
				c.App.Env = "staging"
			},
			wantErr: true,
		},
		{
			name: "IPv4 host",
			change: func(c *Config) {
				c.Server.HTTP.Host = "127.0.0.1"
			},
		},
		{
			name: "IPv6 host",
			change: func(c *Config) {
				c.Server.HTTP.Host = "::1"
			},
		},
		{
			name: "invalid host",
			change: func(c *Config) {
				c.Server.HTTP.Host = "bad host!"
			},
			wantErr: true,
		},
		{
			name: "zero port",
			change: func(c *Config) {
				c.Server.HTTP.Port = 0
			},
			wantErr: true,
		},
		{
			name: "negative port",
			change: func(c *Config) {
				c.Server.HTTP.Port = -1
			},
			wantErr: true,
		},
		{
			name: "port above maximum",
			change: func(c *Config) {
				c.Server.HTTP.Port = 65536
			},
			wantErr: true,
		},
		{
			name: "maximum valid port",
			change: func(c *Config) {
				c.Server.HTTP.Port = 65535
			},
		},
		{
			name: "timeout at minimum",
			change: func(c *Config) {
				c.Server.Timeouts.Read = 100 * time.Millisecond
			},
		},
		{
			name: "timeout below minimum",
			change: func(c *Config) {
				c.Server.Timeouts.Read = 100*time.Millisecond - time.Nanosecond
			},
			wantErr: true,
		},
		{
			name: "zero timeout",
			change: func(c *Config) {
				c.Server.Timeouts.Read = 0
			},
			wantErr: true,
		},
		{
			name: "zero cache TTL",
			change: func(c *Config) {
				c.Cache.UserTTL = 0
			},
		},
		{
			name: "negative cache TTL",
			change: func(c *Config) {
				c.Cache.UserTTL = -time.Second
			},
			wantErr: true,
		},
		{
			name: "negative Redis database",
			change: func(c *Config) {
				c.Cache.Redis.DB = -1
			},
			wantErr: true,
		},
		{
			name: "idle connections exceed open connections",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.MaxIdles = 11
				c.Persistence.Postgres.Conns.MaxOpens = 10
			},
			wantErr: true,
		},
		{
			name: "idle connections equal open connections",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.MaxIdles = 10
				c.Persistence.Postgres.Conns.MaxOpens = 10
			},
		},
		{
			name: "zero open connections",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.MaxOpens = 0
			},
			wantErr: true,
		},
		{
			name: "zero idle connections rejected by current rules",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.MaxIdles = 0
			},
			wantErr: true,
		},
		{
			name: "TLS enabled without paths",
			change: func(c *Config) {
				c.Server.HTTP.TLS.Enable = true
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newValidConfig(t)
			tt.change(cfg)

			err := validate(cfg)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateTLS(t *testing.T) {
	certPath := writeTestFile(t, "cert.pem", "placeholder")
	keyPath := writeTestFile(t, "key.pem", "placeholder")
	dirPath := t.TempDir()
	missingPath := filepath.Join(t.TempDir(), "missing.pem")

	tests := []struct {
		name    string
		cfg     TLS
		wantErr error
	}{
		{
			name: "disabled without files",
			cfg:  TLS{},
		},
		{
			name: "disabled with invalid paths",
			cfg: TLS{
				CertPath: missingPath,
				KeyPath:  missingPath,
			},
		},
		{
			name: "existing files",
			cfg: TLS{
				Enable:   true,
				CertPath: certPath,
				KeyPath:  keyPath,
			},
		},
		{
			name: "missing certificate",
			cfg: TLS{
				Enable:   true,
				CertPath: missingPath,
				KeyPath:  keyPath,
			},
			wantErr: ErrInvalidCertPath,
		},
		{
			name: "certificate is directory",
			cfg: TLS{
				Enable:   true,
				CertPath: dirPath,
				KeyPath:  keyPath,
			},
			wantErr: ErrInvalidCertPath,
		},
		{
			name: "empty certificate path",
			cfg: TLS{
				Enable:  true,
				KeyPath: keyPath,
			},
			wantErr: ErrInvalidCertPath,
		},
		{
			name: "missing key",
			cfg: TLS{
				Enable:   true,
				CertPath: certPath,
				KeyPath:  missingPath,
			},
			wantErr: ErrInvalidKeyPath,
		},
		{
			name: "key is directory",
			cfg: TLS{
				Enable:   true,
				CertPath: certPath,
				KeyPath:  dirPath,
			},
			wantErr: ErrInvalidKeyPath,
		},
		{
			name: "empty key path",
			cfg: TLS{
				Enable:   true,
				CertPath: certPath,
			},
			wantErr: ErrInvalidKeyPath,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTLS(&tt.cfg)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("validateTLS() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
