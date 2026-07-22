// Package config provides a simple configuration file parser.
package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"

	"github.com/sirupsen/logrus"
)

// Config represents the configuration file content.
type Config struct {
	Host    string `json:"host"`
	Port    int    `json:"port"`
	MaxSize int    `json:"max_size"`
}

// LoadConfig loads the configuration from the specified file.
func LoadConfig(filename string) (*Config, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := &Config{}
	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("failed to parse JSON config: %w", err)
	}

	return config, nil
}

// ValidateConfig checks the loaded configuration for validity.
func ValidateConfig(config *Config) error {
	if config.Host == "" {
		return fmt.Errorf("host cannot be empty")
	}

	if config.Port <= 0 {
		return fmt.Errorf("invalid port: %d", config.Port)
	}

	if config.MaxSize <= 0 {
		return fmt.Errorf("max size must be a positive integer")
	}

	return nil
}

func init() {
	logrus.SetLevel(logrus.DebugLevel)
}

func main() {
	// This is a simple example usage.
	config, err := LoadConfig("config.json")
	if err != nil {
		logrus.Fatal(err)
	}

	if err := ValidateConfig(config); err != nil {
		logrus.Fatal(err)
	}

	logrus.Debugf("Loaded config: %+v", config)
}