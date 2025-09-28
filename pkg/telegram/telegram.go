package telegram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Client represents a Telegram bot client
type Client struct {
	token  string
	client *http.Client
}

// MessageRequest represents the request payload for sending a message
type MessageRequest struct {
	ChatID                string `json:"chat_id"`
	MessageThreadID       int    `json:"message_thread_id,omitempty"`
	Text                  string `json:"text"`
	ParseMode             string `json:"parse_mode,omitempty"`
	DisableWebPagePreview bool   `json:"disable_web_page_preview,omitempty"`
}

// MessageResponse represents the response from Telegram API
type MessageResponse struct {
	OK     bool `json:"ok"`
	Result struct {
		MessageID int `json:"message_id"`
		From      struct {
			ID        int64  `json:"id"`
			IsBot     bool   `json:"is_bot"`
			FirstName string `json:"first_name"`
			Username  string `json:"username"`
		} `json:"from"`
		Chat struct {
			ID    int64  `json:"id"`
			Title string `json:"title"`
			Type  string `json:"type"`
		} `json:"chat"`
		Date int64  `json:"date"`
		Text string `json:"text"`
	} `json:"result"`
	ErrorCode   int    `json:"error_code,omitempty"`
	Description string `json:"description,omitempty"`
}

var telegramClient *Client

// Init initializes the Telegram client with the provided token
func Init(token string) {
	telegramClient = &Client{
		token:  token,
		client: &http.Client{},
	}
}

// SendMessage sends a message to a Telegram chat
// Parameters:
//   - chatID: The chat ID to send the message to
//   - threadID: The thread ID for group discussions (optional, pass 0 to ignore)
//   - message: The message text to send
func SendMessage(chatID string, threadID int, message string) error {
	if telegramClient == nil {
		return fmt.Errorf("telegram client not initialized, call Init() first")
	}

	if telegramClient.token == "" {
		return fmt.Errorf("telegram token is empty")
	}

	// Prepare the request payload
	payload := MessageRequest{
		ChatID:                chatID,
		Text:                  message,
		ParseMode:             "HTML",
		DisableWebPagePreview: true,
	}

	// Add thread ID if provided
	if threadID > 0 {
		payload.MessageThreadID = threadID
	}

	// Convert to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create the request
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", telegramClient.token)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Send the request
	resp, err := telegramClient.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// Parse the response
	var messageResp MessageResponse
	if err := json.Unmarshal(body, &messageResp); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Check if the request was successful
	if !messageResp.OK {
		return fmt.Errorf("telegram API error: %s (code: %d)", messageResp.Description, messageResp.ErrorCode)
	}

	return nil
}

// SendMessageToThread is a convenience function for sending messages to specific threads
func SendMessageToThread(chatID string, threadID int, message string) error {
	return SendMessage(chatID, threadID, message)
}

// SendMessageToChat is a convenience function for sending messages to chats without threads
func SendMessageToChat(chatID string, message string) error {
	return SendMessage(chatID, 0, message)
}

// GetClient returns the current telegram client instance
func GetClient() *Client {
	return telegramClient
}

// IsInitialized checks if the telegram client is initialized
func IsInitialized() bool {
	return telegramClient != nil && telegramClient.token != ""
}
