package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Port            int `yaml:"port"`
		ReadTimeoutSec  int `yaml:"read_timeout_seconds"`
		WriteTimeoutSec int `yaml:"write_timeout_seconds"`
		IdleTimeoutSec  int `yaml:"idle_timeout_seconds"`
		ShutdownSec     int `yaml:"shutdown_timeout_seconds"`
	} `yaml:"server"`

	Services struct {
		AuthURL     string `yaml:"auth_url"`
		IAMCoreURL  string `yaml:"iam_core_url"`
		UserURL     string `yaml:"user_url"`
		RoleURL     string `yaml:"role_url"`
		UserRoleURL string `yaml:"userrole_url"`
		ProfileURL  string `yaml:"profile_url"`
	} `yaml:"services"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	overrideString(&cfg.Services.AuthURL, "AUTH_SERVICE_URL")
	overrideString(&cfg.Services.AuthURL, "IDENTITY_SERVICE_URL")
	overrideString(&cfg.Services.IAMCoreURL, "IAM_CORE_SERVICE_URL")
	overrideString(&cfg.Services.UserURL, "USER_SERVICE_URL")
	overrideString(&cfg.Services.RoleURL, "ROLE_SERVICE_URL")
	overrideString(&cfg.Services.UserRoleURL, "USERROLE_SERVICE_URL")
	overrideString(&cfg.Services.ProfileURL, "USER_PROFILE_SERVICE_URL")
	overrideInt(&cfg.Server.Port, "SERVER_PORT")

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8088
	}
	if cfg.Server.ReadTimeoutSec <= 0 {
		cfg.Server.ReadTimeoutSec = 10
	}
	if cfg.Server.WriteTimeoutSec <= 0 {
		cfg.Server.WriteTimeoutSec = 15
	}
	if cfg.Server.IdleTimeoutSec <= 0 {
		cfg.Server.IdleTimeoutSec = 60
	}
	if cfg.Server.ShutdownSec <= 0 {
		cfg.Server.ShutdownSec = 10
	}
	if cfg.Services.AuthURL == "" {
		cfg.Services.AuthURL = "http://localhost:3010"
	}
	if cfg.Services.IAMCoreURL == "" {
		cfg.Services.IAMCoreURL = ""
	}
	if cfg.Services.UserURL == "" {
		cfg.Services.UserURL = "http://localhost:8080"
	}
	if cfg.Services.RoleURL == "" {
		cfg.Services.RoleURL = "http://localhost:8081"
	}
	if cfg.Services.UserRoleURL == "" {
		cfg.Services.UserRoleURL = "http://localhost:8082"
	}
	if cfg.Services.ProfileURL == "" {
		cfg.Services.ProfileURL = "http://localhost:8083"
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) validate() error {
	if c.Server.Port <= 0 {
		return fmt.Errorf("server.port must be > 0")
	}
	for name, raw := range map[string]string{
		"auth_url":     c.Services.AuthURL,
		"iam_core_url": c.Services.IAMCoreURL,
		"user_url":     c.Services.UserURL,
		"role_url":     c.Services.RoleURL,
		"userrole_url": c.Services.UserRoleURL,
		"profile_url":  c.Services.ProfileURL,
	} {
		if raw == "" && name == "iam_core_url" {
			continue
		}
		if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
			return fmt.Errorf("services.%s must start with http:// or https://", name)
		}
	}
	return nil
}

func overrideString(dest *string, key string) {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		*dest = v
	}
}

func overrideInt(dest *int, key string) {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*dest = n
		}
	}
}
