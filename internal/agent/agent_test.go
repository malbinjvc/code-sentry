package agent

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/malbinjvc/code-sentry/internal/client"
)

// mockClaudeClient implements client.Client for testing.
type mockClaudeClient struct {
	responses []*client.Response
	callIndex int
	err       error
}

func (m *mockClaudeClient) SendMessage(_ client.Request) (*client.Response, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.callIndex >= len(m.responses) {
		return nil, fmt.Errorf("no more mock responses (call %d)", m.callIndex)
	}
	resp := m.responses[m.callIndex]
	m.callIndex++
	return resp, nil
}

func TestAgentReviewEmptyCode(t *testing.T) {
	a := NewAgent(&mockClaudeClient{}, NewToolRegistry())
	_, err := a.Review(ReviewRequest{Code: ""})
	if err == nil {
		t.Error("expected error for empty code")
	}
}

func TestAgentReviewTextResponse(t *testing.T) {
	// Mock: Claude returns a text response immediately (no tool use)
	mock := &mockClaudeClient{
		responses: []*client.Response{
			{
				ID:         "msg_1",
				StopReason: "end_turn",
				Content: []client.ContentBlock{
					{Type: "text", Text: "Code looks good, no issues found."},
				},
			},
		},
	}

	a := NewAgent(mock, NewToolRegistry())
	result, err := a.Review(ReviewRequest{
		Code:     "fmt.Println(\"hello\")",
		Language: "go",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.AgentOutput != "Code looks good, no issues found." {
		t.Errorf("unexpected output: %s", result.AgentOutput)
	}
}

func TestAgentReviewWithToolUse(t *testing.T) {
	securityInput, _ := json.Marshal(map[string]string{
		"code": `password = "secret"`,
	})

	// Mock: Claude calls a tool, then provides final response
	mock := &mockClaudeClient{
		responses: []*client.Response{
			{
				ID:         "msg_1",
				StopReason: "tool_use",
				Content: []client.ContentBlock{
					{Type: "text", Text: "Let me analyze this code."},
					{
						Type:  "tool_use",
						ID:    "tu_1",
						Name:  "analyze_security",
						Input: securityInput,
					},
				},
			},
			{
				ID:         "msg_2",
				StopReason: "end_turn",
				Content: []client.ContentBlock{
					{Type: "text", Text: "Found security issues in the code."},
				},
			},
		},
	}

	a := NewAgent(mock, NewToolRegistry())
	result, err := a.Review(ReviewRequest{
		Code:     `password = "secret"`,
		Language: "go",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.AgentOutput != "Found security issues in the code." {
		t.Errorf("unexpected output: %s", result.AgentOutput)
	}
	// Should have findings from the security tool
	if result.Summary.TotalCount == 0 {
		t.Error("expected findings from security analysis")
	}
}

func TestAgentReviewUnknownTool(t *testing.T) {
	// Mock: Claude calls an unknown tool, then provides final response
	mock := &mockClaudeClient{
		responses: []*client.Response{
			{
				ID:         "msg_1",
				StopReason: "tool_use",
				Content: []client.ContentBlock{
					{
						Type:  "tool_use",
						ID:    "tu_1",
						Name:  "unknown_tool",
						Input: json.RawMessage(`{}`),
					},
				},
			},
			{
				ID:         "msg_2",
				StopReason: "end_turn",
				Content: []client.ContentBlock{
					{Type: "text", Text: "Done."},
				},
			},
		},
	}

	a := NewAgent(mock, NewToolRegistry())
	result, err := a.Review(ReviewRequest{
		Code:     "test",
		Language: "go",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.AgentOutput != "Done." {
		t.Errorf("unexpected output: %s", result.AgentOutput)
	}
}

func TestAgentReviewAPIError(t *testing.T) {
	mock := &mockClaudeClient{
		err: fmt.Errorf("API connection failed"),
	}

	a := NewAgent(mock, NewToolRegistry())
	_, err := a.Review(ReviewRequest{
		Code:     "test",
		Language: "go",
	})
	if err == nil {
		t.Error("expected error from API failure")
	}
}

func TestAgentReviewWithContext(t *testing.T) {
	mock := &mockClaudeClient{
		responses: []*client.Response{
			{
				ID:         "msg_1",
				StopReason: "end_turn",
				Content: []client.ContentBlock{
					{Type: "text", Text: "Reviewed with context."},
				},
			},
		},
	}

	a := NewAgent(mock, NewToolRegistry())
	result, err := a.Review(ReviewRequest{
		Code:     "func handler() {}",
		Language: "go",
		Context:  "This is an HTTP handler for a REST API",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.AgentOutput != "Reviewed with context." {
		t.Errorf("unexpected output: %s", result.AgentOutput)
	}
}

func TestAgentReviewDiff(t *testing.T) {
	mock := &mockClaudeClient{
		responses: []*client.Response{
			{
				ID:         "msg_1",
				StopReason: "end_turn",
				Content: []client.ContentBlock{
					{Type: "text", Text: "Diff reviewed."},
				},
			},
		},
	}

	a := NewAgent(mock, NewToolRegistry())
	result, err := a.Review(ReviewRequest{
		Code:     "--- a/main.go\n+++ b/main.go\n+fmt.Println()",
		Language: "diff",
		IsDiff:   true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.AgentOutput != "Diff reviewed." {
		t.Errorf("unexpected output: %s", result.AgentOutput)
	}
}

func TestAgentDirectSecurityAnalysis(t *testing.T) {
	a := NewAgent(&mockClaudeClient{}, NewToolRegistry())
	summary, err := a.DirectSecurityAnalysis(`password = "secret123"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.TotalCount == 0 {
		t.Error("expected security findings")
	}
}

func TestAgentDirectSecurityAnalysisEmpty(t *testing.T) {
	a := NewAgent(&mockClaudeClient{}, NewToolRegistry())
	_, err := a.DirectSecurityAnalysis("")
	if err == nil {
		t.Error("expected error for empty code")
	}
}

func TestAgentDirectBugAnalysis(t *testing.T) {
	a := NewAgent(&mockClaudeClient{}, NewToolRegistry())
	summary, err := a.DirectBugAnalysis(`result, _ := doSomething()`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.TotalCount == 0 {
		t.Error("expected bug findings")
	}
}

func TestAgentDirectBugAnalysisEmpty(t *testing.T) {
	a := NewAgent(&mockClaudeClient{}, NewToolRegistry())
	_, err := a.DirectBugAnalysis("")
	if err == nil {
		t.Error("expected error for empty code")
	}
}
