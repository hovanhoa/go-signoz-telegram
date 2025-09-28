# SignOz Telegram Webhook Service

A Go-based webhook service that receives SignOz alerts and forwards them to Telegram channels or groups. This service acts as a bridge between SignOz observability platform and Telegram messaging for real-time alert notifications.

## Features

- **SignOz Integration**: Receives webhook payloads from SignOz alerts
- **Telegram Notifications**: Forwards alert descriptions to configured Telegram chats
- **Thread Support**: Supports Telegram group threads for organized alert discussions
- **Health Monitoring**: Built-in health check endpoint
- **Configurable Logging**: Multiple log levels with structured logging
- **Environment-based Configuration**: Easy deployment with environment variables

## Architecture

```
SignOz → Webhook Service → Telegram Bot API → Telegram Chat/Group
```

The service receives POST requests from SignOz webhooks, parses the alert payload, and sends formatted messages to Telegram using the Bot API.

## Project Structure

```
├── cmd/webhook/          # Main application entry point
├── config/              # Configuration management
├── internal/
│   ├── handler/         # HTTP request handlers
│   ├── model/          # Data models for SignOz webhooks
│   └── service/        # Business logic services
├── pkg/
│   ├── logger/         # Logging utilities
│   └── telegram/       # Telegram Bot API client
└── Makefile           # Build and run commands
```

## Prerequisites

- Go 1.24.4 or later
- Telegram Bot Token (from [@BotFather](https://t.me/botfather))
- Telegram Chat ID or Group ID

## Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/hovanhoa/go-signoz-telegram.git
   cd go-signoz-telegram
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Set up environment variables:**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

## Configuration

Create a `.env` file or set the following environment variables:

```bash
# Server Configuration
PORT=8080

# Telegram Configuration
TELEGRAM_BOT_TOKEN=your_bot_token_here
TELEGRAM_CHAT_ID=your_chat_id_here

# Logging Configuration
LOG_LEVEL=info
```

### Getting Telegram Credentials

1. **Bot Token**: 
   - Message [@BotFather](https://t.me/botfather) on Telegram
   - Create a new bot with `/newbot`
   - Copy the provided token

2. **Chat ID**:
   - For personal chats: Use your user ID
   - For groups: Add your bot to the group and use the group ID
   - You can get IDs using [@userinfobot](https://t.me/userinfobot)

## Usage

### Running the Service

**Using Make:**
```bash
make run
```

**Using Go directly:**
```bash
go run cmd/webhook/main.go
```

The service will start on the configured port (default: 8080).

### Endpoints

- **POST `/webhook`**: Receives SignOz webhook payloads
- **GET `/health`**: Health check endpoint

### SignOz Webhook Configuration

Configure SignOz to send webhooks to:
```
http://your-server:8080/webhook
```

The service expects SignOz webhook payloads in the following format:

```json
{
  "status": "firing",
  "commonLabels": {
    "thread_id": "123",
    "service": "my-service",
    "type": "alert"
  },
  "commonAnnotations": {
    "description": "Alert description here"
  }
}
```

## API Reference

### Webhook Endpoint

**POST** `/webhook`

Receives SignOz alert webhooks and forwards them to Telegram.

**Request Body:**
```json
{
  "status": "firing|resolved",
  "commonLabels": {
    "thread_id": "string",
    "service": "string", 
    "type": "string"
  },
  "commonAnnotations": {
    "description": "string"
  }
}
```

**Response:**
```json
{
  "status": "success",
  "message": "Webhook received"
}
```

### Health Check

**GET** `/health`

Returns service health status.

**Response:**
```json
{
  "status": "healthy",
  "service": "webhook-server"
}
```

## Development

### Building

```bash
go build -o bin/webhook cmd/webhook/main.go
```

### Running Tests

```bash
go test ./...
```

### Logging

The service uses structured logging with configurable levels:

- `debug`: Detailed debug information
- `info`: General information (default)
- `warn`: Warning messages
- `error`: Error messages
- `fatal`: Fatal errors (exits application)

## Docker Support

Create a `Dockerfile`:

```dockerfile
FROM golang:1.24.4-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o webhook cmd/webhook/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/webhook .
EXPOSE 8080
CMD ["./webhook"]
```

Build and run:
```bash
docker build -t signoz-telegram-webhook .
docker run -p 8080:8080 --env-file .env signoz-telegram-webhook
```

## Troubleshooting

### Common Issues

1. **Telegram Bot Token Invalid**
   - Verify the token is correct
   - Ensure the bot is not deleted or disabled

2. **Chat ID Not Found**
   - Verify the chat ID is correct
   - Ensure the bot is added to the group (for group chats)
   - Check if the bot has permission to send messages

3. **Webhook Not Receiving Data**
   - Check SignOz webhook configuration
   - Verify network connectivity
   - Check service logs for errors

### Debugging

Enable debug logging:
```bash
LOG_LEVEL=debug go run cmd/webhook/main.go
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.
