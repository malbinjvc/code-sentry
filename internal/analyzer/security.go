package analyzer

import (
	"regexp"
	"strings"
)

// securityPattern represents a regex-based security check.
type securityPattern struct {
	Name       string
	Pattern    *regexp.Regexp
	Severity   Severity
	Message    string
	Suggestion string
}

var securityPatterns = []securityPattern{
	{
		Name:       "hardcoded_password",
		Pattern:    regexp.MustCompile(`(?i)(password|passwd|pwd)\s*[:=]\s*["'][\w!@#$%^&*]{3,}["']`),
		Severity:   SeverityCritical,
		Message:    "Hardcoded password detected",
		Suggestion: "Use environment variables or a secrets manager instead of hardcoding credentials",
	},
	{
		Name:       "hardcoded_api_key",
		Pattern:    regexp.MustCompile(`(?i)(api[_-]?key|apikey|secret[_-]?key)\s*[:=]\s*["'][\w\-]{8,}["']`),
		Severity:   SeverityCritical,
		Message:    "Hardcoded API key or secret detected",
		Suggestion: "Store API keys in environment variables or a vault service",
	},
	{
		Name:       "hardcoded_token",
		Pattern:    regexp.MustCompile(`(?i)(token|bearer)\s*[:=]\s*["'][\w\-.]{10,}["']`),
		Severity:   SeverityCritical,
		Message:    "Hardcoded token detected",
		Suggestion: "Use environment variables or secure token storage",
	},
	{
		Name:       "sql_injection",
		Pattern:    regexp.MustCompile(`(?i)(fmt\.Sprintf|"[^"]*\+[^"]*"|` + "`[^`]*\\+[^`]*`" + `)\s*.*(?:SELECT|INSERT|UPDATE|DELETE|DROP|ALTER|CREATE|EXEC)`),
		Severity:   SeverityCritical,
		Message:    "Potential SQL injection vulnerability - string concatenation in query",
		Suggestion: "Use parameterized queries or prepared statements instead of string concatenation",
	},
	{
		Name:       "sql_string_concat",
		Pattern:    regexp.MustCompile(`(?i)(?:SELECT|INSERT|UPDATE|DELETE|DROP)\s.*["']\s*\+`),
		Severity:   SeverityHigh,
		Message:    "Potential SQL injection - string concatenation in SQL statement",
		Suggestion: "Use parameterized queries with placeholders ($1, ?) instead",
	},
	{
		Name:       "command_injection",
		Pattern:    regexp.MustCompile(`exec\.Command\s*\([^)]*\+`),
		Severity:   SeverityCritical,
		Message:    "Potential command injection - user input in exec.Command",
		Suggestion: "Validate and sanitize all inputs before passing to exec.Command",
	},
	{
		Name:       "command_injection_shell",
		Pattern:    regexp.MustCompile(`exec\.Command\s*\(\s*["'](?:sh|bash|cmd)["']`),
		Severity:   SeverityHigh,
		Message:    "Shell execution detected - potential command injection vector",
		Suggestion: "Avoid invoking shell interpreters; call programs directly",
	},
	{
		Name:       "path_traversal",
		Pattern:    regexp.MustCompile(`(?:os\.Open|os\.ReadFile|ioutil\.ReadFile|os\.Create|filepath\.Join)\s*\([^)]*\+`),
		Severity:   SeverityHigh,
		Message:    "Potential path traversal - unsanitized input in file operation",
		Suggestion: "Use filepath.Clean and validate paths against a base directory",
	},
	{
		Name:       "xss_unescaped",
		Pattern:    regexp.MustCompile(`template\.HTML\s*\(`),
		Severity:   SeverityHigh,
		Message:    "Unescaped HTML output - potential XSS vulnerability",
		Suggestion: "Use template auto-escaping instead of template.HTML()",
	},
	{
		Name:       "weak_crypto_md5",
		Pattern:    regexp.MustCompile(`(?:md5\.New|md5\.Sum|crypto/md5)`),
		Severity:   SeverityMedium,
		Message:    "Use of MD5 detected - weak hash algorithm",
		Suggestion: "Use SHA-256 or stronger hashing for security purposes; use bcrypt/scrypt for passwords",
	},
	{
		Name:       "weak_crypto_sha1",
		Pattern:    regexp.MustCompile(`(?:sha1\.New|sha1\.Sum|crypto/sha1)`),
		Severity:   SeverityMedium,
		Message:    "Use of SHA1 detected - weak hash algorithm",
		Suggestion: "Use SHA-256 or stronger hashing for security purposes",
	},
	{
		Name:       "insecure_tls",
		Pattern:    regexp.MustCompile(`InsecureSkipVerify\s*:\s*true`),
		Severity:   SeverityHigh,
		Message:    "TLS verification disabled - insecure configuration",
		Suggestion: "Enable TLS certificate verification in production",
	},
	{
		Name:       "insecure_random",
		Pattern:    regexp.MustCompile(`math/rand`),
		Severity:   SeverityMedium,
		Message:    "Use of math/rand for potentially security-sensitive operation",
		Suggestion: "Use crypto/rand for security-sensitive random number generation",
	},
	{
		Name:       "cors_wildcard",
		Pattern:    regexp.MustCompile(`(?i)Access-Control-Allow-Origin.*\*`),
		Severity:   SeverityMedium,
		Message:    "CORS wildcard origin detected",
		Suggestion: "Restrict CORS to specific trusted origins",
	},
}

// SecurityAnalyzer checks code for security vulnerabilities.
type SecurityAnalyzer struct{}

// NewSecurityAnalyzer creates a new SecurityAnalyzer.
func NewSecurityAnalyzer() *SecurityAnalyzer {
	return &SecurityAnalyzer{}
}

// Analyze checks the given code for security vulnerabilities.
func (sa *SecurityAnalyzer) Analyze(code string) []Finding {
	var findings []Finding
	lines := strings.Split(code, "\n")

	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		// Skip comments
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
			continue
		}

		for _, sp := range securityPatterns {
			if sp.Pattern.MatchString(line) {
				findings = append(findings, Finding{
					Severity:   sp.Severity,
					Category:   CategorySecurity,
					Message:    sp.Message,
					Line:       lineNum,
					Suggestion: sp.Suggestion,
				})
			}
		}
	}

	return findings
}

// AnalyzeFullText runs security patterns against the full code text
// for multi-line patterns.
func (sa *SecurityAnalyzer) AnalyzeFullText(code string) []Finding {
	var findings []Finding

	// Check for common dangerous patterns in the full text
	if strings.Contains(code, "PRIVATE KEY") {
		findings = append(findings, Finding{
			Severity:   SeverityCritical,
			Category:   CategorySecurity,
			Message:    "Private key found in source code",
			Suggestion: "Never commit private keys to source code; use environment variables or key management services",
		})
	}

	return findings
}
