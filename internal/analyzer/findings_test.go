package analyzer

import (
	"testing"
)

func TestSeverityRank(t *testing.T) {
	tests := []struct {
		severity Severity
		expected int
	}{
		{SeverityCritical, 0},
		{SeverityHigh, 1},
		{SeverityMedium, 2},
		{SeverityLow, 3},
		{Severity("unknown"), 4},
	}

	for _, tt := range tests {
		t.Run(string(tt.severity), func(t *testing.T) {
			got := SeverityRank(tt.severity)
			if got != tt.expected {
				t.Errorf("SeverityRank(%s) = %d, want %d", tt.severity, got, tt.expected)
			}
		})
	}
}

func TestFindingKey(t *testing.T) {
	f := Finding{
		Severity: SeverityHigh,
		Category: CategorySecurity,
		Message:  "test issue",
		Line:     10,
	}

	key := f.Key()
	if key != "security:high:10:test issue" {
		t.Errorf("unexpected key: %s", key)
	}
}

func TestFindingString(t *testing.T) {
	f := Finding{
		Severity:   SeverityCritical,
		Category:   CategorySecurity,
		Message:    "SQL injection found",
		Line:       5,
		Suggestion: "Use parameterized queries",
	}

	s := f.String()
	if s == "" {
		t.Error("String() returned empty")
	}
	if !contains(s, "CRITICAL") {
		t.Errorf("expected CRITICAL in: %s", s)
	}
	if !contains(s, "line 5") {
		t.Errorf("expected line number in: %s", s)
	}
	if !contains(s, "Suggestion") {
		t.Errorf("expected suggestion in: %s", s)
	}
}

func TestFindingStringNoLineNoSuggestion(t *testing.T) {
	f := Finding{
		Severity: SeverityLow,
		Category: CategoryStyle,
		Message:  "style issue",
	}

	s := f.String()
	if contains(s, "line") {
		t.Errorf("should not contain line reference: %s", s)
	}
	if contains(s, "Suggestion") {
		t.Errorf("should not contain suggestion: %s", s)
	}
}

func TestAggregateFindings(t *testing.T) {
	findings := []Finding{
		{Severity: SeverityHigh, Category: CategorySecurity, Message: "issue A", Line: 1},
		{Severity: SeverityCritical, Category: CategorySecurity, Message: "issue B", Line: 2},
		{Severity: SeverityLow, Category: CategoryStyle, Message: "issue C", Line: 3},
		{Severity: SeverityHigh, Category: CategorySecurity, Message: "issue A", Line: 1}, // duplicate
		{Severity: SeverityMedium, Category: CategoryBug, Message: "issue D", Line: 4},
	}

	summary := AggregateFindings(findings)

	if summary.TotalCount != 4 {
		t.Errorf("expected 4 unique findings, got %d", summary.TotalCount)
	}
	if summary.CriticalCount != 1 {
		t.Errorf("expected 1 critical, got %d", summary.CriticalCount)
	}
	if summary.HighCount != 1 {
		t.Errorf("expected 1 high, got %d", summary.HighCount)
	}
	if summary.MediumCount != 1 {
		t.Errorf("expected 1 medium, got %d", summary.MediumCount)
	}
	if summary.LowCount != 1 {
		t.Errorf("expected 1 low, got %d", summary.LowCount)
	}

	// Verify sorted by severity (critical first)
	if summary.Findings[0].Severity != SeverityCritical {
		t.Errorf("expected first finding to be critical, got %s", summary.Findings[0].Severity)
	}
}

func TestAggregateFindingsEmpty(t *testing.T) {
	summary := AggregateFindings(nil)
	if summary.TotalCount != 0 {
		t.Errorf("expected 0 findings, got %d", summary.TotalCount)
	}
	if summary.Findings == nil {
		t.Error("Findings should not be nil (should be empty slice)")
	}
}

func TestAggregateFindingsSortByLine(t *testing.T) {
	findings := []Finding{
		{Severity: SeverityHigh, Category: CategoryBug, Message: "issue A", Line: 20},
		{Severity: SeverityHigh, Category: CategoryBug, Message: "issue B", Line: 5},
	}

	summary := AggregateFindings(findings)
	if summary.Findings[0].Line != 5 {
		t.Errorf("expected line 5 first, got %d", summary.Findings[0].Line)
	}
}

func TestMergeFindings(t *testing.T) {
	g1 := []Finding{
		{Message: "a"},
		{Message: "b"},
	}
	g2 := []Finding{
		{Message: "c"},
	}
	g3 := []Finding{
		{Message: "d"},
		{Message: "e"},
	}

	merged := MergeFindings(g1, g2, g3)
	if len(merged) != 5 {
		t.Errorf("expected 5 merged findings, got %d", len(merged))
	}
}

func TestMergeFindingsEmpty(t *testing.T) {
	merged := MergeFindings()
	if len(merged) != 0 {
		t.Errorf("expected 0 merged findings, got %d", len(merged))
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
