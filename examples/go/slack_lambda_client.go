package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
)

// SlackMessage represents the Lambda function payload
type SlackMessage struct {
	Text      string                 `json:"text"`
	Channel   string                 `json:"channel,omitempty"`
	Username  string                 `json:"username,omitempty"`
	IconEmoji string                 `json:"icon_emoji,omitempty"`
	Env       string                 `json:"env,omitempty"`
	App       string                 `json:"app,omitempty"`
	Level     string                 `json:"level,omitempty"`
	Extra     map[string]interface{} `json:"extra,omitempty"`
}

// SlackClient wraps the Lambda client
type SlackClient struct {
	lambdaClient *lambda.Client
	functionName string
}

// NewSlackClient creates a new Slack client
func NewSlackClient(ctx context.Context) (*SlackClient, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("ap-northeast-2"))
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	return &SlackClient{
		lambdaClient: lambda.NewFromConfig(cfg),
		functionName: "slack-webhook-notifier",
	}, nil
}

// SendMessage sends a message to Slack via Lambda
func (c *SlackClient) SendMessage(ctx context.Context, msg *SlackMessage) error {
	// Set default channel if not specified
	if msg.Channel == "" {
		msg.Channel = "alerts"
	}

	// Marshal payload
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Invoke Lambda function
	input := &lambda.InvokeInput{
		FunctionName: &c.functionName,
		Payload:      payload,
	}

	result, err := c.lambdaClient.Invoke(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to invoke Lambda: %w", err)
	}

	// Parse response
	var response map[string]interface{}
	if err := json.Unmarshal(result.Payload, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	// Check status code
	statusCode, ok := response["statusCode"].(float64)
	if !ok || statusCode != 200 {
		errorMsg := "unknown error"
		if body, ok := response["body"].(map[string]interface{}); ok {
			if err, ok := body["error"].(string); ok {
				errorMsg = err
			}
		}
		return fmt.Errorf("Lambda returned error (status %v): %s", statusCode, errorMsg)
	}

	log.Printf("✅ Message sent to #%s", msg.Channel)
	return nil
}

func main() {
	ctx := context.Background()

	// Create client
	client, err := NewSlackClient(ctx)
	if err != nil {
		log.Fatalf("Failed to create Slack client: %v", err)
	}

	// Simple message
	err = client.SendMessage(ctx, &SlackMessage{
		Text:    "Deployment completed successfully",
		Channel: "deployments",
	})
	if err != nil {
		log.Printf("❌ Error: %v", err)
	}

	// Message with metadata
	err = client.SendMessage(ctx, &SlackMessage{
		Text:    "Database connection pool exhausted",
		Channel: "alerts",
		Env:     "production",
		App:     "user-service",
		Level:   "error",
		Extra: map[string]interface{}{
			"region":      "ap-northeast-2",
			"instance_id": "i-0123456789",
		},
	})
	if err != nil {
		log.Printf("❌ Error: %v", err)
	}
}
