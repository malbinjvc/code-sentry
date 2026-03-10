package analyzer

import (
	"testing"
)

func TestSecurityAnalyzerHardcodedPassword(t *testing.T) {
	code := `package main
var dbPassword = "supersecret123"
password := "mypassword"
`
	sa := NewSecurityAnalyzer()
	findings := sa.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Severity == SeverityCritical && f.Category == CategorySecurity {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect hardcoded password")
	}
}

func TestSecurityAnalyzerHardcodedAPIKey(t *testing.T) {
	code := `package main
var config = map[string]string{
    api_key = "sk-abc123def456ghi789"
}
`
	sa := NewSecurityAnalyzer()
	findings := sa.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Severity == SeverityCritical {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect hardcoded API key")
	}
}

func TestSecurityAnalyzerSQLInjection(t *testing.T) {
	code := `package main
query := "SELECT * FROM users WHERE id = " + userInput
`
	sa := NewSecurityAnalyzer()
	findings := sa.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Category == CategorySecurity {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect SQL injection pattern")
	}
}

func TestSecurityAnalyzerCommandInjectionShell(t *testing.T) {
	code := `package main
import "os/exec"
cmd := exec.Command("bash", "-c", userInput)
`
	sa := NewSecurityAnalyzer()
	findings := sa.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Category == CategorySecurity {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect command injection via shell")
	}
}

func TestSecurityAnalyzerInsecureTLS(t *testing.T) {
	code := `package main
import "crypto/tls"
config := &tls.Config{InsecureSkipVerify: true}
`
	sa := NewSecurityAnalyzer()
	findings := sa.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Message == "TLS verification disabled - insecure configuration" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect insecure TLS")
	}
}

func TestSecurityAnalyzerWeakCrypto(t *testing.T) {
	code := `package main
import "crypto/md5"
hash := md5.Sum(data)
`
	sa := NewSecurityAnalyzer()
	findings := sa.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Severity == SeverityMedium && f.Category == CategorySecurity {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect weak crypto usage")
	}
}

func TestSecurityAnalyzerCleanCode(t *testing.T) {
	code := `package main

import "fmt"

func main() {
	fmt.Println("Hello, world!")
}
`
	sa := NewSecurityAnalyzer()
	findings := sa.Analyze(code)

	if len(findings) != 0 {
		t.Errorf("expected no findings for clean code, got %d: %v", len(findings), findings)
	}
}

func TestSecurityAnalyzerPrivateKey(t *testing.T) {
	code := `package main
var key = "-----BEGIN PRIVATE KEY-----\nMIIE..."
`
	sa := NewSecurityAnalyzer()
	findings := sa.AnalyzeFullText(code)

	found := false
	for _, f := range findings {
		if f.Severity == SeverityCritical {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect private key in source")
	}
}

func TestSecurityAnalyzerSkipsComments(t *testing.T) {
	code := `package main
// password = "this_is_a_comment"
/* api_key = "also_a_comment" */
`
	sa := NewSecurityAnalyzer()
	findings := sa.Analyze(code)

	if len(findings) != 0 {
		t.Errorf("expected no findings for comments, got %d", len(findings))
	}
}

func TestSecurityAnalyzerCORSWildcard(t *testing.T) {
	code := `package main
w.Header().Set("Access-Control-Allow-Origin", "*")
`
	sa := NewSecurityAnalyzer()
	findings := sa.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Message == "CORS wildcard origin detected" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect CORS wildcard")
	}
}
