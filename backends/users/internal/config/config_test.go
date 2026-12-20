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
    sslmode: disable
    credentials:
      user: postgres
      password: secret
    db: ripped
    conns:
      max: 10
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
	if cfg == nil {
		t.Fatal("expected non-nil config")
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
	if cfg.Persistence.Postgres.SSLMode != "disable" {
		t.Errorf(
			"Postgres.SSLMode = %q, want disable",
			cfg.Persistence.Postgres.SSLMode,
		)
	}
	if cfg.Persistence.Postgres.Conns.Max != 10 {
		t.Errorf(
			"Postgres.Conns.Max = %d, want 10",
			cfg.Persistence.Postgres.Conns.Max,
		)
	}
	if cfg.Persistence.Postgres.Conns.MaxIdleTime != time.Minute {
		t.Errorf(
			"Postgres.Conns.MaxIdleTime = %v, want 1m",
			cfg.Persistence.Postgres.Conns.MaxIdleTime,
		)
	}
	if cfg.Persistence.Postgres.Conns.MaxLifetime != time.Hour {
		t.Errorf(
			"Postgres.Conns.MaxLifetime = %v, want 1h",
			cfg.Persistence.Postgres.Conns.MaxLifetime,
		)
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
		"host: localhost\n    port: 5432",
		"host: ${RIPPED_TEST_PG_HOST:-localhost}\n    port: 5432",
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
	if cfg.Persistence.Postgres.Host != "localhost" {
		t.Errorf(
			"Postgres.Host = %q, want localhost",
			cfg.Persistence.Postgres.Host,
		)
	}
}

func TestParseConfig_InvalidTLS(t *testing.T) {
	content := strings.Replace(
		validConfigYAML,
		"enable: false",
		"enable: true",
		1,
	)
	path := writeTestFile(t, "config.yaml", content)

	cfg, err := ParseConfig(path)

	if !errors.Is(err, ErrInvalidCertPath) {
		t.Fatalf("error = %v, want ErrInvalidCertPath", err)
	}
	if cfg != nil {
		t.Fatal("expected nil config")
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
			name:    "empty value without fallback",
			input:   "${" + key + "}",
			present: true,
			want:    "",
		},
		{
			name:  "empty fallback",
			input: "${" + key + ":-}",
			want:  "",
		},
		{
			name:  "fallback contains separator",
			input: "${" + key + ":-first:-second}",
			want:  "first:-second",
		},
		{
			name:  "plain text",
			input: "localhost",
			want:  "localhost",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
			name: "missing host",
			change: func(c *Config) {
				c.Server.HTTP.Host = ""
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
			name: "minimum valid port",
			change: func(c *Config) {
				c.Server.HTTP.Port = 1
			},
		},
		{
			name: "maximum valid port",
			change: func(c *Config) {
				c.Server.HTTP.Port = 65535
			},
		},
		{
			name: "read timeout at minimum",
			change: func(c *Config) {
				c.Server.Timeouts.Read = 100 * time.Millisecond
			},
		},
		{
			name: "read timeout below minimum",
			change: func(c *Config) {
				c.Server.Timeouts.Read =
					100*time.Millisecond - time.Nanosecond
			},
			wantErr: true,
		},
		{
			name: "zero write timeout",
			change: func(c *Config) {
				c.Server.Timeouts.Write = 0
			},
			wantErr: true,
		},
		{
			name: "negative idle timeout",
			change: func(c *Config) {
				c.Server.Timeouts.Idle = -time.Second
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
			name: "missing Redis user",
			change: func(c *Config) {
				c.Cache.Redis.Credentials.User = ""
			},
			wantErr: true,
		},
		{
			name: "missing Postgres user",
			change: func(c *Config) {
				c.Persistence.Postgres.Credentials.User = ""
			},
			wantErr: true,
		},
		{
			name: "empty passwords allowed",
			change: func(c *Config) {
				c.Persistence.Postgres.Credentials.Password = ""
				c.Cache.Redis.Credentials.Password = ""
			},
		},
		{
			name: "missing Postgres database",
			change: func(c *Config) {
				c.Persistence.Postgres.DB = ""
			},
			wantErr: true,
		},
		{
			name: "missing migrations path",
			change: func(c *Config) {
				c.Persistence.MigrationsPath = ""
			},
			wantErr: true,
		},
		{
			name: "zero max connections",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.Max = 0
			},
			wantErr: true,
		},
		{
			name: "minimum max connections",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.Max = 1
			},
		},
		{
			name: "connection idle time at minimum",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.MaxIdleTime =
					100 * time.Millisecond
			},
		},
		{
			name: "connection idle time below minimum",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.MaxIdleTime =
					100*time.Millisecond - time.Nanosecond
			},
			wantErr: true,
		},
		{
			name: "connection lifetime at minimum",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.MaxLifetime =
					100 * time.Millisecond
			},
		},
		{
			name: "connection lifetime below minimum",
			change: func(c *Config) {
				c.Persistence.Postgres.Conns.MaxLifetime =
					100*time.Millisecond - time.Nanosecond
			},
			wantErr: true,
		},
		{
			name: "missing JWT private path",
			change: func(c *Config) {
				c.JWT.PrivatePath = ""
			},
			wantErr: true,
		},
		{
			name: "missing JWT public path",
			change: func(c *Config) {
				c.JWT.PublicPath = ""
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
				t.Fatalf(
					"validate() error = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestValidate_SSLMode(t *testing.T) {
	tests := []struct {
		name    string
		mode    string
		wantErr bool
	}{
		{name: "disable", mode: "disable"},
		{name: "allow", mode: "allow"},
		{name: "prefer", mode: "prefer"},
		{name: "require", mode: "require"},
		{name: "verify-ca", mode: "verify-ca"},
		{name: "verify-full", mode: "verify-full"},
		{name: "empty", mode: "", wantErr: true},
		{name: "invalid", mode: "invalid", wantErr: true},
		{name: "uppercase", mode: "REQUIRE", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newValidConfig(t)
			cfg.Persistence.Postgres.SSLMode = tt.mode

			err := validate(cfg)
			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"validate() error = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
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
				t.Fatalf(
					"validateTLS() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}
