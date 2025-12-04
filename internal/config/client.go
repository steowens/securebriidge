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

// ClientConfig represents the client configuration
type ClientConfig struct {
	Client     ClientSettings  `yaml:"client"`
	LocalAPI   LocalAPISettings `yaml:"local_api"`
	Connection ConnectionSettings `yaml:"connection"`
	Logging    LoggingSettings  `yaml:"logging"`
	Metrics    MetricsSettings  `yaml:"metrics"`
}

// ClientSettings contains client-specific settings
type ClientSettings struct {
	ServerURL   string `yaml:"server_url"`
	APIKey      string `yaml:"api_key"`
	ApplianceID string `yaml:"appliance_id"`
	Name        string `yaml:"name"`
}

// LocalAPISettings contains settings for the local AI API
type LocalAPISettings struct {
	URL     string        `yaml:"url"`
	Type    string        `yaml:"type"` // "openai", "ollama", "custom"
	Timeout time.Duration `yaml:"timeout"`
}

// ConnectionSettings contains WebSocket connection settings
type ConnectionSettings struct {
	Reconnect            bool          `yaml:"reconnect"`
	ReconnectInterval    time.Duration `yaml:"reconnect_interval"`
	MaxReconnectInterval time.Duration `yaml:"max_reconnect_interval"`
	HeartbeatInterval    time.Duration `yaml:"heartbeat_interval"`
}

// LoadClientConfig loads client configuration from a YAML file
func LoadClientConfig(path string) (*ClientConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Expand environment variables in the config
	expandedData := os.ExpandEnv(string(data))

	var config ClientConfig
	if err := yaml.Unmarshal([]byte(expandedData), &config); err != nil {
		return nil, err
	}

	// Set defaults
	if config.LocalAPI.URL == "" {
		config.LocalAPI.URL = "http://localhost:11434"
	}
	if config.LocalAPI.Type == "" {
		config.LocalAPI.Type = "openai"
	}
	if config.LocalAPI.Timeout == 0 {
		config.LocalAPI.Timeout = 60 * time.Second
	}
	if config.Connection.ReconnectInterval == 0 {
		config.Connection.ReconnectInterval = 5 * time.Second
	}
	if config.Connection.MaxReconnectInterval == 0 {
		config.Connection.MaxReconnectInterval = 60 * time.Second
	}
	if config.Connection.HeartbeatInterval == 0 {
		config.Connection.HeartbeatInterval = 30 * time.Second
	}
	if config.Logging.Level == "" {
		config.Logging.Level = "info"
	}
	if config.Logging.Format == "" {
		config.Logging.Format = "json"
	}
	if config.Metrics.Port == 0 {
		config.Metrics.Port = 9091
	}

	return &config, nil
}
