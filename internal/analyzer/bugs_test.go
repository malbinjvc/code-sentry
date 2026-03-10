package analyzer

import (
	"testing"
)

func TestBugAnalyzerUncheckedError(t *testing.T) {
	code := `package main
result, _ := doSomething()
`
	ba := NewBugAnalyzer()
	findings := ba.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Category == CategoryBug && f.Message == "Error return value is discarded" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect unchecked error")
	}
}

func TestBugAnalyzerPanicUsage(t *testing.T) {
	code := `package main
func init() {
	panic("something went wrong")
}
`
	ba := NewBugAnalyzer()
	findings := ba.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Message == "Use of panic() detected" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect panic usage")
	}
}

func TestBugAnalyzerGoroutineSync(t *testing.T) {
	code := `package main
func run() {
	go func() {
		shared = "updated"
	}()
}
`
	ba := NewBugAnalyzer()
	findings := ba.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Message == "Goroutine launched - check for proper synchronization" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect goroutine sync warning")
	}
}

func TestBugAnalyzerFileOpen(t *testing.T) {
	code := `package main
import "os"
f := os.Open("/etc/passwd")
`
	ba := NewBugAnalyzer()
	findings := ba.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Message == "File opened - ensure it is closed properly" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect file open without close check")
	}
}

func TestBugAnalyzerEmptyErrorHandling(t *testing.T) {
	code := `package main
if err != nil {}
`
	ba := NewBugAnalyzer()
	findings := ba.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Severity == SeverityHigh && f.Message == "Empty error handling block - error is silently ignored" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect empty error handling")
	}
}

func TestBugAnalyzerCleanCode(t *testing.T) {
	code := `package main

import "fmt"

func main() {
	fmt.Println("Hello")
}
`
	ba := NewBugAnalyzer()
	findings := ba.Analyze(code)

	if len(findings) != 0 {
		t.Errorf("expected no findings for clean code, got %d: %v", len(findings), findings)
	}
}

func TestBugAnalyzerSkipsComments(t *testing.T) {
	code := `package main
// result, _ := doSomething()
`
	ba := NewBugAnalyzer()
	findings := ba.Analyze(code)

	if len(findings) != 0 {
		t.Errorf("expected no findings for comments, got %d", len(findings))
	}
}

func TestBugAnalyzerIntegerOverflow(t *testing.T) {
	code := `package main
small := int32(bigInt64Value)
`
	ba := NewBugAnalyzer()
	findings := ba.Analyze(code)

	found := false
	for _, f := range findings {
		if f.Message == "Potential integer overflow - narrowing conversion detected" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to detect integer overflow risk")
	}
}
