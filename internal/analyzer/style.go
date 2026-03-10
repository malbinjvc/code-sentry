package analyzer

import (
	"regexp"
	"strings"
)

var (
	longLineThreshold = 120
	snakeCaseFunc     = regexp.MustCompile(`^func\s+\w*_\w+`)
	todoComment       = regexp.MustCompile(`(?i)//\s*(TODO|FIXME|HACK|XXX|BUG)`)
	deepNesting       = regexp.MustCompile(`^\t{5,}|^ {20,}`)
	magicNumber       = regexp.MustCompile(`(?:==|!=|<|>|<=|>=|\+|-|\*|/)\s*\d{2,}`)
)

// StyleAnalyzer checks code for style and convention issues.
type StyleAnalyzer struct{}

// NewStyleAnalyzer creates a new StyleAnalyzer.
func NewStyleAnalyzer() *StyleAnalyzer {
	return &StyleAnalyzer{}
}

// Analyze checks the given code for style issues.
func (sa *StyleAnalyzer) Analyze(code string) []Finding {
	var findings []Finding
	lines := strings.Split(code, "\n")

	for i, line := range lines {
		lineNum := i + 1

		// Long lines
		if len(line) > longLineThreshold {
			findings = append(findings, Finding{
				Severity:   SeverityLow,
				Category:   CategoryStyle,
				Message:    "Line exceeds 120 characters",
				Line:       lineNum,
				Suggestion: "Break long lines for better readability",
			})
		}

		// Snake case function names (Go convention is camelCase)
		if snakeCaseFunc.MatchString(line) {
			findings = append(findings, Finding{
				Severity:   SeverityLow,
				Category:   CategoryStyle,
				Message:    "Function name uses snake_case instead of camelCase",
				Line:       lineNum,
				Suggestion: "Use camelCase for function names per Go naming conventions",
			})
		}

		// TODO/FIXME comments
		if todoComment.MatchString(line) {
			findings = append(findings, Finding{
				Severity:   SeverityLow,
				Category:   CategoryStyle,
				Message:    "TODO/FIXME comment found - track in issue tracker",
				Line:       lineNum,
				Suggestion: "Create an issue to track this TODO and reference it in the comment",
			})
		}

		// Deep nesting
		if deepNesting.MatchString(line) && strings.TrimSpace(line) != "" && !strings.HasPrefix(strings.TrimSpace(line), "//") {
			findings = append(findings, Finding{
				Severity:   SeverityLow,
				Category:   CategoryStyle,
				Message:    "Deeply nested code detected",
				Line:       lineNum,
				Suggestion: "Extract deeply nested code into separate functions for readability",
			})
		}

		// Magic numbers in comparisons
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "//") && !strings.HasPrefix(trimmed, "const") {
			if magicNumber.MatchString(line) {
				findings = append(findings, Finding{
					Severity:   SeverityLow,
					Category:   CategoryStyle,
					Message:    "Magic number detected in expression",
					Line:       lineNum,
					Suggestion: "Extract magic numbers into named constants for clarity",
				})
			}
		}
	}

	// Check overall file length
	if len(lines) > 500 {
		findings = append(findings, Finding{
			Severity:   SeverityLow,
			Category:   CategoryStyle,
			Message:    "File exceeds 500 lines",
			Suggestion: "Consider splitting large files into smaller, focused packages",
		})
	}

	// Check for package-level documentation
	if len(lines) > 0 && !strings.HasPrefix(strings.TrimSpace(lines[0]), "// Package") && !strings.HasPrefix(strings.TrimSpace(lines[0]), "/*") {
		findings = append(findings, Finding{
			Severity:   SeverityLow,
			Category:   CategoryStyle,
			Message:    "Missing package documentation comment",
			Line:       1,
			Suggestion: "Add a package-level comment starting with '// Package <name> ...'",
		})
	}

	return findings
}
