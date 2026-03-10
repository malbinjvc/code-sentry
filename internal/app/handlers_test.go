package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/malbinjvc/code-sentry/internal/agent"
	"github.com/malbinjvc/code-sentry/internal/client"
	"github.com/malbinjvc/code-sentry/internal/store"
)

// testMockClient implements client.Client for handler tests.
type testMockClient struct {
	responses []*client.Response
	callIndex int
}

func (m *testMockClient) SendMessage(_ client.Request) (*client.Response, error) {
	if m.callIndex >= len(m.responses) {
		return nil, fmt.Errorf("no more mock responses")
	}
	resp := m.responses[m.callIndex]
	m.callIndex++
	return resp, nil
}

func newTestApp() *App {
	mock := &testMockClient{
		responses: []*client.Response{
			{
				ID:         "msg_test",
				StopReason: "end_turn",
				Content: []client.ContentBlock{
					{Type: "text", Text: "Code reviewed."},
				},
			},
		},
	}
	registry := agent.NewToolRegistry()
	ag := agent.NewAgent(mock, registry)
	st := store.NewMemoryStore()
	return New(ag, st, registry)
}

func TestHealthEndpoint(t *testing.T) {
	app := newTestApp()
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "ok" {
		t.Errorf("expected ok, got %s", resp["status"])
	}
	if resp["service"] != "code-sentry" {
		t.Errorf("expected code-sentry, got %s", resp["service"])
	}
}

func TestHealthEndpointMethodNotAllowed(t *testing.T) {
	app := newTestApp()
	req := httptest.NewRequest("POST", "/health", nil)
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
}

func TestReviewCodeEndpoint(t *testing.T) {
	app := newTestApp()
	body := ReviewCodeRequest{
		Code:     `fmt.Println("hello")`,
		Language: "go",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/review", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "completed" {
		t.Errorf("expected completed, got %s", resp["status"])
	}
}

func TestReviewCodeMissingCode(t *testing.T) {
	app := newTestApp()
	body := ReviewCodeRequest{Language: "go"}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/review", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestReviewCodeMissingLanguage(t *testing.T) {
	app := newTestApp()
	body := ReviewCodeRequest{Code: "some code"}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/review", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestReviewCodeInvalidJSON(t *testing.T) {
	app := newTestApp()
	req := httptest.NewRequest("POST", "/review", bytes.NewReader([]byte(`{invalid`)))
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestReviewDiffEndpoint(t *testing.T) {
	app := newTestApp()
	body := ReviewDiffRequest{
		Diff: "--- a/main.go\n+++ b/main.go\n+fmt.Println()",
	}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/review/diff", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestReviewDiffMissingDiff(t *testing.T) {
	app := newTestApp()
	body := ReviewDiffRequest{}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/review/diff", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestListReviewsEndpoint(t *testing.T) {
	app := newTestApp()
	req := httptest.NewRequest("GET", "/reviews", nil)
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["count"].(float64) != 0 {
		t.Errorf("expected 0 reviews, got %v", resp["count"])
	}
}

func TestGetReviewEndpoint(t *testing.T) {
	app := newTestApp()

	// First create a review
	body := ReviewCodeRequest{Code: "test", Language: "go"}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/review", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()
	app.mux.ServeHTTP(w, req)

	var createResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&createResp)
	reviewID := createResp["id"].(string)

	// Now get it
	req = httptest.NewRequest("GET", "/reviews/"+reviewID, nil)
	w = httptest.NewRecorder()
	app.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetReviewNotFound(t *testing.T) {
	app := newTestApp()
	req := httptest.NewRequest("GET", "/reviews/nonexistent", nil)
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestAnalyzeSecurityEndpoint(t *testing.T) {
	app := newTestApp()
	body := AnalyzeRequest{Code: `password = "secret123"`}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/analyze/security", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["total_count"].(float64) == 0 {
		t.Error("expected security findings")
	}
}

func TestAnalyzeSecurityMissingCode(t *testing.T) {
	app := newTestApp()
	body := AnalyzeRequest{}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/analyze/security", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestAnalyzeBugsEndpoint(t *testing.T) {
	app := newTestApp()
	body := AnalyzeRequest{Code: `result, _ := doSomething()`}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/analyze/bugs", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestListToolsEndpoint(t *testing.T) {
	app := newTestApp()
	req := httptest.NewRequest("GET", "/tools", nil)
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["count"].(float64) != 4 {
		t.Errorf("expected 4 tools, got %v", resp["count"])
	}
}

func TestStatsEndpoint(t *testing.T) {
	app := newTestApp()
	req := httptest.NewRequest("GET", "/stats", nil)
	w := httptest.NewRecorder()

	app.mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["total_reviews"].(float64) != 0 {
		t.Errorf("expected 0 total reviews, got %v", resp["total_reviews"])
	}
}

func TestSecurityHeadersMiddleware(t *testing.T) {
	app := newTestApp()
	handler := app.Handler()

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	expectedHeaders := map[string]string{
		"X-Frame-Options":       "DENY",
		"X-Content-Type-Options": "nosniff",
		"X-XSS-Protection":      "1; mode=block",
	}

	for key, expected := range expectedHeaders {
		got := w.Header().Get(key)
		if got != expected {
			t.Errorf("header %s: expected %s, got %s", key, expected, got)
		}
	}
}

func TestExtractPathParam(t *testing.T) {
	tests := []struct {
		path     string
		prefix   string
		expected string
	}{
		{"/reviews/abc123", "/reviews/", "abc123"},
		{"/reviews/abc123/", "/reviews/", "abc123"},
		{"/reviews/", "/reviews/", ""},
		{"/other/path", "/reviews/", ""},
	}

	for _, tt := range tests {
		got := extractPathParam(tt.path, tt.prefix)
		if got != tt.expected {
			t.Errorf("extractPathParam(%s, %s) = %s, want %s", tt.path, tt.prefix, got, tt.expected)
		}
	}
}
