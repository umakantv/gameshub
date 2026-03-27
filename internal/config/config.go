package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	DatabasePath string
	ServerPort   string
	AppEnv       string
}

func Load() (*Config, error) {
	// Start with OS environment variables (highest priority)
	config := &Config{
		DatabasePath: getEnvOrDefault("DATABASE_PATH", "gameshub.db"),
		ServerPort:   getEnvOrDefault("SERVER_PORT", "8080"),
		AppEnv:       getEnvOrDefault("APP_ENV", "development"),
	}

	// Load .env file (lower priority - only fills in missing values)
	file, err := os.Open(".env")
	if err != nil {
		if os.IsNotExist(err) {
			return config, nil
		}
		return nil, fmt.Errorf("failed to open .env file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Only set from .env if not already set from OS env
		switch key {
		case "DATABASE_PATH":
			if config.DatabasePath == "gameshub.db" && os.Getenv("DATABASE_PATH") == "" {
				config.DatabasePath = value
			}
		case "SERVER_PORT":
			if config.ServerPort == "8080" && os.Getenv("SERVER_PORT") == "" {
				config.ServerPort = value
			}
		case "APP_ENV":
			if config.AppEnv == "development" && os.Getenv("APP_ENV") == "" {
				config.AppEnv = value
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read .env file: %w", err)
	}

	return config, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}
