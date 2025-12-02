#!/bin/bash

# Slack Lambda Client
# Send messages to Slack via Lambda function

FUNCTION_NAME="slack-webhook-notifier"
REGION="ap-northeast-2"

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m' # No Color

send_slack_message() {
    local text="$1"
    local channel="${2:-alerts}"
    local env="$3"
    local app="$4"
    local level="$5"

    # Build JSON payload
    local payload="{\"text\":\"$text\",\"channel\":\"$channel\""

    if [ -n "$env" ]; then
        payload="$payload,\"env\":\"$env\""
    fi
    if [ -n "$app" ]; then
        payload="$payload,\"app\":\"$app\""
    fi
    if [ -n "$level" ]; then
        payload="$payload,\"level\":\"$level\""
    fi

    payload="$payload}"

    # Invoke Lambda
    response=$(aws lambda invoke \
        --function-name "$FUNCTION_NAME" \
        --region "$REGION" \
        --cli-binary-format raw-in-base64-out \
        --payload "$payload" \
        /dev/stdout 2>&1)

    # Check status
    if echo "$response" | jq -e '.statusCode == 200' > /dev/null 2>&1; then
        echo -e "${GREEN}✅ Message sent to #$channel${NC}"
        return 0
    else
        error=$(echo "$response" | jq -r '.body.error // "Unknown error"')
        echo -e "${RED}❌ Error: $error${NC}"
        return 1
    fi
}

# Example usage
send_slack_message "Deployment completed successfully" "deployments"

send_slack_message \
    "Database connection pool exhausted" \
    "alerts" \
    "production" \
    "user-service" \
    "error"
