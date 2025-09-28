package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/hovanhoa/go-signoz-telegram/pkg/logger"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

// Config holds all configuration for our application
type Config struct {
	Server   ServerConfig
	Telegram TelegramConfig
	Logging  LoggingConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port string
}

// TelegramConfig holds Telegram bot configuration
type TelegramConfig struct {
	BotToken string
	ChatID   string
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		logger.Warnf("Warning: .env file not found or could not be loaded: %v", err)
	}

	config := &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
		},
		Telegram: TelegramConfig{
			BotToken: getEnv("TELEGRAM_BOT_TOKEN", ""),
			ChatID:   getEnv("TELEGRAM_CHAT_ID", ""),
		},
		Logging: LoggingConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
	}

	err := config.Validate()
	if err != nil {
		return nil, err
	}

	return config, nil
}

// Validate checks if all required configuration parameters are present and valid
func (c *Config) Validate() error {
	var errors []string

	// Validate server configuration
	if c.Server.Port == "" {
		errors = append(errors, "server port is required")
	} else if port, err := strconv.Atoi(c.Server.Port); err != nil || port <= 0 || port > 65535 {
		errors = append(errors, "server port must be a valid port number (1-65535)")
	}

	// Validate Telegram configuration
	if c.Telegram.BotToken == "" {
		errors = append(errors, "telegram bot token is required")
	}
	if c.Telegram.ChatID == "" {
		errors = append(errors, "telegram chat ID is required")
	}

	// Validate logging configuration
	validLogLevels := []string{"debug", "info", "warn", "warning", "error", "fatal", "panic"}
	if c.Logging.Level != "" {
		level := strings.ToLower(c.Logging.Level)
		valid := false
		for _, validLevel := range validLogLevels {
			if level == validLevel {
				valid = true
				break
			}
		}
		if !valid {
			errors = append(errors, fmt.Sprintf("invalid log level '%s', must be one of: %s", c.Logging.Level, strings.Join(validLogLevels, ", ")))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration validation failed: %s", strings.Join(errors, "; "))
	}

	return nil
}

// GetLogLevel converts the log level string to logrus.Level
func (c *Config) GetLogLevel() logrus.Level {
	switch strings.ToLower(c.Logging.Level) {
	case "debug":
		return logger.LevelDebug
	case "info":
		return logger.LevelInfo
	case "warn", "warning":
		return logger.LevelWarn
	case "error":
		return logger.LevelError
	case "fatal":
		return logger.LevelFatal
	default:
		return logger.LevelInfo
	}
}

// getEnv gets an environment variable with a fallback value
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// getEnvAsInt gets an environment variable as integer with a fallback value
func getEnvAsInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return fallback
}
