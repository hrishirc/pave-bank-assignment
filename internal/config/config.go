package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Temporal YAML configuration structure
type TemporalYAMLConfig struct {
	Temporal TemporalConnection `yaml:"temporal"`
}

type TemporalConnection struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

// Global configuration instance
var Config *TemporalConfig

// TemporalConfig holds Temporal connection configuration
type TemporalConfig struct {
	Host string // Externalized host
	Port string // Externalized port
}

// init loads configuration when package is initialized
func init() {
	if err := LoadConfig(); err != nil {
		// Log error but don't panic - allow graceful degradation
		fmt.Printf("Warning: Failed to load Temporal configuration: %v\n", err)
	}
}

// LoadConfig loads the Temporal configuration from YAML file
func LoadConfig() error {
	configFile := "temporal-config.yaml"

	data, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("failed to read config file %s: %w", configFile, err)
	}

	var yamlConfig TemporalYAMLConfig
	err = yaml.Unmarshal(data, &yamlConfig)
	if err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Initialize global config with just connection info
	Config = &TemporalConfig{
		Host: yamlConfig.Temporal.Host,
		Port: yamlConfig.Temporal.Port,
	}

	return nil
}

// GetHostPort combines host and port for Temporal client connection
func GetHostPort() string {
	if Config == nil {
		// Fallback to defaults if not loaded
		return "localhost:7233"
	}
	return Config.Host + ":" + Config.Port
}

// GetTemporalConfig returns the loaded Temporal configuration
func GetTemporalConfig() *TemporalConfig {
	return Config
}
