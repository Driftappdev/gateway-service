package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		HTTPPort        int `yaml:"http_port"`
		ReadTimeoutSec  int `yaml:"read_timeout_sec"`
		WriteTimeoutSec int `yaml:"write_timeout_sec"`
	} `yaml:"server"`
	Services struct {
		RoutingGRPC string `yaml:"routing_grpc"`
		PricingGRPC string `yaml:"pricing_grpc"`
		RiskGRPC    string `yaml:"risk_grpc"`
		TravelHTTP  string `yaml:"travel_http"`
		OrderHTTP   string `yaml:"order_http"`
	} `yaml:"services"`
	Runtime struct {
		RequestTimeoutSec int `yaml:"request_timeout_sec"`
	} `yaml:"runtime"`
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(b, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Server.HTTPPort == 0 {
		cfg.Server.HTTPPort = 8090
	}
	if cfg.Server.ReadTimeoutSec == 0 {
		cfg.Server.ReadTimeoutSec = 10
	}
	if cfg.Server.WriteTimeoutSec == 0 {
		cfg.Server.WriteTimeoutSec = 15
	}
	if cfg.Runtime.RequestTimeoutSec == 0 {
		cfg.Runtime.RequestTimeoutSec = 5
	}
	if cfg.Services.OrderHTTP == "" {
		cfg.Services.OrderHTTP = "http://order-service:8080"
	}
	return cfg, nil
}

func (c *Config) RequestTimeout() time.Duration {
	return time.Duration(c.Runtime.RequestTimeoutSec) * time.Second
}
