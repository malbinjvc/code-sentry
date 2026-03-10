package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/malbinjvc/code-sentry/internal/agent"
	"github.com/malbinjvc/code-sentry/internal/store"
)

// ReviewCodeRequest is the request body for POST /review.
type ReviewCodeRequest struct {
	Code     string `json:"code"`
	Language string `json:"language"`
	Context  string `json:"context,omitempty"`
}

// ReviewDiffRequest is the request body for POST /review/diff.
type ReviewDiffRequest struct {
	Diff    string `json:"diff"`
	Context string `json:"context,omitempty"`
}

// AnalyzeRequest is the request body for direct analysis endpoints.
type AnalyzeRequest struct {
	Code string `json:"code"`
}

// ErrorResponse is a standard error response.
type ErrorResponse struct {
	Error string `json:"error"`
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "code-sentry",
	})
}

func (a *App) handleReviewCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req ReviewCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	if req.Code == "" {
		writeError(w, http.StatusBadRequest, "code field is required")
		return
	}
	if req.Language == "" {
		writeError(w, http.StatusBadRequest, "language field is required")
		return
	}
	if len(req.Code) > 100000 {
		writeError(w, http.StatusBadRequest, "code exceeds maximum length of 100000 characters")
		return
	}

	// Create review record
	reviewID := generateID()
	now := time.Now()
	review := store.Review{
		ID:        reviewID,
		Code:      req.Code,
		Language:  req.Language,
		Context:   req.Context,
		Status:    store.StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := a.store.Create(review); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create review")
		return
	}

	// Run review
	result, err := a.agent.Review(agent.ReviewRequest{
		Code:     req.Code,
		Language: req.Language,
		Context:  req.Context,
	})
	if err != nil {
		review.Status = store.StatusFailed
		review.Error = err.Error()
		a.store.Update(review)
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("review failed: %s", err.Error()))
		return
	}

	review.Status = store.StatusCompleted
	review.Summary = &result.Summary
	a.store.Update(review)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"id":           reviewID,
		"status":       review.Status,
		"summary":      result.Summary,
		"agent_output": result.AgentOutput,
	})
}

func (a *App) handleReviewDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req ReviewDiffRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	if req.Diff == "" {
		writeError(w, http.StatusBadRequest, "diff field is required")
		return
	}
	if len(req.Diff) > 100000 {
		writeError(w, http.StatusBadRequest, "diff exceeds maximum length of 100000 characters")
		return
	}

	// Create review record
	reviewID := generateID()
	now := time.Now()
	review := store.Review{
		ID:        reviewID,
		Diff:      req.Diff,
		Language:  "diff",
		Context:   req.Context,
		Status:    store.StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := a.store.Create(review); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create review")
		return
	}

	result, err := a.agent.Review(agent.ReviewRequest{
		Code:     req.Diff,
		Language: "diff",
		Context:  req.Context,
		IsDiff:   true,
	})
	if err != nil {
		review.Status = store.StatusFailed
		review.Error = err.Error()
		a.store.Update(review)
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("review failed: %s", err.Error()))
		return
	}

	review.Status = store.StatusCompleted
	review.Summary = &result.Summary
	a.store.Update(review)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"id":           reviewID,
		"status":       review.Status,
		"summary":      result.Summary,
		"agent_output": result.AgentOutput,
	})
}

func (a *App) handleListReviews(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	reviews := a.store.List()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"reviews": reviews,
		"count":   len(reviews),
	})
}

func (a *App) handleGetReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Extract ID from path: /reviews/{id}
	id := extractPathParam(r.URL.Path, "/reviews/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "review ID is required")
		return
	}

	review, err := a.store.Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "review not found")
		return
	}

	writeJSON(w, http.StatusOK, review)
}

func (a *App) handleAnalyzeSecurity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	if req.Code == "" {
		writeError(w, http.StatusBadRequest, "code field is required")
		return
	}

	summary, err := a.agent.DirectSecurityAnalysis(req.Code)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

func (a *App) handleAnalyzeBugs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	if req.Code == "" {
		writeError(w, http.StatusBadRequest, "code field is required")
		return
	}

	summary, err := a.agent.DirectBugAnalysis(req.Code)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, summary)
}

func (a *App) handleListTools(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	tools := a.registry.Info()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tools": tools,
		"count": len(tools),
	})
}

func (a *App) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	stats := a.store.GetStats()
	writeJSON(w, http.StatusOK, stats)
}

// writeJSON writes a JSON response.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{Error: message})
}

// extractPathParam extracts a parameter from the URL path.
func extractPathParam(path, prefix string) string {
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	param := strings.TrimPrefix(path, prefix)
	// Remove trailing slashes
	param = strings.TrimRight(param, "/")
	return param
}

// generateID generates a simple unique ID based on timestamp.
func generateID() string {
	return fmt.Sprintf("rev_%d", time.Now().UnixNano())
}
