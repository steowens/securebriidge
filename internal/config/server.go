// Copyright (c) 2025 Steve
//
// This file is part of SecureBridge.
//
// SecureBridge is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// SecureBridge is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with SecureBridge. If not, see <https://www.gnu.org/licenses/>.
package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// ServerConfig represents the server configuration
type ServerConfig struct {
	Server  ServerSettings  `yaml:"server"`
	Auth    AuthSettings    `yaml:"auth"`
	Fallback FallbackSettings `yaml:"fallback"`
	Routing RoutingSettings `yaml:"routing"`
	Logging LoggingSettings `yaml:"logging"`
	Metrics MetricsSettings `yaml:"metrics"`
}

// ServerSettings contains server-specific settings
type ServerSettings struct {
	Port int        `yaml:"port"`
	TLS  TLSSettings `yaml:"tls"`
}

// TLSSettings contains TLS configuration
type TLSSettings struct {
	Enabled bool   `yaml:"enabled"`
	Cert    string `yaml:"cert"`
	Key     string `yaml:"key"`
}

// AuthSettings contains authentication configuration
type AuthSettings struct {
	APIKeys       []APIKey       `yaml:"api_keys"`
	ApplianceKeys []ApplianceKey `yaml:"appliance_keys"`
}

// APIKey represents an API key for external clients
type APIKey struct {
	Key       string `yaml:"key"`
	Name      string `yaml:"name"`
	RateLimit int    `yaml:"rate_limit"` // requests per minute
}

// ApplianceKey represents an authentication key for appliances
type ApplianceKey struct {
	Key  string `yaml:"key"`
	Name string `yaml:"name"`
}

// FallbackSettings contains fallback provider configuration
type FallbackSettings struct {
	Enabled  bool   `yaml:"enabled"`
	Provider string `yaml:"provider"` // "anthropic" or "openai"
	APIKey   string `yaml:"api_key"`
	Trigger  string `yaml:"trigger"` // "appliance_unavailable", "high_latency", "always"
}

// RoutingSettings contains request routing configuration
type RoutingSettings struct {
	Strategy            string        `yaml:"strategy"` // "round_robin", "least_connections", "random"
	HealthCheckInterval time.Duration `yaml:"health_check_interval"`
	RequestTimeout      time.Duration `yaml:"request_timeout"`
}

// LoggingSettings contains logging configuration
type LoggingSettings struct {
	Level  string `yaml:"level"`  // "debug", "info", "warn", "error"
	Format string `yaml:"format"` // "json" or "text"
}

// MetricsSettings contains metrics configuration
type MetricsSettings struct {
	Enabled bool   `yaml:"enabled"`
	Port    int    `yaml:"port"`
	Path    string `yaml:"path"`
}

// LoadServerConfig loads server configuration from a YAML file
func LoadServerConfig(path string) (*ServerConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Expand environment variables in the config
	expandedData := os.ExpandEnv(string(data))

	var config ServerConfig
	if err := yaml.Unmarshal([]byte(expandedData), &config); err != nil {
		return nil, err
	}

	// Set defaults
	if config.Server.Port == 0 {
		config.Server.Port = 8080
	}
	if config.Metrics.Port == 0 {
		config.Metrics.Port = 9090
	}
	if config.Metrics.Path == "" {
		config.Metrics.Path = "/metrics"
	}
	if config.Logging.Level == "" {
		config.Logging.Level = "info"
	}
	if config.Logging.Format == "" {
		config.Logging.Format = "json"
	}
	if config.Routing.Strategy == "" {
		config.Routing.Strategy = "round_robin"
	}
	if config.Routing.HealthCheckInterval == 0 {
		config.Routing.HealthCheckInterval = 30 * time.Second
	}
	if config.Routing.RequestTimeout == 0 {
		config.Routing.RequestTimeout = 60 * time.Second
	}

	return &config, nil
}
