# Slack Webhook Lambda Function (Go)

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![AWS Lambda](https://img.shields.io/badge/AWS-Lambda-FF9900?style=flat&logo=amazon-aws)](https://aws.amazon.com/lambda/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![SAM CLI](https://img.shields.io/badge/SAM-CLI-orange?style=flat&logo=amazon-aws)](https://aws.amazon.com/serverless/sam/)
[![Slack](https://img.shields.io/badge/Slack-Webhook-4A154B?style=flat&logo=slack)](https://api.slack.com/messaging/webhooks)

High-performance AWS Lambda function written in Go for sending messages to Slack channels via webhook.

## 📚 Documentation

- **[Integration Guide](INTEGRATION.md)** - Complete API documentation and integration patterns
  - Request/response formats
  - Error handling and best practices
  - Testing and troubleshooting
- **[Code Examples](examples/)** - Ready-to-use client implementations in multiple languages
  - Complete working examples with dependencies
  - Quick start guides for each language

## Features

- 🔐 **Multi-channel webhook support** - Each Slack channel has its own webhook URL stored securely in AWS Secrets Manager
- 📢 **Dynamic channel selection** - Route messages to different channels with automatic webhook lookup (default: `#alerts`)
- 🎨 **Full Slack Block Kit support** - Rich messages, buttons, dropdowns, and interactive elements
- 🌈 **Color-coded attachments** - Auto-colored based on log level (good, warning, danger) or custom hex colors
- 📊 **Metadata fields** - Environment, app, service, and log level with auto-formatting
- 🏷️ **Auto-formatted environment badges** - 🔴 Production, 🟡 Staging, 🟢 Development
- ⚙️ **Additional Slack features** - Custom username, emoji icons, thread replies, and broadcast
- 🚀 **Easy deployment** - One-command deployment with automated script or Makefile
- ⚡ **Fast cold starts** - Go runtime (~50ms vs ~200ms Python)
- 💰 **Cost-efficient** - ARM64 support for better performance and lower cost
- ✅ **Comprehensive error handling** - Clear error messages when channel not found or webhook fails
- 🛠️ **Production-ready** - Full test coverage, linting, and automation tools
- 🧵 **Thread support** - Reply to existing threads and broadcast replies to channel

## Prerequisites

- AWS Account with appropriate permissions
- AWS CLI configured
- AWS SAM CLI (for deployment)
- Go 1.21+ installed
- Make (for Makefile automation)
- Slack webhook URL stored in AWS Secrets Manager

## Configuration

### 1. AWS Secrets Manager Setup

Create a secret in AWS Secrets Manager to store your **channel-specific** Slack webhook URLs.

**Important:** Each Slack channel has its own unique webhook URL. You need to create separate incoming webhooks for each channel and store them in the secret using the channel name as the key.

```bash
# Create secret with multiple channel-specific webhook URLs
aws secretsmanager create-secret \
  --name slack/webhook \
  --description "Slack webhook URLs for multiple channels" \
  --secret-string '{
    "alerts": "https://hooks.slack.com/services/T01.../B0A.../xxx",
    "deployments": "https://hooks.slack.com/services/T01.../B0B.../yyy",
    "errors": "https://hooks.slack.com/services/T01.../B0C.../zzz"
  }' \
  --region ap-northeast-2
```

**Secret Structure:**
- **Secret Name**: Any name (e.g., `slack/webhook`)
- **Secret Format**: JSON object with channel names as keys and webhook URLs as values
- **Channel Name Format**: Use channel name without `#` prefix (e.g., `alerts`, not `#alerts`)

**Example Secret Value:**
```json
{
  "alerts": "https://hooks.slack.com/services/T01XXXXXX/B0AXXXXXX/xxxxxxxxxxxxxxxxxxxx",
  "deployments": "https://hooks.slack.com/services/T01XXXXXX/B0BXXXXXX/yyyyyyyyyyyyyyyyyyyy",
  "errors": "https://hooks.slack.com/services/T01XXXXXX/B0CXXXXXX/zzzzzzzzzzzzzzzzzzzz",
  "general": "https://hooks.slack.com/services/T01XXXXXX/B0DXXXXXX/wwwwwwwwwwwwwwwwwwww"
}
```

**How to create Slack Incoming Webhooks:**
1. Go to your Slack workspace settings
2. Navigate to **Apps** → **Manage** → **Custom Integrations** → **Incoming Webhooks**
3. Click **Add to Slack**
4. Select the channel you want to post to
5. Copy the webhook URL
6. Repeat for each channel you want to support

**Updating an existing secret:**

If you already have a secret with a single webhook URL, you can update it to support multiple channels:

```bash
# Update existing secret with channel-based structure
aws secretsmanager update-secret \
  --secret-id slack/webhook \
  --secret-string '{
    "alerts": "https://hooks.slack.com/services/YOUR/EXISTING/URL",
    "deployments": "https://hooks.slack.com/services/YOUR/NEW/URL"
  }' \
  --region ap-northeast-2
```

### 2. Configure Secret ARN

#### Option A: Using samconfig.toml (Recommended)

```bash
# 1. Copy example config
cp samconfig.toml.example samconfig.toml

# 2. Edit samconfig.toml and set your Secret ARN
# parameter_overrides = "SecretArn=arn:aws:secretsmanager:REGION:ACCOUNT:secret:slack/webhook-xxxxx"
```

#### Option B: Using Environment Variables (Local Testing)

```bash
# 1. Copy example env file
cp .env.example .env

# 2. Edit .env and set your Secret ARN
export SECRET_ARN="arn:aws:secretsmanager:ap-northeast-2:123456789012:secret:slack/webhook-xxxxx"
```

#### Option C: Pass as Parameter During Deployment

```bash
sam deploy \
  --parameter-overrides SecretArn=arn:aws:secretsmanager:REGION:ACCOUNT:secret:slack/webhook-xxxxx
```

### 3. Get Your Secret ARN

```bash
# List all secrets
aws secretsmanager list-secrets --region ap-northeast-2

# Get specific secret ARN
aws secretsmanager describe-secret \
  --secret-id slack/webhook \
  --region ap-northeast-2 \
  --query 'ARN' \
  --output text
```

### 4. How Channel Selection Works

The Lambda function uses the `channel` field in your request to determine which webhook URL to use from the secret:

1. **Request specifies channel**: `{"text": "Hello", "channel": "deployments"}`
   - Function looks up `deployments` key in the secret
   - Uses the corresponding webhook URL to send the message

2. **Request omits channel**: `{"text": "Hello"}`
   - Function defaults to `alerts` channel
   - Looks up `alerts` key in the secret

3. **Channel not found**: `{"text": "Hello", "channel": "nonexistent"}`
   - Returns error: `webhook URL not found for channel 'nonexistent' in secret`

**Important:** The channel name in your request must exactly match a key in your Secrets Manager secret. The function automatically removes the `#` prefix if present, so both `"channel": "alerts"` and `"channel": "#alerts"` will work.

### 5. Error Handling

**Channel Not Found:**
```json
// Request
{
  "text": "Test message",
  "channel": "nonexistent-channel"
}

// Response (HTTP 500)
{
  "statusCode": 500,
  "body": {
    "error": "failed to get webhook URL: webhook URL not found for channel 'nonexistent-channel' in secret"
  }
}
```

**Missing Content:**
```json
// Request (missing text/blocks/attachments)
{
  "channel": "alerts"
}

// Response (HTTP 400)
{
  "statusCode": 400,
  "body": {
    "error": "missing content: provide at least one of 'message', 'text', 'blocks', or 'attachments'"
  }
}
```

**Success Response:**
```json
{
  "statusCode": 200,
  "body": {
    "message": "Message sent successfully",
    "details": {
      "status": "success",
      "channel": "#alerts"
    }
  }
}
```

## Usage Examples

### 1. Simple Text Message

```json
{
  "text": "Hello from Lambda!",
  "channel": "alerts",
  "username": "Alert Bot",
  "icon_emoji": ":warning:"
}
```

### 2. Message with Metadata (Auto-formatted)

```json
{
  "text": "Database connection pool exhausted",
  "channel": "alerts",
  "env": "production",
  "app": "user-service",
  "service": "api-gateway",
  "level": "error",
  "extra": {
    "Region": "ap-northeast-2",
    "Instance": "i-0123456789abcdef"
  }
}
```

**Output:** Color-coded attachment with formatted fields (🔴 Production badge, auto-colored based on level)

### 3. Rich Block Kit Message

```json
{
  "channel": "alerts",
  "text": "New Paid Time Off request",
  "blocks": [
    {
      "type": "header",
      "text": {
        "type": "plain_text",
        "text": "New request",
        "emoji": true
      }
    },
    {
      "type": "section",
      "fields": [
        {
          "type": "mrkdwn",
          "text": "*Type:*\nPaid Time Off"
        },
        {
          "type": "mrkdwn",
          "text": "*Created by:*\n<https://example.com|Fred Enriquez>"
        }
      ]
    },
    {
      "type": "actions",
      "elements": [
        {
          "type": "button",
          "text": {
            "type": "plain_text",
            "text": "Approve",
            "emoji": true
          },
          "style": "primary",
          "value": "approve_123"
        },
        {
          "type": "button",
          "text": {
            "type": "plain_text",
            "text": "Reject",
            "emoji": true
          },
          "style": "danger",
          "value": "reject_123"
        }
      ]
    }
  ]
}
```

### 4. Colored Attachment with Fields

```json
{
  "text": "Deployment Notification",
  "channel": "deployments",
  "attachments": [
    {
      "color": "#36a64f",
      "title": "Deployment Successful",
      "title_link": "https://github.com/your-org/your-repo",
      "text": "Your application has been deployed to production",
      "fields": [
        {
          "title": "Environment",
          "value": "Production",
          "short": true
        },
        {
          "title": "Version",
          "value": "v2.5.3",
          "short": true
        },
        {
          "title": "Deployed By",
          "value": "John Doe",
          "short": true
        },
        {
          "title": "Duration",
          "value": "3m 42s",
          "short": true
        }
      ],
      "footer": "GitHub Actions",
      "ts": 1704800096
    }
  ]
}
```

### 5. API Gateway Integration

```bash
curl -X POST https://your-api-gateway-url/slack \
  -H "Content-Type: application/json" \
  -d '{
    "text": "Deployment successful!",
    "channel": "deployments",
    "env": "production",
    "app": "backend-api",
    "level": "info"
  }'
```

## Parameters Reference

### Basic Parameters

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `message` | string | No* | - | Simple text message (deprecated, use `text`) |
| `text` | string | No* | - | Text content (fallback for blocks) |
| `channel` | string | No | `alerts` | Slack channel name or ID |
| `username` | string | No | - | Display name for the bot |
| `icon_emoji` | string | No | - | Emoji icon (e.g., `:robot_face:`) |
| `icon_url` | string | No | - | Image URL for bot icon |

*At least one of: `message`, `text`, `blocks`, or `attachments` is required

### Rich Formatting

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `blocks` | array | No | Slack Block Kit blocks (buttons, sections, etc.) |
| `attachments` | array | No | Slack attachments with color support |

### Metadata Fields (Auto-formatted)

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `env` | string | No | Environment: `production`, `staging`, `dev` (auto-formatted with emoji) |
| `app` | string | No | Application name |
| `service` | string | No | Service name |
| `level` | string | No | Log level: `error`, `warning`, `info` (auto-colored) |
| `color` | string | No | Custom color (hex code or `good`/`warning`/`danger`) |
| `extra` | object | No | Additional custom key-value pairs |

### Thread Support

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `thread_ts` | string | No | Thread timestamp for replies |
| `reply_broadcast` | bool | No | Broadcast thread reply to channel |

### Color Auto-mapping

When using `level` field without custom `color`:

| Level | Color | Visual |
|-------|-------|--------|
| `error`, `critical`, `fatal` | `danger` | 🔴 Red |
| `warning`, `warn` | `warning` | 🟡 Yellow |
| `info`, `success` | `good` | 🟢 Green |
| Default | `#36a64f` | 🟢 Green |

## Quick Start

### One-Command Deployment

```bash
./deploy.sh
```

The deployment script automatically:
- ✅ Checks prerequisites
- ✅ Installs Go dependencies
- ✅ Runs tests
- ✅ Builds the Lambda binary
- ✅ Deploys with SAM
- ✅ Tests the deployed function

### Deployment Options

```bash
# Deploy with ARM64 architecture (faster & cheaper)
./deploy.sh --arm64

# Skip tests during deployment
./deploy.sh --skip-tests

# Skip post-deployment test
./deploy.sh --skip-deploy-test
```

## Deployment Methods

### Method 1: Automated Script (Recommended)

```bash
# First time deployment
./deploy.sh

# Update existing deployment
./deploy.sh

# Deploy with ARM64
./deploy.sh --arm64
```

### Method 2: Using Makefile

```bash
# View all available commands
make help

# Quick deploy
make deploy

# Deploy with ARM64
make build-arm64
make sam-deploy

# Manual steps
make install    # Install dependencies
make build      # Build binary
make test       # Run tests
make sam-deploy # Deploy with SAM
```

### Method 3: Using AWS SAM

```bash
# Install dependencies
go mod download

# Build with SAM
sam build

# Deploy (first time - guided setup)
sam deploy --guided

# Deploy (subsequent deployments)
sam deploy
```

### Method 4: Manual AWS CLI Deployment

```bash
# Build the binary
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap main.go

# Create deployment package
zip deployment.zip bootstrap

# Deploy via AWS CLI (if function exists)
aws lambda update-function-code \
  --function-name slack-webhook-notifier \
  --zip-file fileb://deployment.zip \
  --region ap-northeast-2
```

## Local Testing

### Run Tests

```bash
# Run all tests
make test

# Or directly with Go
go test -v ./...
```

### Test Locally with SAM

```bash
# Invoke function locally
make invoke-local

# Or manually
sam local invoke -e events/test-event.json
```

### Test Deployed Function

#### Quick Test with Inline JSON

```bash
# Simple message
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload '{"text":"Hello from Lambda!","channel":"alerts"}' \
  response.json && cat response.json | jq

# Message with metadata
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload '{"text":"Production Alert","env":"production","app":"slack-webhook","level":"error"}' \
  response.json && cat response.json | jq

# Or output directly without file
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload '{"text":"Test","channel":"alerts"}' \
  /dev/stdout | jq
```

#### Available Event Examples

The `events/` directory contains example payloads for different use cases:

| File | Purpose | Channel | Expected Result |
|------|---------|---------|-----------------|
| `test-event.json` | Simple text message | alerts | ✅ Success |
| `minimal-event.json` | Minimal payload (uses default channel) | alerts (default) | ✅ Success |
| `metadata-event.json` | Auto-formatted metadata fields | alerts | ✅ Success with formatted attachment |
| `block-kit-event.json` | Rich Block Kit message with buttons | alerts | ✅ Success with interactive elements |
| `colored-attachment-event.json` | Colored attachment with fields | alerts | ✅ Success with color |
| `custom-color-event.json` | Custom hex color | alerts | ✅ Success with custom color |
| `blocks-with-metadata-event.json` | Blocks + metadata combined | alerts | ✅ Success with both |
| `deployment-success.json` | Deployment notification | deployments | ✅ Success (different channel) |
| `error-channel-not-found.json` | Non-existent channel | nonexistent-channel | ❌ HTTP 500 Error |
| `error-missing-content.json` | Missing text/blocks/attachments | alerts | ❌ HTTP 400 Error |
| `api-gateway-event.json` | API Gateway event format | alerts | ✅ Success |

#### Test with Event Files

```bash
# 1. Simple text message
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/test-event.json \
  response.json && cat response.json | jq

# 2. Metadata auto-formatting (env, app, level)
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/metadata-event.json \
  response.json && cat response.json | jq

# 3. Block Kit with buttons
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/block-kit-event.json \
  response.json && cat response.json | jq

# 4. Colored attachment
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/colored-attachment-event.json \
  response.json && cat response.json | jq

# 5. Custom color
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/custom-color-event.json \
  response.json && cat response.json | jq

# 6. Blocks + metadata combined
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/blocks-with-metadata-event.json \
  response.json && cat response.json | jq

# 7. Deployment success (using 'deployments' channel)
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/deployment-success.json \
  response.json && cat response.json | jq

# 8. Error: Channel not found
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/error-channel-not-found.json \
  response.json && cat response.json | jq
# Expected: HTTP 500 with error message

# 9. Error: Missing content
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/error-missing-content.json \
  response.json && cat response.json | jq
# Expected: HTTP 400 with error message
```

#### Test All Events at Once

```bash
# Test all event files sequentially
for event in events/*.json; do
  echo "📨 Testing: $(basename $event)"
  aws lambda invoke \
    --function-name slack-webhook-notifier \
    --cli-binary-format raw-in-base64-out \
    --payload file://$event \
    response.json
  cat response.json | jq
  echo "\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n"
  sleep 1
done

# Or extract just the body for cleaner output
for event in events/*.json; do
  echo "📨 $(basename $event)"
  aws lambda invoke \
    --function-name slack-webhook-notifier \
    --cli-binary-format raw-in-base64-out \
    --payload file://$event \
    response.json > /dev/null
  cat response.json | jq -r '.body | fromjson'
  echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
done
```

#### View Logs

```bash
# Real-time logs
make logs

# Or directly with AWS CLI
aws logs tail /aws/lambda/slack-webhook-notifier --follow

# Last 1 hour
aws logs tail /aws/lambda/slack-webhook-notifier --since 1h

# Filter errors only
aws logs tail /aws/lambda/slack-webhook-notifier --filter-pattern "ERROR"
```

#### Expected Response

**Success:**
```json
{
  "statusCode": 200,
  "body": "{\"message\":\"Message sent successfully\",\"details\":{\"channel\":\"#alerts\",\"status\":\"success\"}}",
  "headers": {
    "Content-Type": "application/json"
  }
}
```

**Error:**
```json
{
  "statusCode": 400,
  "body": "{\"error\":\"missing content: provide at least one of 'message', 'text', 'blocks', or 'attachments'\"}",
  "headers": {
    "Content-Type": "application/json"
  }
}
```

## Project Structure

```
slack-webhooks/
├── main.go                          # Lambda handler code (with Block Kit support)
├── go.mod                           # Go dependencies
├── go.sum                           # Dependency checksums
├── Makefile                         # Build automation (15+ commands)
├── deploy.sh                        # One-click deployment script
├── template.yaml                    # AWS SAM template
├── samconfig.toml                   # SAM configuration
├── .gitignore                      # Git ignore rules
├── README.md                       # This file
└── events/                         # Test event examples
    ├── test-event.json             # Simple text message
    ├── minimal-event.json          # Minimal example
    ├── api-gateway-event.json      # API Gateway format
    ├── block-kit-event.json        # Full Block Kit with buttons
    ├── colored-attachment-event.json # Colored attachment with fields
    ├── metadata-event.json         # Auto-formatted metadata
    ├── custom-color-event.json     # Custom color example
    └── blocks-with-metadata-event.json # Blocks + metadata combined
```

### Testing with Example Events

```bash
# Test simple message
sam local invoke -e events/test-event.json

# Test Block Kit message
sam local invoke -e events/block-kit-event.json

# Test metadata auto-formatting
sam local invoke -e events/metadata-event.json

# Test colored attachment
sam local invoke -e events/colored-attachment-event.json
```

## Response Format

### Success Response

```json
{
  "statusCode": 200,
  "body": {
    "message": "Message sent successfully",
    "details": {
      "status": "success",
      "status_code": 200,
      "channel": "#alerts"
    }
  }
}
```

### Error Response

```json
{
  "statusCode": 400,
  "body": {
    "error": "Missing required parameter: message"
  }
}
```

## IAM Permissions Required

The Lambda execution role needs the following permissions:

```yaml
Policies:
  - CloudWatchLogsFullAccess  # For logging
  - Statement:
      Effect: Allow
      Action:
        - secretsmanager:GetSecretValue
      Resource: arn:aws:secretsmanager:ap-northeast-2:YOUR_ACCOUNT_ID:secret:slack/webhook-XXXXX
```

## Architecture

```mermaid
flowchart LR
    A[Trigger<br/>API Gateway / Direct Invoke] --> B[Lambda Function]
    B --> C{Parse Request}
    C --> D[Extract Channel<br/>e.g., 'alerts']
    D --> E[AWS Secrets Manager]
    E --> F{Lookup Channel Key}
    F -->|Found| G[Get Webhook URL]
    F -->|Not Found| H[Return Error<br/>HTTP 500]
    G --> I[Send HTTP POST]
    I --> J[Slack Channel]
    J -->|Success| K[Return Success<br/>HTTP 200]
    I -->|Failed| L[Return Error<br/>HTTP 500]

    style A fill:#FF9900,stroke:#232F3E,stroke-width:2px,color:#fff
    style B fill:#FF9900,stroke:#232F3E,stroke-width:2px,color:#fff
    style E fill:#759C3E,stroke:#232F3E,stroke-width:2px,color:#fff
    style J fill:#4A154B,stroke:#232F3E,stroke-width:2px,color:#fff
    style K fill:#36a64f,stroke:#232F3E,stroke-width:2px,color:#fff
    style H fill:#ff0000,stroke:#232F3E,stroke-width:2px,color:#fff
    style L fill:#ff0000,stroke:#232F3E,stroke-width:2px,color:#fff
```

**Secrets Manager Structure:**
```json
{
  "alerts": "https://hooks.slack.com/services/T01.../B0A.../xxx",
  "deployments": "https://hooks.slack.com/services/T01.../B0B.../yyy",
  "errors": "https://hooks.slack.com/services/T01.../B0C.../zzz"
}
```

**Flow:**
1. Request arrives with `channel` field (e.g., "alerts")
2. Lambda parses request and extracts channel name
3. Lambda looks up channel key in Secrets Manager
4. Retrieves channel-specific webhook URL
5. Sends formatted message to Slack via HTTP POST
6. Returns success (HTTP 200) or error (HTTP 400/500) response

## Error Handling

The function provides clear error messages for different scenarios:

- **Missing content** (no text/blocks/attachments) → 400 Bad Request
- **Channel not found** in secret → 500 Internal Server Error with channel name
- **Secrets Manager access failure** → 500 Internal Server Error
- **Slack API errors** → 500 Internal Server Error with detailed message
- **Invalid webhook URL** → 500 Internal Server Error

All errors include descriptive messages and are logged to CloudWatch Logs for debugging.

## Security Best Practices

✅ **Multi-channel webhook URLs** stored securely in AWS Secrets Manager
✅ **No hardcoded credentials** - All sensitive data in environment variables or Secrets Manager
✅ **Least privilege IAM permissions** - Function only has access to secrets with `slack/webhook-*` prefix
✅ **HTTPS only** for Slack communication
✅ **Input validation** for required parameters and content
✅ **Error messages** don't expose sensitive webhook URLs
✅ **Channel-based access control** - Each channel has isolated webhook URL

## Makefile Commands

```bash
make help              # Show all available commands
make install           # Install Go dependencies
make build             # Build for x86_64
make build-arm64       # Build for ARM64
make test              # Run tests
make lint              # Run linter
make fmt               # Format code
make clean             # Remove build artifacts
make sam-build         # Build with SAM
make sam-deploy-guided # Deploy with SAM (first time)
make sam-deploy        # Deploy with SAM
make deploy            # Quick deploy
make invoke-local      # Test locally
make logs              # View CloudWatch logs
```

## Performance Benefits

### Go vs Python

| Metric | Go | Python | Improvement |
|--------|-----|--------|-------------|
| Cold Start | ~50ms | ~200ms | **75% faster** |
| Memory Usage | ~30MB | ~60MB | **50% less** |
| Execution Speed | ~5ms | ~15ms | **66% faster** |
| Cost | Lower | Higher | **~40% cheaper** |

### ARM64 vs x86_64

To use ARM64 architecture for even better performance:

1. Update `template.yaml`:
   ```yaml
   Architectures:
     - arm64  # Change from x86_64
   ```

2. Update Metadata:
   ```yaml
   Metadata:
     BuildProperties:
       Goarch: arm64  # Change from amd64
   ```

3. Build and deploy:
   ```bash
   ./deploy.sh --arm64
   ```

Benefits:
- ⚡ ~20% faster execution
- 💰 ~20% cost reduction
- 🌱 Lower carbon footprint

## Troubleshooting

### Common Issues

1. **"Failed to retrieve webhook URL"**
   - Check Secrets Manager permissions
   - Verify secret ARN and key name
   - Ensure secret exists in correct region

2. **"Slack API error: 404"**
   - Verify webhook URL is correct
   - Check if webhook was revoked in Slack

3. **"Missing required parameter: message"**
   - Ensure request body contains `message` field

4. **Build Errors**
   - Ensure Go 1.21+ is installed: `go version`
   - Run `go mod download` to fetch dependencies
   - Check GOOS and GOARCH environment variables

5. **SAM Build Errors**
   - Ensure AWS SAM CLI is installed: `sam --version`
   - Run `sam build --use-container` for consistent builds

### Viewing Logs

```bash
# Using Makefile
make logs

# Using AWS CLI
aws logs tail /aws/lambda/slack-webhook-notifier --follow

# View specific log stream
aws logs tail /aws/lambda/slack-webhook-notifier --since 1h
```

## Advanced Configuration

### Environment Variables

The Lambda function uses these environment variables:

- `SECRET_ARN`: ARN of the Secrets Manager secret (set in template.yaml)

### Custom Configuration

Edit `template.yaml` to customize:

```yaml
Timeout: 30              # Execution timeout (seconds)
MemorySize: 128          # Memory allocation (MB)
Architectures:
  - arm64                # Use ARM64 for better performance
```

## Contributing

Contributions are welcome! Please follow these steps:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Add tests for new functionality
5. Run tests: `make test`
6. Format code: `make fmt`
7. Run linter: `make lint`
8. Commit your changes (`git commit -m 'feat: Add amazing feature'`)
9. Push to the branch (`git push origin feature/amazing-feature`)
10. Open a Pull Request

### Development Guidelines

- Follow Go best practices and idioms
- Maintain test coverage above 60%
- Add examples for new features
- Update documentation as needed
- Use conventional commits for commit messages

## License

MIT License - see the [LICENSE](LICENSE) file for details.

Copyright (c) 2025 epicsagas

This project is licensed under the MIT License - you are free to use, modify, and distribute this software as long as you include the original copyright notice.
