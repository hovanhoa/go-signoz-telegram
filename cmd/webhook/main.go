package main

import (
	"net/http"

	"github.com/hovanhoa/go-signoz-telegram/config"
	"github.com/hovanhoa/go-signoz-telegram/internal/handler"
	"github.com/hovanhoa/go-signoz-telegram/pkg/logger"
	"github.com/hovanhoa/go-signoz-telegram/pkg/telegram"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load configuration:", err)
	}

	// Initialize logger with config level
	logger.Init(nil, cfg.GetLogLevel())

	// Initialize Telegram client if token is provided
	if cfg.Telegram.BotToken != "" {
		telegram.Init(cfg.Telegram.BotToken)
		logger.Info("Telegram client initialized")
		logger.Infof("Telegram Chat ID: %s", cfg.Telegram.ChatID)
	} else {
		logger.Warn("Telegram bot token not provided, telegram functionality disabled")
	}

	// Setup router with all endpoints
	mux := handler.SetupRouter(cfg.Telegram.ChatID)

	logger.Infof("Starting webhook server on port %s", cfg.Server.Port)
	logger.Infof("Webhook endpoint: http://localhost:%s/webhook", cfg.Server.Port)
	logger.Infof("Log level: %s", cfg.Logging.Level)

	if err := http.ListenAndServe(":"+cfg.Server.Port, mux); err != nil {
		logger.Fatal("Server failed to start:", err)
	}
}
