package handler

import (
	"fmt"
	"log"
	"net/http"

	"github.com/hovanhoa/go-signoz-telegram/internal/service"
)

// WebhookHandler struct holds the configuration for webhook handling
type WebhookHandler struct {
	configChatID string
}

// NewWebhookHandler creates a new WebhookHandler instance
func NewWebhookHandler(configChatID string) *WebhookHandler {
	return &WebhookHandler{
		configChatID: configChatID,
	}
}

// HandleWebhook handles incoming webhook requests and sends them to Telegram
func (wh *WebhookHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Create webhook service instance with config chat_id
	webhookService := service.NewWebhookService(wh.configChatID)

	// Process the webhook request
	err := webhookService.ProcessWebhookRequest(r)
	if err != nil {
		log.Printf("Error processing webhook request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Respond with success
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status": "success", "message": "Webhook received"}`)
}
