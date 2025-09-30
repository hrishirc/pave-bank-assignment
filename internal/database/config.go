package database

import (
	"fmt"
	"time"
)

// Config holds database configuration
type Config struct {
	DriverName string `encore:"secret" json:"driver_name"`
	DataSource string `encore:"secret" json:"data_source"`

	// Connection pool settings
	MaxOpenConns int           `json:"max_open_conns"`
	MaxIdleConns int           `json:"max_idle_conns"`
	MaxLifetime  time.Duration `json:"max_lifetime"`

	// Migrations
	MigrationsDir string `json:"migrations_dir"`
}

// GetConfig returns database configuration from environment
func GetConfig() (*Config, error) {
	cfg := &Config{
		DriverName: "sqlite3",  // Default to SQLite for demo
		DataSource: ":memory:", // Default to in-memory for testing

		MaxOpenConns: 10,
		MaxIdleConns: 5,
		MaxLifetime:  time.Hour,

		MigrationsDir: "./internal/database/migrations",
	}

	// In Encore, these would be loaded from secrets/environment
	// For now, using sensible defaults for development

	return cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.DriverName == "" {
		return fmt.Errorf("driver name cannot be empty")
	}

	if c.DataSource == "" {
		return fmt.Errorf("data source cannot be empty")
	}

	if c.MaxOpenConns < 0 {
		return fmt.Errorf("max open connections cannot be negative")
	}

	if c.MaxIdleConns < 0 {
		return fmt.Errorf("max idle connections cannot be negative")
	}

	if c.MaxLifetime < 0 {
		return fmt.Errorf("max lifetime cannot be negative")
	}

	return nil
}
