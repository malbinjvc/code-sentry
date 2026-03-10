package analyzer

import (
	"regexp"
	"strings"
)

// bugPattern represents a regex-based bug pattern check.
type bugPattern struct {
	Name       string
	Pattern    *regexp.Regexp
	Severity   Severity
	Message    string
	Suggestion string
}

var bugPatterns = []bugPattern{
	{
		Name:       "unchecked_error",
		Pattern:    regexp.MustCompile(`\w+,\s*_\s*:?=\s*\w+.*\(`),
		Severity:   SeverityMedium,
		Message:    "Error return value is discarded",
		Suggestion: "Always check error return values to handle failures gracefully",
	},
	{
		Name:       "nil_deref_no_check",
		Pattern:    regexp.MustCompile(`(\w+)\s*:?=\s*\w+\.\w+\([^)]*\)\s*$`),
		Severity:   SeverityLow,
		Message:    "Potential nil pointer dereference - return value used without nil check",
		Suggestion: "Check for nil before dereferencing pointers returned from functions",
	},
	{
		Name:       "defer_in_loop",
		Pattern:    regexp.MustCompile(`^\s*defer\s+`),
		Severity:   SeverityMedium,
		Message:    "Defer statement detected - verify not inside a loop (resource leak risk)",
		Suggestion: "Avoid defer inside loops; close resources explicitly in each iteration",
	},
	{
		Name:       "goroutine_no_sync",
		Pattern:    regexp.MustCompile(`go\s+func\s*\(`),
		Severity:   SeverityMedium,
		Message:    "Goroutine launched - check for proper synchronization",
		Suggestion: "Use sync.WaitGroup, channels, or sync.Mutex to synchronize goroutine access to shared state",
	},
	{
		Name:       "race_condition_global",
		Pattern:    regexp.MustCompile(`(?:var\s+\w+\s+(?:map|slice|\[\]))`),
		Severity:   SeverityMedium,
		Message:    "Global mutable state detected - potential race condition",
		Suggestion: "Protect shared state with sync.Mutex or sync.RWMutex, or use channels",
	},
	{
		Name:       "resource_leak_file",
		Pattern:    regexp.MustCompile(`os\.Open\w*\s*\(`),
		Severity:   SeverityLow,
		Message:    "File opened - ensure it is closed properly",
		Suggestion: "Use defer file.Close() immediately after opening, or close in a finally block",
	},
	{
		Name:       "resource_leak_resp",
		Pattern:    regexp.MustCompile(`http\.\w+\s*\(`),
		Severity:   SeverityLow,
		Message:    "HTTP request made - ensure response body is closed",
		Suggestion: "Always defer resp.Body.Close() after checking error",
	},
	{
		Name:       "integer_overflow",
		Pattern:    regexp.MustCompile(`int(8|16|32)\s*\(`),
		Severity:   SeverityMedium,
		Message:    "Potential integer overflow - narrowing conversion detected",
		Suggestion: "Check value bounds before narrowing integer conversions",
	},
	{
		Name:       "empty_error_handling",
		Pattern:    regexp.MustCompile(`if\s+err\s*!=\s*nil\s*\{\s*\}`),
		Severity:   SeverityHigh,
		Message:    "Empty error handling block - error is silently ignored",
		Suggestion: "Log or return the error instead of silently discarding it",
	},
	{
		Name:       "panic_in_library",
		Pattern:    regexp.MustCompile(`panic\s*\(`),
		Severity:   SeverityMedium,
		Message:    "Use of panic() detected",
		Suggestion: "Return errors instead of panicking; panic should only be used for truly unrecoverable situations",
	},
}

// BugAnalyzer checks code for common bug patterns.
type BugAnalyzer struct{}

// NewBugAnalyzer creates a new BugAnalyzer.
func NewBugAnalyzer() *BugAnalyzer {
	return &BugAnalyzer{}
}

// Analyze checks the given code for bug patterns.
func (ba *BugAnalyzer) Analyze(code string) []Finding {
	var findings []Finding
	lines := strings.Split(code, "\n")

	// Track context for multi-line analysis
	inLoop := false
	braceDepth := 0
	loopBraceDepth := 0

	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		// Skip comments
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
			continue
		}

		// Track loop context
		if strings.HasPrefix(trimmed, "for ") || trimmed == "for {" {
			inLoop = true
			loopBraceDepth = braceDepth
		}

		braceDepth += strings.Count(line, "{") - strings.Count(line, "}")

		if inLoop && braceDepth <= loopBraceDepth {
			inLoop = false
		}

		for _, bp := range bugPatterns {
			if bp.Pattern.MatchString(line) {
				// Special case: defer in loop is more severe
				if bp.Name == "defer_in_loop" && inLoop {
					findings = append(findings, Finding{
						Severity:   SeverityHigh,
						Category:   CategoryBug,
						Message:    "Defer inside loop - resources won't be released until function returns",
						Line:       lineNum,
						Suggestion: bp.Suggestion,
					})
				} else if bp.Name != "defer_in_loop" || inLoop {
					// Only report defer_in_loop when actually in a loop
					if bp.Name != "defer_in_loop" {
						findings = append(findings, Finding{
							Severity:   bp.Severity,
							Category:   CategoryBug,
							Message:    bp.Message,
							Line:       lineNum,
							Suggestion: bp.Suggestion,
						})
					}
				}
			}
		}
	}

	return findings
}
