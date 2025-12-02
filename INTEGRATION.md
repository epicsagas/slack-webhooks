# Integration Guide

Complete guide for integrating the Slack Webhook Lambda function into your applications.

## Table of Contents

- [Quick Start](#quick-start)
- [Request Format](#request-format)
- [Response Format](#response-format)
- [Integration Examples](#integration-examples)
- [Error Handling](#error-handling)
- [Best Practices](#best-practices)
- [Testing](#testing)

---

## Quick Start

### Prerequisites

1. **Lambda Function ARN**: `arn:aws:lambda:ap-northeast-2:ACCOUNT_ID:function:slack-webhook-notifier`
2. **AWS Credentials**: IAM role or user with `lambda:InvokeFunction` permission
3. **Available Channels**: Ensure your target channel exists in Secrets Manager

### Minimal Example

```bash
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload '{"text":"Hello from my app!","channel":"alerts"}' \
  response.json
```

---

## Request Format

### Basic Structure

```json
{
  "text": "Your message here",
  "channel": "alerts"
}
```

### Full Request Schema

```json
{
  "text": "Message content",
  "channel": "alerts",
  "username": "Custom Bot Name",
  "icon_emoji": ":robot_face:",
  "icon_url": "https://example.com/icon.png",

  "blocks": [],
  "attachments": [],

  "env": "production",
  "app": "my-application",
  "service": "api-gateway",
  "level": "error",
  "color": "#FF0000",
  "extra": {
    "custom_field": "custom_value"
  },

  "thread_ts": "1234567890.123456",
  "reply_broadcast": false
}
```

### Required Fields

**At least ONE of the following is required:**
- `text` - Plain text message
- `message` - Alias for `text` (deprecated)
- `blocks` - Slack Block Kit blocks
- `attachments` - Slack attachments

### Optional Fields

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `channel` | string | `alerts` | Target Slack channel (must exist in Secrets Manager) |
| `username` | string | - | Custom bot display name |
| `icon_emoji` | string | - | Bot emoji icon (e.g., `:rocket:`) |
| `icon_url` | string | - | Bot avatar URL |
| `env` | string | - | Environment: `production`, `staging`, `dev` |
| `app` | string | - | Application name |
| `service` | string | - | Service name |
| `level` | string | - | Log level: `error`, `warning`, `info` |
| `color` | string | - | Custom color (hex or `good`/`warning`/`danger`) |
| `extra` | object | - | Additional custom fields |
| `thread_ts` | string | - | Thread timestamp for replies |
| `reply_broadcast` | boolean | `false` | Broadcast thread reply to channel |

---

## Response Format

### Success Response

```json
{
  "statusCode": 200,
  "body": {
    "message": "Message sent successfully",
    "details": {
      "status": "success",
      "channel": "#alerts"
    }
  },
  "headers": {
    "Content-Type": "application/json"
  }
}
```

### Error Response

```json
{
  "statusCode": 500,
  "body": {
    "error": "failed to get webhook URL: webhook URL not found for channel 'nonexistent' in secret"
  },
  "headers": {
    "Content-Type": "application/json"
  }
}
```

### HTTP Status Codes

| Code | Description |
|------|-------------|
| 200 | Success - Message sent to Slack |
| 400 | Bad Request - Missing required content |
| 500 | Internal Server Error - Channel not found, Secrets Manager error, or Slack API error |

---

## Integration Examples

Complete integration examples are available in the [`examples/`](examples/) directory.

> 📂 **See [examples/README.md](examples/README.md) for available languages, installation instructions, and usage examples.**

Each example includes:
- Fully working client implementation
- Dependency configuration files
- Quick start guide
- Usage examples

**Quick start:**
```bash
# Browse available languages
ls examples/

# Example: Python
cd examples/python
pip install -r requirements.txt
python slack_lambda_client.py
```

### Direct AWS CLI Usage

For quick testing or simple integrations without SDK dependencies:

```bash
# Simple message
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload '{"text":"Hello from AWS CLI!","channel":"general"}' \
  response.json && cat response.json | jq

# Message with metadata
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload '{
    "text": "Production alert",
    "channel": "alerts",
    "env": "production",
    "app": "my-app",
    "level": "error",
    "username": "Alert Bot",
    "icon_emoji": ":warning:"
  }' \
  response.json && cat response.json | jq
```

---

## Error Handling

### Common Error Scenarios

#### 1. Channel Not Found

**Error:**
```json
{
  "statusCode": 500,
  "body": {
    "error": "failed to get webhook URL: webhook URL not found for channel 'nonexistent' in secret"
  }
}
```

**Solution:**
- Verify the channel name matches a key in your Secrets Manager secret
- Check that the secret contains the channel mapping
- Channel names are case-sensitive

#### 2. Missing Content

**Error:**
```json
{
  "statusCode": 400,
  "body": {
    "error": "missing content: provide at least one of 'message', 'text', 'blocks', or 'attachments'"
  }
}
```

**Solution:**
- Ensure you provide at least one of: `text`, `message`, `blocks`, or `attachments`

#### 3. Secrets Manager Access Error

**Error:**
```json
{
  "statusCode": 500,
  "body": {
    "error": "failed to initialize secrets manager: ..."
  }
}
```

**Solution:**
- Check Lambda function's IAM permissions
- Verify SECRET_ARN environment variable is set correctly
- Ensure the secret exists in the same region

#### 4. Slack API Error

**Error:**
```json
{
  "statusCode": 500,
  "body": {
    "error": "failed to send Slack message: slack API error: status code 404"
  }
}
```

**Solution:**
- Verify the webhook URL in Secrets Manager is valid
- Check if the Slack app/webhook was removed or expired
- Test the webhook URL manually

### Retry Logic Example

```python
import time
from functools import wraps

def retry_on_error(max_retries=3, delay=1):
    """Decorator to retry Lambda invocation on failure"""
    def decorator(func):
        @wraps(func)
        def wrapper(*args, **kwargs):
            for attempt in range(max_retries):
                try:
                    return func(*args, **kwargs)
                except Exception as e:
                    if attempt < max_retries - 1:
                        print(f"⚠️ Attempt {attempt + 1} failed: {e}")
                        print(f"⏳ Retrying in {delay} seconds...")
                        time.sleep(delay * (attempt + 1))  # Exponential backoff
                    else:
                        print(f"❌ All {max_retries} attempts failed")
                        raise
        return wrapper
    return decorator

@retry_on_error(max_retries=3, delay=2)
def send_critical_alert(text, channel='alerts'):
    return send_slack_message(text, channel)
```

---

## Best Practices

### 1. Use Environment-Specific Channels

```python
import os

CHANNELS = {
    'production': 'prod-alerts',
    'staging': 'staging-alerts',
    'development': 'dev-alerts'
}

env = os.getenv('ENVIRONMENT', 'development')
channel = CHANNELS.get(env, 'dev-alerts')

send_slack_message(
    text="Application started",
    channel=channel,
    env=env
)
```

### 2. Include Contextual Information

```python
import socket
import os

send_slack_message(
    text="Critical error occurred",
    channel="alerts",
    env=os.getenv('ENVIRONMENT'),
    app=os.getenv('APP_NAME'),
    level="error",
    extra={
        "hostname": socket.gethostname(),
        "version": os.getenv('APP_VERSION'),
        "region": os.getenv('AWS_REGION')
    }
)
```

### 3. Rate Limiting

```python
import time
from collections import deque

class RateLimiter:
    def __init__(self, max_calls, period):
        self.max_calls = max_calls
        self.period = period
        self.calls = deque()

    def __call__(self, func):
        def wrapper(*args, **kwargs):
            now = time.time()
            # Remove old calls
            while self.calls and self.calls[0] < now - self.period:
                self.calls.popleft()

            if len(self.calls) >= self.max_calls:
                sleep_time = self.period - (now - self.calls[0])
                print(f"⏳ Rate limit reached, waiting {sleep_time:.2f}s")
                time.sleep(sleep_time)
                return self(func)(*args, **kwargs)

            self.calls.append(now)
            return func(*args, **kwargs)
        return wrapper

# Limit to 10 messages per minute
@RateLimiter(max_calls=10, period=60)
def send_slack_message_rate_limited(text, channel='alerts'):
    return send_slack_message(text, channel)
```

### 4. Async Batch Sending

```python
import asyncio

async def send_multiple_messages(messages):
    """Send multiple messages concurrently"""
    tasks = [
        send_slack_message_async(msg['text'], msg.get('channel', 'alerts'))
        for msg in messages
    ]
    results = await asyncio.gather(*tasks, return_exceptions=True)

    success = sum(1 for r in results if not isinstance(r, Exception))
    print(f"✅ Sent {success}/{len(messages)} messages")

    return results
```

### 5. Structured Logging

```python
import logging
import json

logger = logging.getLogger(__name__)

def send_slack_message_with_logging(text, channel='alerts', **kwargs):
    """Send message with comprehensive logging"""
    logger.info(f"Sending Slack message to #{channel}")

    try:
        result = send_slack_message(text, channel, **kwargs)
        logger.info(
            "Slack message sent successfully",
            extra={
                "channel": channel,
                "status_code": result.get('statusCode'),
                "payload_size": len(json.dumps({'text': text, **kwargs}))
            }
        )
        return result
    except Exception as e:
        logger.error(
            "Failed to send Slack message",
            extra={
                "channel": channel,
                "error": str(e),
                "error_type": type(e).__name__
            },
            exc_info=True
        )
        raise
```

---

## Testing

### Unit Testing Example (Python)

```python
import unittest
from unittest.mock import patch, MagicMock
import json

class TestSlackLambdaClient(unittest.TestCase):

    @patch('boto3.client')
    def test_send_message_success(self, mock_boto_client):
        # Setup mock
        mock_lambda = MagicMock()
        mock_boto_client.return_value = mock_lambda

        mock_response = {
            'Payload': MagicMock(
                read=lambda: json.dumps({
                    'statusCode': 200,
                    'body': {'message': 'Success'}
                }).encode()
            )
        }
        mock_lambda.invoke.return_value = mock_response

        # Test
        result = send_slack_message("Test", "alerts")

        # Assert
        self.assertEqual(result['statusCode'], 200)
        mock_lambda.invoke.assert_called_once()

    @patch('boto3.client')
    def test_send_message_channel_not_found(self, mock_boto_client):
        # Setup mock
        mock_lambda = MagicMock()
        mock_boto_client.return_value = mock_lambda

        mock_response = {
            'Payload': MagicMock(
                read=lambda: json.dumps({
                    'statusCode': 500,
                    'body': {'error': 'Channel not found'}
                }).encode()
            )
        }
        mock_lambda.invoke.return_value = mock_response

        # Test
        result = send_slack_message("Test", "nonexistent")

        # Assert
        self.assertEqual(result['statusCode'], 500)
        self.assertIn('error', result['body'])

if __name__ == '__main__':
    unittest.main()
```

### Integration Testing

```bash
#!/bin/bash
# integration-test.sh

echo "🧪 Running integration tests..."

# Test 1: Simple message
echo "Test 1: Simple message"
response=$(aws lambda invoke \
    --function-name slack-webhook-notifier \
    --cli-binary-format raw-in-base64-out \
    --payload '{"text":"Integration test","channel":"alerts"}' \
    /dev/stdout 2>&1)

if echo "$response" | jq -e '.statusCode == 200' > /dev/null; then
    echo "✅ Test 1 passed"
else
    echo "❌ Test 1 failed"
    exit 1
fi

# Test 2: Missing content (should fail)
echo "Test 2: Missing content"
response=$(aws lambda invoke \
    --function-name slack-webhook-notifier \
    --cli-binary-format raw-in-base64-out \
    --payload '{"channel":"alerts"}' \
    /dev/stdout 2>&1)

if echo "$response" | jq -e '.statusCode == 400' > /dev/null; then
    echo "✅ Test 2 passed (expected failure)"
else
    echo "❌ Test 2 failed"
    exit 1
fi

# Test 3: Channel not found (should fail)
echo "Test 3: Channel not found"
response=$(aws lambda invoke \
    --function-name slack-webhook-notifier \
    --cli-binary-format raw-in-base64-out \
    --payload '{"text":"test","channel":"nonexistent"}' \
    /dev/stdout 2>&1)

if echo "$response" | jq -e '.statusCode == 500' > /dev/null; then
    echo "✅ Test 3 passed (expected failure)"
else
    echo "❌ Test 3 failed"
    exit 1
fi

echo "🎉 All integration tests passed!"
```

---

## IAM Permissions

### Required IAM Policy

Applications invoking this Lambda function need the following IAM permissions:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "lambda:InvokeFunction"
      ],
      "Resource": "arn:aws:lambda:ap-northeast-2:ACCOUNT_ID:function:slack-webhook-notifier"
    }
  ]
}
```

### Example IAM Role for EC2

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "AllowSlackNotifications",
      "Effect": "Allow",
      "Action": "lambda:InvokeFunction",
      "Resource": "arn:aws:lambda:ap-northeast-2:ACCOUNT_ID:function:slack-webhook-notifier"
    }
  ]
}
```

---

## Troubleshooting

### Enable Debug Logging

```python
import logging

# Enable debug logging
logging.basicConfig(level=logging.DEBUG)
boto3.set_stream_logger('', logging.DEBUG)

send_slack_message("Debug test", "alerts")
```

### Check Lambda Logs

```bash
# View recent logs
aws logs tail /aws/lambda/slack-webhook-notifier --follow

# Filter errors
aws logs tail /aws/lambda/slack-webhook-notifier \
    --filter-pattern "ERROR" \
    --since 1h
```

### Test Webhook URL Directly

```bash
# Get webhook URL from Secrets Manager
WEBHOOK_URL=$(aws secretsmanager get-secret-value \
    --secret-id slack/webhook \
    --query 'SecretString' \
    --output text | jq -r '.alerts')

# Test directly
curl -X POST "$WEBHOOK_URL" \
    -H 'Content-Type: application/json' \
    -d '{"text":"Direct webhook test"}'
```

---

## Support

For issues or questions:

1. Check [README.md](README.md) for general documentation
2. Review CloudWatch Logs for error details
3. Test with example payloads in `events/` directory
4. Open an issue on GitHub

---

## License

MIT License - see [LICENSE](LICENSE) for details.
