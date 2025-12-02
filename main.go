package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

const (
	defaultChannel = "alerts"
)

// getSecretARN returns the Secret ARN from environment variable
// Falls back to empty string if not set (will cause error in GetWebhookURL)
func getSecretARN() string {
	arn := os.Getenv("SECRET_ARN")
	if arn == "" {
		// For local development, you can set a default or return error
		return ""
	}
	return arn
}

// SlackRequest represents the incoming request structure
type SlackRequest struct {
	// Basic message fields
	Message string `json:"message,omitempty"` // Simple text message (deprecated, use Text)
	Text    string `json:"text,omitempty"`    // Text content (fallback for blocks)

	// Channel and display
	Channel   string `json:"channel,omitempty"`
	Username  string `json:"username,omitempty"`
	IconEmoji string `json:"icon_emoji,omitempty"`
	IconURL   string `json:"icon_url,omitempty"`

	// Rich formatting (Block Kit)
	Blocks      []map[string]interface{} `json:"blocks,omitempty"`
	Attachments []SlackAttachment        `json:"attachments,omitempty"`

	// Metadata fields
	Env            string                 `json:"env,omitempty"`             // Environment (dev, staging, prod)
	App            string                 `json:"app,omitempty"`             // Application name
	Service        string                 `json:"service,omitempty"`         // Service name
	Level          string                 `json:"level,omitempty"`           // Log level (info, warning, error)
	Color          string                 `json:"color,omitempty"`           // Color for attachment
	Extra          map[string]interface{} `json:"extra,omitempty"`           // Additional custom fields
	ThreadTS       string                 `json:"thread_ts,omitempty"`       // Thread timestamp for replies
	ReplyBroadcast bool                   `json:"reply_broadcast,omitempty"` // Broadcast thread reply
}

// SlackAttachment represents a Slack attachment (legacy but supports color)
type SlackAttachment struct {
	Color      string                   `json:"color,omitempty"`       // Color bar (good, warning, danger, or hex)
	Fallback   string                   `json:"fallback,omitempty"`    // Plain text summary
	Title      string                   `json:"title,omitempty"`       // Attachment title
	TitleLink  string                   `json:"title_link,omitempty"`  // Link for the title
	Text       string                   `json:"text,omitempty"`        // Main text
	Fields     []SlackAttachmentField   `json:"fields,omitempty"`      // Fields array
	Footer     string                   `json:"footer,omitempty"`      // Footer text
	FooterIcon string                   `json:"footer_icon,omitempty"` // Footer icon URL
	Timestamp  int64                    `json:"ts,omitempty"`          // Unix timestamp
	MarkdownIn []string                 `json:"mrkdwn_in,omitempty"`   // Enable markdown in fields
	Actions    []map[string]interface{} `json:"actions,omitempty"`     // Action buttons (legacy)
}

// SlackAttachmentField represents a field in an attachment
type SlackAttachmentField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

// SlackPayload represents the Slack webhook payload
type SlackPayload struct {
	Channel   string `json:"channel"`
	Text      string `json:"text,omitempty"` // Fallback text or main text
	Username  string `json:"username,omitempty"`
	IconEmoji string `json:"icon_emoji,omitempty"`
	IconURL   string `json:"icon_url,omitempty"`

	// Rich formatting
	Blocks      []map[string]interface{} `json:"blocks,omitempty"`
	Attachments []SlackAttachment        `json:"attachments,omitempty"`

	// Thread support
	ThreadTS       string `json:"thread_ts,omitempty"`
	ReplyBroadcast bool   `json:"reply_broadcast,omitempty"`
}

// Response represents the Lambda response
type Response struct {
	StatusCode int               `json:"statusCode"`
	Body       string            `json:"body"`
	Headers    map[string]string `json:"headers"`
}

// ErrorResponse represents an error response body
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a success response body
type SuccessResponse struct {
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details"`
}

// SecretManager handles AWS Secrets Manager operations
type SecretManager struct {
	client *secretsmanager.Client
}

// NewSecretManager creates a new SecretManager instance
func NewSecretManager(ctx context.Context) (*SecretManager, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("ap-northeast-2"))
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	return &SecretManager{
		client: secretsmanager.NewFromConfig(cfg),
	}, nil
}

// GetWebhookURL retrieves the channel-specific Slack webhook URL from Secrets Manager
// The secret should contain channel names as keys mapping to their webhook URLs
func (sm *SecretManager) GetWebhookURL(ctx context.Context, channel string) (string, error) {
	arn := getSecretARN()
	if arn == "" {
		return "", fmt.Errorf("SECRET_ARN environment variable is not set")
	}

	input := &secretsmanager.GetSecretValueInput{
		SecretId: stringPtr(arn),
	}

	result, err := sm.client.GetSecretValue(ctx, input)
	if err != nil {
		return "", fmt.Errorf("failed to retrieve secret: %w", err)
	}

	var secretData map[string]string
	if err := json.Unmarshal([]byte(*result.SecretString), &secretData); err != nil {
		return "", fmt.Errorf("failed to parse secret: %w", err)
	}

	// Normalize channel name (remove # prefix if present)
	channelKey := strings.TrimPrefix(channel, "#")

	webhookURL, ok := secretData[channelKey]
	if !ok {
		return "", fmt.Errorf("webhook URL not found for channel '%s' in secret", channelKey)
	}

	return webhookURL, nil
}

// SlackClient handles Slack webhook operations
type SlackClient struct {
	httpClient *http.Client
}

// NewSlackClient creates a new SlackClient instance
func NewSlackClient() *SlackClient {
	return &SlackClient{
		httpClient: &http.Client{},
	}
}

// SendMessage sends a message to Slack via webhook
func (sc *SlackClient) SendMessage(webhookURL string, req *SlackRequest) error {
	channel := req.Channel
	if channel == "" {
		channel = defaultChannel
	}

	// Ensure channel has # prefix (unless it's a channel ID starting with C)
	if !strings.HasPrefix(channel, "#") && !strings.HasPrefix(channel, "C") {
		channel = "#" + channel
	}

	// Determine text content (backwards compatibility)
	text := req.Text
	if text == "" {
		text = req.Message
	}

	// Build base payload
	payload := SlackPayload{
		Channel:        channel,
		Text:           text,
		Username:       req.Username,
		IconEmoji:      req.IconEmoji,
		IconURL:        req.IconURL,
		ThreadTS:       req.ThreadTS,
		ReplyBroadcast: req.ReplyBroadcast,
	}

	// Add blocks if provided
	if len(req.Blocks) > 0 {
		payload.Blocks = req.Blocks
	}

	// Add or build attachments
	if len(req.Attachments) > 0 {
		payload.Attachments = req.Attachments
	} else if req.Env != "" || req.App != "" || req.Service != "" || req.Color != "" {
		// Auto-build attachment from metadata
		attachment := sc.buildAttachmentFromMetadata(req)
		payload.Attachments = []SlackAttachment{attachment}
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := sc.httpClient.Post(webhookURL, "application/json", bytes.NewBuffer(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to send request to Slack: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack API error: status code %d", resp.StatusCode)
	}

	return nil
}

// buildAttachmentFromMetadata creates an attachment from metadata fields
func (sc *SlackClient) buildAttachmentFromMetadata(req *SlackRequest) SlackAttachment {
	attachment := SlackAttachment{
		Color:      getColorForLevel(req.Level, req.Color),
		MarkdownIn: []string{"text", "fields"},
	}

	// Build fields from metadata
	var fields []SlackAttachmentField

	if req.Env != "" {
		fields = append(fields, SlackAttachmentField{
			Title: "Environment",
			Value: formatEnv(req.Env),
			Short: true,
		})
	}

	if req.App != "" {
		fields = append(fields, SlackAttachmentField{
			Title: "Application",
			Value: req.App,
			Short: true,
		})
	}

	if req.Service != "" {
		fields = append(fields, SlackAttachmentField{
			Title: "Service",
			Value: req.Service,
			Short: true,
		})
	}

	if req.Level != "" {
		fields = append(fields, SlackAttachmentField{
			Title: "Level",
			Value: strings.ToUpper(req.Level),
			Short: true,
		})
	}

	// Add extra fields
	for key, value := range req.Extra {
		if strValue, ok := value.(string); ok {
			fields = append(fields, SlackAttachmentField{
				Title: key,
				Value: strValue,
				Short: true,
			})
		}
	}

	attachment.Fields = fields
	return attachment
}

// getColorForLevel returns appropriate color based on log level or custom color
func getColorForLevel(level, customColor string) string {
	if customColor != "" {
		return customColor
	}

	switch strings.ToLower(level) {
	case "error", "critical", "fatal":
		return "danger"
	case "warning", "warn":
		return "warning"
	case "info", "success":
		return "good"
	default:
		return "#36a64f" // Default green
	}
}

// formatEnv formats environment name with emoji
func formatEnv(env string) string {
	switch strings.ToLower(env) {
	case "prod", "production":
		return "🔴 Production"
	case "staging", "stage":
		return "🟡 Staging"
	case "dev", "development":
		return "🟢 Development"
	default:
		return env
	}
}

// parseRequest parses the incoming request (direct invocation or API Gateway)
func parseRequest(request interface{}) (*SlackRequest, error) {
	var req SlackRequest

	switch v := request.(type) {
	case events.APIGatewayProxyRequest:
		// API Gateway event
		if err := json.Unmarshal([]byte(v.Body), &req); err != nil {
			return nil, fmt.Errorf("failed to parse API Gateway body: %w", err)
		}
	default:
		// Direct invocation
		bytes, err := json.Marshal(request)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}
		if err := json.Unmarshal(bytes, &req); err != nil {
			return nil, fmt.Errorf("failed to parse request: %w", err)
		}
	}

	// Validate that at least one content field is provided
	if req.Message == "" && req.Text == "" && len(req.Blocks) == 0 && len(req.Attachments) == 0 {
		return nil, fmt.Errorf("missing content: provide at least one of 'message', 'text', 'blocks', or 'attachments'")
	}

	return &req, nil
}

// createResponse creates a Lambda response
func createResponse(statusCode int, body interface{}) Response {
	bodyBytes, _ := json.Marshal(body)

	return Response{
		StatusCode: statusCode,
		Body:       string(bodyBytes),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}
}

// Handler is the Lambda function handler
func Handler(ctx context.Context, request interface{}) (Response, error) {
	// Parse request
	req, err := parseRequest(request)
	if err != nil {
		return createResponse(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		}), nil
	}

	// Get webhook URL from Secrets Manager
	sm, err := NewSecretManager(ctx)
	if err != nil {
		return createResponse(http.StatusInternalServerError, ErrorResponse{
			Error: fmt.Sprintf("failed to initialize secrets manager: %v", err),
		}), nil
	}

	// Determine channel for webhook URL lookup
	channel := req.Channel
	if channel == "" {
		channel = defaultChannel
	}
	// Remove # prefix for secret key lookup
	channelKey := strings.TrimPrefix(channel, "#")

	webhookURL, err := sm.GetWebhookURL(ctx, channelKey)
	if err != nil {
		return createResponse(http.StatusInternalServerError, ErrorResponse{
			Error: fmt.Sprintf("failed to get webhook URL: %v", err),
		}), nil
	}

	// Send message to Slack
	slackClient := NewSlackClient()
	if err := slackClient.SendMessage(webhookURL, req); err != nil {
		return createResponse(http.StatusInternalServerError, ErrorResponse{
			Error: fmt.Sprintf("failed to send Slack message: %v", err),
		}), nil
	}

	// Return success response
	// Reuse the channel variable from above, but format it for display
	displayChannel := channel
	if !strings.HasPrefix(displayChannel, "#") && !strings.HasPrefix(displayChannel, "C") {
		displayChannel = "#" + displayChannel
	}

	return createResponse(http.StatusOK, SuccessResponse{
		Message: "Message sent successfully",
		Details: map[string]interface{}{
			"status":  "success",
			"channel": displayChannel,
		},
	}), nil
}

func main() {
	lambda.Start(Handler)
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}
