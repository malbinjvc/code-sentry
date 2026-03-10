package agent

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/malbinjvc/code-sentry/internal/analyzer"
	"github.com/malbinjvc/code-sentry/internal/client"
)

// Tool represents an analysis tool the agent can invoke.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]interface{}
	Execute     func(input json.RawMessage) (string, error)
}

// ToDefinition converts a Tool to a Claude API ToolDefinition.
func (t *Tool) ToDefinition() client.ToolDefinition {
	return client.ToolDefinition{
		Name:        t.Name,
		Description: t.Description,
		InputSchema: t.InputSchema,
	}
}

// ToolRegistry holds all available tools.
type ToolRegistry struct {
	tools map[string]*Tool
}

// NewToolRegistry creates a new tool registry with all analysis tools.
func NewToolRegistry() *ToolRegistry {
	registry := &ToolRegistry{
		tools: make(map[string]*Tool),
	}

	registry.registerSecurityTool()
	registry.registerBugsTool()
	registry.registerStyleTool()
	registry.registerSearchPatternsTool()

	return registry
}

// Get retrieves a tool by name.
func (r *ToolRegistry) Get(name string) (*Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// List returns all registered tool names.
func (r *ToolRegistry) List() []string {
	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	return names
}

// Definitions returns all tools as Claude API definitions.
func (r *ToolRegistry) Definitions() []client.ToolDefinition {
	defs := make([]client.ToolDefinition, 0, len(r.tools))
	for _, t := range r.tools {
		defs = append(defs, t.ToDefinition())
	}
	return defs
}

// ToolInfo returns a summary of all tools for API response.
type ToolInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Info returns info about all registered tools.
func (r *ToolRegistry) Info() []ToolInfo {
	infos := make([]ToolInfo, 0, len(r.tools))
	for _, t := range r.tools {
		infos = append(infos, ToolInfo{
			Name:        t.Name,
			Description: t.Description,
		})
	}
	return infos
}

type analyzeInput struct {
	Code string `json:"code"`
}

type searchInput struct {
	Code    string `json:"code"`
	Pattern string `json:"pattern"`
}

func (r *ToolRegistry) registerSecurityTool() {
	sa := analyzer.NewSecurityAnalyzer()
	r.tools["analyze_security"] = &Tool{
		Name:        "analyze_security",
		Description: "Analyze code for security vulnerabilities including OWASP top 10, hardcoded secrets, injection flaws, insecure crypto, and more.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"code": map[string]interface{}{
					"type":        "string",
					"description": "The code to analyze for security issues",
				},
			},
			"required": []string{"code"},
		},
		Execute: func(input json.RawMessage) (string, error) {
			var in analyzeInput
			if err := json.Unmarshal(input, &in); err != nil {
				return "", fmt.Errorf("invalid input: %w", err)
			}
			if in.Code == "" {
				return "", fmt.Errorf("code field is required")
			}

			findings := sa.Analyze(in.Code)
			fullTextFindings := sa.AnalyzeFullText(in.Code)
			all := analyzer.MergeFindings(findings, fullTextFindings)
			summary := analyzer.AggregateFindings(all)

			result, err := json.Marshal(summary)
			if err != nil {
				return "", fmt.Errorf("failed to marshal results: %w", err)
			}
			return string(result), nil
		},
	}
}

func (r *ToolRegistry) registerBugsTool() {
	ba := analyzer.NewBugAnalyzer()
	r.tools["analyze_bugs"] = &Tool{
		Name:        "analyze_bugs",
		Description: "Analyze code for common bug patterns including null dereferences, race conditions, resource leaks, unchecked errors, and more.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"code": map[string]interface{}{
					"type":        "string",
					"description": "The code to analyze for bugs",
				},
			},
			"required": []string{"code"},
		},
		Execute: func(input json.RawMessage) (string, error) {
			var in analyzeInput
			if err := json.Unmarshal(input, &in); err != nil {
				return "", fmt.Errorf("invalid input: %w", err)
			}
			if in.Code == "" {
				return "", fmt.Errorf("code field is required")
			}

			findings := ba.Analyze(in.Code)
			summary := analyzer.AggregateFindings(findings)

			result, err := json.Marshal(summary)
			if err != nil {
				return "", fmt.Errorf("failed to marshal results: %w", err)
			}
			return string(result), nil
		},
	}
}

func (r *ToolRegistry) registerStyleTool() {
	sa := analyzer.NewStyleAnalyzer()
	r.tools["analyze_style"] = &Tool{
		Name:        "analyze_style",
		Description: "Analyze code for style issues, naming conventions, code structure, and complexity.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"code": map[string]interface{}{
					"type":        "string",
					"description": "The code to analyze for style issues",
				},
			},
			"required": []string{"code"},
		},
		Execute: func(input json.RawMessage) (string, error) {
			var in analyzeInput
			if err := json.Unmarshal(input, &in); err != nil {
				return "", fmt.Errorf("invalid input: %w", err)
			}
			if in.Code == "" {
				return "", fmt.Errorf("code field is required")
			}

			findings := sa.Analyze(in.Code)
			summary := analyzer.AggregateFindings(findings)

			result, err := json.Marshal(summary)
			if err != nil {
				return "", fmt.Errorf("failed to marshal results: %w", err)
			}
			return string(result), nil
		},
	}
}

func (r *ToolRegistry) registerSearchPatternsTool() {
	r.tools["search_patterns"] = &Tool{
		Name:        "search_patterns",
		Description: "Search for specific regex patterns in code. Returns matching lines with line numbers.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"code": map[string]interface{}{
					"type":        "string",
					"description": "The code to search in",
				},
				"pattern": map[string]interface{}{
					"type":        "string",
					"description": "The regex pattern to search for",
				},
			},
			"required": []string{"code", "pattern"},
		},
		Execute: func(input json.RawMessage) (string, error) {
			var in searchInput
			if err := json.Unmarshal(input, &in); err != nil {
				return "", fmt.Errorf("invalid input: %w", err)
			}
			if in.Code == "" || in.Pattern == "" {
				return "", fmt.Errorf("code and pattern fields are required")
			}

			re, err := regexp.Compile(in.Pattern)
			if err != nil {
				return "", fmt.Errorf("invalid regex pattern: %w", err)
			}

			type match struct {
				Line    int    `json:"line"`
				Content string `json:"content"`
			}

			var matches []match
			lines := splitLines(in.Code)
			for i, line := range lines {
				if re.MatchString(line) {
					matches = append(matches, match{
						Line:    i + 1,
						Content: line,
					})
				}
			}

			if matches == nil {
				matches = []match{}
			}

			result, err := json.Marshal(map[string]interface{}{
				"pattern":     in.Pattern,
				"match_count": len(matches),
				"matches":     matches,
			})
			if err != nil {
				return "", fmt.Errorf("failed to marshal results: %w", err)
			}
			return string(result), nil
		},
	}
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
