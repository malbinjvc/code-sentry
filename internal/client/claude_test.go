package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// mockClient implements Client for testing.
type mockClient struct {
	response *Response
	err      error
}

func (m *mockClient) SendMessage(_ Request) (*Response, error) {
	return m.response, m.err
}

func TestMockClientInterface(t *testing.T) {
	// Verify mockClient satisfies the Client interface
	var c Client = &mockClient{
		response: &Response{
			ID:         "msg_test",
			Type:       "message",
			Role:       "assistant",
			StopReason: "end_turn",
			Content: []ContentBlock{
				{Type: "text", Text: "Hello"},
			},
		},
	}

	resp, err := c.SendMessage(Request{
		Model:     "claude-sonnet-4-20250514",
		MaxTokens: 100,
		Messages:  []Message{NewTextMessage(RoleUser, "Hi")},
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ID != "msg_test" {
		t.Errorf("expected msg_test, got %s", resp.ID)
	}
	if len(resp.Content) != 1 {
		t.Fatalf("expected 1 content block, got %d", len(resp.Content))
	}
	if resp.Content[0].Text != "Hello" {
		t.Errorf("expected Hello, got %s", resp.Content[0].Text)
	}
}

func TestNewHTTPClientNoAPIKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	_, err := NewHTTPClient()
	if err == nil {
		t.Error("expected error when ANTHROPIC_API_KEY is not set")
	}
}

func TestNewHTTPClientWithKey(t *testing.T) {
	c := NewHTTPClientWithKey("test-key")
	if c == nil {
		t.Fatal("expected non-nil client")
	}
	if c.apiKey != "test-key" {
		t.Errorf("expected test-key, got %s", c.apiKey)
	}
}

func TestHTTPClientSendMessage(t *testing.T) {
	// Create a test server that returns a mock response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request headers
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected application/json content type")
		}
		if r.Header.Get("x-api-key") != "test-key" {
			t.Errorf("expected test-key API key")
		}
		if r.Header.Get("anthropic-version") != "2023-06-01" {
			t.Errorf("expected 2023-06-01 version")
		}

		resp := Response{
			ID:         "msg_123",
			Type:       "message",
			Role:       "assistant",
			StopReason: "end_turn",
			Content: []ContentBlock{
				{Type: "text", Text: "Review complete"},
			},
			Usage: Usage{InputTokens: 10, OutputTokens: 20},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	c := &HTTPClient{
		apiKey:     "test-key",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	resp, err := c.SendMessage(Request{
		Model:     "claude-sonnet-4-20250514",
		MaxTokens: 100,
		Messages:  []Message{NewTextMessage(RoleUser, "Review this code")},
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ID != "msg_123" {
		t.Errorf("expected msg_123, got %s", resp.ID)
	}
	if resp.StopReason != "end_turn" {
		t.Errorf("expected end_turn, got %s", resp.StopReason)
	}
}

func TestHTTPClientSendMessageAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": {"message": "invalid request"}}`))
	}))
	defer server.Close()

	c := &HTTPClient{
		apiKey:     "test-key",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	_, err := c.SendMessage(Request{
		Model:     "claude-sonnet-4-20250514",
		MaxTokens: 100,
	})

	if err == nil {
		t.Error("expected error for API error response")
	}
}

func TestNewTextMessage(t *testing.T) {
	msg := NewTextMessage(RoleUser, "hello")
	if msg.Role != RoleUser {
		t.Errorf("expected user role, got %s", msg.Role)
	}
	if msg.Content == nil {
		t.Error("expected non-nil content")
	}
}

func TestNewContentBlockMessage(t *testing.T) {
	blocks := []ContentBlock{
		{Type: "text", Text: "response"},
	}
	msg := NewContentBlockMessage(RoleAssistant, blocks)
	if msg.Role != RoleAssistant {
		t.Errorf("expected assistant role, got %s", msg.Role)
	}
}
