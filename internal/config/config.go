// Package config handles configuration loading from YAML files and environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config represents the complete application configuration.
type Config struct {
	Node    NodeConfig    `yaml:"node"`
	Peer    PeerConfig    `yaml:"peer"`
	Logging LoggingConfig `yaml:"logging"`
}

// NodeConfig contains Ergo node connection settings.
type NodeConfig struct {
	Host    string `yaml:"host"`
	Port    int    `yaml:"port"`
	Network string `yaml:"network"` // "mainnet" or "testnet"
}

// PeerConfig contains local peer identity settings.
type PeerConfig struct {
	AgentName string `yaml:"agent_name"`
	PeerName  string `yaml:"peer_name"`
	Version   string `yaml:"version"`
}

// LoggingConfig contains logging settings.
type LoggingConfig struct {
	Level      string `yaml:"level"`
	File       string `yaml:"file"`
	MaxSizeMB  int    `yaml:"max_size_mb"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAgeDays int    `yaml:"max_age_days"`
	Compress   bool   `yaml:"compress"`
}

// IsTestnet returns true if the network is configured as testnet.
func (c *Config) IsTestnet() bool {
	return strings.ToLower(c.Node.Network) == "testnet"
}

// Load reads configuration from a YAML file and applies environment variable overrides.
func Load(path string) (*Config, error) {
	cfg := &Config{}

	// Set defaults
	cfg.setDefaults()

	// Load from file if it exists
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("failed to read config file: %w", err)
			}
			// File doesn't exist, continue with defaults
		} else {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("failed to parse config file: %w", err)
			}
		}
	}

	// Apply environment variable overrides
	cfg.applyEnvOverrides()

	// Validate
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

func (c *Config) setDefaults() {
	c.Node.Host = "127.0.0.1"
	c.Node.Port = 9030
	c.Node.Network = "mainnet"

	c.Peer.AgentName = "ergonnection-go"
	c.Peer.PeerName = "ergonnection-go-client"
	c.Peer.Version = "5.0.24"

	c.Logging.Level = "info"
	c.Logging.MaxSizeMB = 100
	c.Logging.MaxBackups = 3
	c.Logging.MaxAgeDays = 28
	c.Logging.Compress = true
}

func (c *Config) applyEnvOverrides() {
	// Node settings
	if v := os.Getenv("ERGO_NODE_HOST"); v != "" {
		c.Node.Host = v
	}
	if v := os.Getenv("ERGO_NODE_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			c.Node.Port = port
		}
	}
	if v := os.Getenv("ERGO_NETWORK"); v != "" {
		c.Node.Network = v
	}

	// Peer settings
	if v := os.Getenv("ERGO_AGENT_NAME"); v != "" {
		c.Peer.AgentName = v
	}
	if v := os.Getenv("ERGO_PEER_NAME"); v != "" {
		c.Peer.PeerName = v
	}
	if v := os.Getenv("ERGO_VERSION"); v != "" {
		c.Peer.Version = v
	}

	// Logging settings
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		c.Logging.Level = v
	}
	if v := os.Getenv("LOG_FILE"); v != "" {
		c.Logging.File = v
	}
}

func (c *Config) validate() error {
	if c.Node.Host == "" {
		return fmt.Errorf("node.host is required")
	}
	if c.Node.Port <= 0 || c.Node.Port > 65535 {
		return fmt.Errorf("node.port must be between 1 and 65535")
	}

	network := strings.ToLower(c.Node.Network)
	if network != "mainnet" && network != "testnet" {
		return fmt.Errorf("node.network must be 'mainnet' or 'testnet'")
	}

	if c.Peer.AgentName == "" {
		return fmt.Errorf("peer.agent_name is required")
	}
	if len(c.Peer.AgentName) > 255 {
		return fmt.Errorf("peer.agent_name is too long (max 255)")
	}
	if c.Peer.PeerName == "" {
		return fmt.Errorf("peer.peer_name is required")
	}
	if len(c.Peer.PeerName) > 255 {
		return fmt.Errorf("peer.peer_name is too long (max 255)")
	}

	level := strings.ToLower(c.Logging.Level)
	if level != "debug" && level != "info" && level != "warn" && level != "error" {
		return fmt.Errorf("logging.level must be one of: debug, info, warn, error")
	}

	return nil
}


