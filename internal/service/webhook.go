package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/hovanhoa/go-signoz-telegram/internal/model"
	"github.com/hovanhoa/go-signoz-telegram/pkg/logger"
	"github.com/hovanhoa/go-signoz-telegram/pkg/telegram"
)

// WebhookService handles the webhook functionality
type WebhookService struct {
	configChatID string
}

// NewWebhookService creates a new WebhookService instance
func NewWebhookService(configChatID string) *WebhookService {
	return &WebhookService{
		configChatID: configChatID,
	}
}

// ProcessWebhookRequest processes incoming webhook requests
func (ws *WebhookService) ProcessWebhookRequest(r *http.Request) error {
	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read request body: %w", err)
	}
	defer r.Body.Close()

	// Try to parse SignOz webhook payload
	var signozWebhook model.SigNozWebhook

	if err := json.Unmarshal(body, &signozWebhook); err != nil {
		return fmt.Errorf("failed to unmarshal signoz webhook: %w", err)
	}

	// Send message to Telegram if configured and client is initialized
	if telegram.IsInitialized() && ws.configChatID != "" {
		// Create a simple message with just the description
		message := signozWebhook.CommonAnnotations.Description

		// Send to Telegram
		threadID, _ := strconv.Atoi(signozWebhook.CommonLabels.ThreadID)
		err := telegram.SendMessage(ws.configChatID, threadID, message)
		if err != nil {
			logger.Errorf("Failed to send message to Telegram: %v", err)

			return fmt.Errorf("failed to send message to Telegram: %w", err)
		}

		logger.WithFields(logger.Fields{
			"chat_id":   ws.configChatID,
			"thread_id": signozWebhook.CommonLabels.ThreadID,
		}).Info("Message sent to Telegram successfully")
	}

	return nil
}
