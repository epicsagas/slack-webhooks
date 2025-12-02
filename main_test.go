package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

// TestGetColorForLevel tests color mapping based on log level
func TestGetColorForLevel(t *testing.T) {
	tests := []struct {
		name        string
		level       string
		customColor string
		want        string
	}{
		{"Custom color takes precedence", "error", "#FF0000", "#FF0000"},
		{"Error level", "error", "", "danger"},
		{"Critical level", "critical", "", "danger"},
		{"Fatal level", "fatal", "", "danger"},
		{"Warning level", "warning", "", "warning"},
		{"Warn level", "warn", "", "warning"},
		{"Info level", "info", "", "good"},
		{"Success level", "success", "", "good"},
		{"Default level", "unknown", "", "#36a64f"},
		{"Empty level", "", "", "#36a64f"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getColorForLevel(tt.level, tt.customColor)
			if got != tt.want {
				t.Errorf("getColorForLevel(%q, %q) = %q, want %q", tt.level, tt.customColor, got, tt.want)
			}
		})
	}
}

// TestFormatEnv tests environment name formatting
func TestFormatEnv(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{"Production", "prod", "🔴 Production"},
		{"Production full", "production", "🔴 Production"},
		{"Staging", "staging", "🟡 Staging"},
		{"Stage", "stage", "🟡 Staging"},
		{"Development", "dev", "🟢 Development"},
		{"Development full", "development", "🟢 Development"},
		{"Custom env", "qa", "qa"},
		{"Empty env", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatEnv(tt.env)
			if got != tt.want {
				t.Errorf("formatEnv(%q) = %q, want %q", tt.env, got, tt.want)
			}
		})
	}
}

// TestBuildAttachmentFromMetadata tests attachment building from metadata
func TestBuildAttachmentFromMetadata(t *testing.T) {
	sc := NewSlackClient()

	tests := []struct {
		name          string
		req           *SlackRequest
		wantColor     string
		wantFieldsMin int
	}{
		{
			name: "All metadata fields",
			req: &SlackRequest{
				Env:     "production",
				App:     "test-app",
				Service: "api-gateway",
				Level:   "error",
				Extra: map[string]interface{}{
					"Region": "ap-northeast-2",
				},
			},
			wantColor:     "danger",
			wantFieldsMin: 5, // env, app, service, level, region
		},
		{
			name: "Partial metadata",
			req: &SlackRequest{
				Env:   "dev",
				Level: "info",
			},
			wantColor:     "good",
			wantFieldsMin: 2, // env, level
		},
		{
			name: "Custom color",
			req: &SlackRequest{
				Env:   "staging",
				Color: "#FF00FF",
			},
			wantColor:     "#FF00FF",
			wantFieldsMin: 1, // env
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attachment := sc.buildAttachmentFromMetadata(tt.req)

			if attachment.Color != tt.wantColor {
				t.Errorf("Color = %q, want %q", attachment.Color, tt.wantColor)
			}

			if len(attachment.Fields) < tt.wantFieldsMin {
				t.Errorf("Fields count = %d, want at least %d", len(attachment.Fields), tt.wantFieldsMin)
			}

			// Verify markdown is enabled
			if len(attachment.MarkdownIn) != 2 {
				t.Errorf("MarkdownIn = %v, want [text, fields]", attachment.MarkdownIn)
			}
		})
	}
}

// TestParseRequest tests request parsing
func TestParseRequest(t *testing.T) {
	tests := []struct {
		name    string
		request interface{}
		wantErr bool
	}{
		{
			name: "Valid direct invocation with message",
			request: map[string]interface{}{
				"message": "Test message",
				"channel": "alerts",
			},
			wantErr: false,
		},
		{
			name: "Valid direct invocation with text",
			request: map[string]interface{}{
				"text":    "Test message",
				"channel": "alerts",
			},
			wantErr: false,
		},
		{
			name: "Valid with blocks only",
			request: map[string]interface{}{
				"blocks": []map[string]interface{}{
					{"type": "section", "text": map[string]string{"type": "plain_text", "text": "Hello"}},
				},
			},
			wantErr: false,
		},
		{
			name: "Valid with attachments only",
			request: map[string]interface{}{
				"attachments": []map[string]interface{}{
					{"color": "good", "text": "Success"},
				},
			},
			wantErr: false,
		},
		{
			name: "Missing all content fields",
			request: map[string]interface{}{
				"channel": "alerts",
			},
			wantErr: true,
		},
		{
			name: "Valid API Gateway event",
			request: events.APIGatewayProxyRequest{
				Body: `{"text":"API Gateway message","channel":"test"}`,
			},
			wantErr: false,
		},
		{
			name: "Invalid API Gateway body",
			request: events.APIGatewayProxyRequest{
				Body: `{invalid json}`,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := parseRequest(tt.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseRequest() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && req == nil {
				t.Error("parseRequest() returned nil request without error")
			}
		})
	}
}

// TestSendMessage tests Slack message sending with mock server
func TestSendMessage(t *testing.T) {
	tests := []struct {
		name           string
		req            *SlackRequest
		serverResponse int
		wantErr        bool
	}{
		{
			name: "Simple text message",
			req: &SlackRequest{
				Text:    "Test message",
				Channel: "alerts",
			},
			serverResponse: http.StatusOK,
			wantErr:        false,
		},
		{
			name: "Message with blocks",
			req: &SlackRequest{
				Text: "Fallback text",
				Blocks: []map[string]interface{}{
					{"type": "header", "text": map[string]string{"type": "plain_text", "text": "Header"}},
				},
			},
			serverResponse: http.StatusOK,
			wantErr:        false,
		},
		{
			name: "Message with metadata (auto-attachment)",
			req: &SlackRequest{
				Text:    "Error message",
				Env:     "production",
				App:     "test-app",
				Level:   "error",
				Channel: "alerts",
			},
			serverResponse: http.StatusOK,
			wantErr:        false,
		},
		{
			name: "Slack API error",
			req: &SlackRequest{
				Text: "Test",
			},
			serverResponse: http.StatusBadRequest,
			wantErr:        true,
		},
		{
			name: "Channel ID (no # prefix)",
			req: &SlackRequest{
				Text:    "Test",
				Channel: "C123ABC456",
			},
			serverResponse: http.StatusOK,
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock Slack server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify request method
				if r.Method != http.MethodPost {
					t.Errorf("Expected POST request, got %s", r.Method)
				}

				// Verify content type
				if ct := r.Header.Get("Content-Type"); ct != "application/json" {
					t.Errorf("Expected Content-Type: application/json, got %s", ct)
				}

				// Read and validate payload
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatalf("Failed to read request body: %v", err)
				}

				var payload SlackPayload
				if err := json.Unmarshal(body, &payload); err != nil {
					t.Fatalf("Failed to unmarshal payload: %v", err)
				}

				// Verify channel format
				if payload.Channel != "" && !strings.HasPrefix(payload.Channel, "#") && !strings.HasPrefix(payload.Channel, "C") {
					t.Errorf("Channel should start with # or C, got %s", payload.Channel)
				}

				// Send response
				w.WriteHeader(tt.serverResponse)
			}))
			defer server.Close()

			// Create client and send message
			client := NewSlackClient()
			err := client.SendMessage(server.URL, tt.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("SendMessage() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestHandler tests the Lambda handler function
func TestHandler(t *testing.T) {
	// This is a simple integration test
	// In production, you'd mock the SecretManager

	tests := []struct {
		name           string
		request        interface{}
		wantStatusCode int
	}{
		{
			name: "Missing content",
			request: map[string]interface{}{
				"channel": "test",
			},
			wantStatusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := Handler(context.Background(), tt.request)
			if err != nil {
				t.Fatalf("Handler returned error: %v", err)
			}

			if resp.StatusCode != tt.wantStatusCode {
				t.Errorf("StatusCode = %d, want %d", resp.StatusCode, tt.wantStatusCode)
			}
		})
	}
}

// TestSlackPayloadMarshaling tests JSON marshaling of complex payloads
func TestSlackPayloadMarshaling(t *testing.T) {
	payload := SlackPayload{
		Channel:  "#test",
		Text:     "Test message",
		Username: "Test Bot",
		Blocks: []map[string]interface{}{
			{
				"type": "section",
				"text": map[string]string{
					"type": "mrkdwn",
					"text": "*Bold text*",
				},
			},
		},
		Attachments: []SlackAttachment{
			{
				Color: "danger",
				Title: "Error",
				Fields: []SlackAttachmentField{
					{Title: "Environment", Value: "Production", Short: true},
					{Title: "Level", Value: "ERROR", Short: true},
				},
			},
		},
	}

	// Marshal to JSON
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to marshal payload: %v", err)
	}

	// Verify JSON structure
	var result map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &result); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	// Verify required fields
	if result["channel"] != "#test" {
		t.Errorf("Channel = %v, want #test", result["channel"])
	}

	if result["text"] != "Test message" {
		t.Errorf("Text = %v, want 'Test message'", result["text"])
	}

	// Verify blocks exist
	if _, ok := result["blocks"]; !ok {
		t.Error("Blocks field missing from JSON")
	}

	// Verify attachments exist
	if _, ok := result["attachments"]; !ok {
		t.Error("Attachments field missing from JSON")
	}
}

// BenchmarkSendMessage benchmarks the message sending
func BenchmarkSendMessage(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewSlackClient()
	req := &SlackRequest{
		Text:    "Benchmark message",
		Channel: "test",
		Env:     "production",
		App:     "benchmark",
		Level:   "info",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = client.SendMessage(server.URL, req)
	}
}

// BenchmarkGetColorForLevel benchmarks color mapping
func BenchmarkGetColorForLevel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = getColorForLevel("error", "")
		_ = getColorForLevel("warning", "")
		_ = getColorForLevel("info", "")
	}
}
