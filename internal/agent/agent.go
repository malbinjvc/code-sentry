package agent

import (
	"encoding/json"
	"fmt"

	"github.com/malbinjvc/code-sentry/internal/analyzer"
	"github.com/malbinjvc/code-sentry/internal/client"
)

// MaxToolIterations limits the agent loop to prevent infinite loops.
const MaxToolIterations = 10

// Agent is the review agent that orchestrates code analysis via tool-use.
type Agent struct {
	client   client.Client
	registry *ToolRegistry
}

// NewAgent creates a new review agent.
func NewAgent(c client.Client, registry *ToolRegistry) *Agent {
	return &Agent{
		client:   c,
		registry: registry,
	}
}

// ReviewRequest represents a request to review code.
type ReviewRequest struct {
	Code     string `json:"code"`
	Language string `json:"language"`
	Context  string `json:"context,omitempty"`
	IsDiff   bool   `json:"is_diff,omitempty"`
}

// ReviewResult represents the result of a review.
type ReviewResult struct {
	Summary     analyzer.ReviewSummary `json:"summary"`
	AgentOutput string                 `json:"agent_output"`
}

// Review performs a full code review using the agent tool-use loop.
func (a *Agent) Review(req ReviewRequest) (*ReviewResult, error) {
	if req.Code == "" {
		return nil, fmt.Errorf("code is required")
	}

	// Build system prompt
	systemPrompt := SystemPrompt
	if req.IsDiff {
		systemPrompt = DiffReviewPrompt
	}

	// Build user message
	userContent := fmt.Sprintf("Please review the following %s code:\n\n```%s\n%s\n```",
		req.Language, req.Language, req.Code)
	if req.Context != "" {
		userContent += fmt.Sprintf("\n\nAdditional context: %s", req.Context)
	}

	messages := []client.Message{
		client.NewTextMessage(client.RoleUser, userContent),
	}

	// Tool-use loop
	var allFindings []analyzer.Finding

	for i := 0; i < MaxToolIterations; i++ {
		resp, err := a.client.SendMessage(client.Request{
			Model:     "claude-sonnet-4-20250514",
			MaxTokens: 4096,
			System:    systemPrompt,
			Messages:  messages,
			Tools:     a.registry.Definitions(),
		})
		if err != nil {
			return nil, fmt.Errorf("Claude API error: %w", err)
		}

		// Check if we need to execute tools
		hasToolUse := false
		var toolResults []client.ContentBlock

		for _, block := range resp.Content {
			if block.Type == "tool_use" {
				hasToolUse = true
				tool, ok := a.registry.Get(block.Name)
				if !ok {
					toolResults = append(toolResults, client.ContentBlock{
						Type: "tool_result",
						ID:   block.ID,
						Text: fmt.Sprintf("Unknown tool: %s", block.Name),
					})
					continue
				}

				result, execErr := tool.Execute(block.Input)
				if execErr != nil {
					toolResults = append(toolResults, client.ContentBlock{
						Type: "tool_result",
						ID:   block.ID,
						Text: fmt.Sprintf("Tool error: %s", execErr.Error()),
					})
					continue
				}

				// Parse findings from tool result
				var summary analyzer.ReviewSummary
				if json.Unmarshal([]byte(result), &summary) == nil {
					allFindings = append(allFindings, summary.Findings...)
				}

				toolResults = append(toolResults, client.ContentBlock{
					Type: "tool_result",
					ID:   block.ID,
					Text: result,
				})
			}
		}

		if !hasToolUse {
			// Agent is done - extract final text
			var agentOutput string
			for _, block := range resp.Content {
				if block.Type == "text" {
					agentOutput += block.Text
				}
			}

			// Aggregate all findings from tools
			aggregated := analyzer.AggregateFindings(allFindings)

			return &ReviewResult{
				Summary:     aggregated,
				AgentOutput: agentOutput,
			}, nil
		}

		// Add assistant response and tool results to messages
		messages = append(messages, client.NewContentBlockMessage(client.RoleAssistant, resp.Content))

		// Build tool result message
		var resultBlocks []client.ContentBlock
		for _, tr := range toolResults {
			resultBlocks = append(resultBlocks, client.ContentBlock{
				Type: "tool_result",
				ID:   tr.ID,
				Text: tr.Text,
			})
		}
		messages = append(messages, client.NewContentBlockMessage(client.RoleUser, resultBlocks))
	}

	// Max iterations reached
	aggregated := analyzer.AggregateFindings(allFindings)
	return &ReviewResult{
		Summary:     aggregated,
		AgentOutput: "Analysis stopped: maximum tool iterations reached",
	}, nil
}

// DirectSecurityAnalysis runs only the security analyzer without the agent loop.
func (a *Agent) DirectSecurityAnalysis(code string) (*analyzer.ReviewSummary, error) {
	if code == "" {
		return nil, fmt.Errorf("code is required")
	}

	tool, ok := a.registry.Get("analyze_security")
	if !ok {
		return nil, fmt.Errorf("security tool not found")
	}

	input, _ := json.Marshal(analyzeInput{Code: code})
	result, err := tool.Execute(input)
	if err != nil {
		return nil, err
	}

	var summary analyzer.ReviewSummary
	if err := json.Unmarshal([]byte(result), &summary); err != nil {
		return nil, fmt.Errorf("failed to parse results: %w", err)
	}

	return &summary, nil
}

// DirectBugAnalysis runs only the bug analyzer without the agent loop.
func (a *Agent) DirectBugAnalysis(code string) (*analyzer.ReviewSummary, error) {
	if code == "" {
		return nil, fmt.Errorf("code is required")
	}

	tool, ok := a.registry.Get("analyze_bugs")
	if !ok {
		return nil, fmt.Errorf("bug tool not found")
	}

	input, _ := json.Marshal(analyzeInput{Code: code})
	result, err := tool.Execute(input)
	if err != nil {
		return nil, err
	}

	var summary analyzer.ReviewSummary
	if err := json.Unmarshal([]byte(result), &summary); err != nil {
		return nil, fmt.Errorf("failed to parse results: %w", err)
	}

	return &summary, nil
}
