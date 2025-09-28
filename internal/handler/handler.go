package handler

import (
	"net/http"
)

// SetupRouter creates and configures the HTTP router with all endpoints
func SetupRouter(configChatID string) *http.ServeMux {
	mux := http.NewServeMux()

	// Create webhook handler instance
	webhookHandler := NewWebhookHandler(configChatID)

	// Webhook endpoint with Telegram integration
	mux.HandleFunc("/webhook", webhookHandler.HandleWebhook)

	// Health check endpoint
	mux.HandleFunc("/health", HealthHandler)

	return mux
}
