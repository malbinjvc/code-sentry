package analyzer

import (
	"fmt"
	"sort"
	"strings"
)

// Severity represents the severity level of a finding.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

// SeverityRank returns a numeric rank for sorting (lower = more severe).
func SeverityRank(s Severity) int {
	switch s {
	case SeverityCritical:
		return 0
	case SeverityHigh:
		return 1
	case SeverityMedium:
		return 2
	case SeverityLow:
		return 3
	default:
		return 4
	}
}

// Category represents the category of a finding.
type Category string

const (
	CategorySecurity Category = "security"
	CategoryBug      Category = "bug"
	CategoryStyle    Category = "style"
)

// Finding represents a single code review finding.
type Finding struct {
	Severity   Severity `json:"severity"`
	Category   Category `json:"category"`
	Message    string   `json:"message"`
	Line       int      `json:"line,omitempty"`
	Suggestion string   `json:"suggestion,omitempty"`
}

// Key returns a deduplication key for the finding.
func (f Finding) Key() string {
	return fmt.Sprintf("%s:%s:%d:%s", f.Category, f.Severity, f.Line, f.Message)
}

// String returns a human-readable representation of the finding.
func (f Finding) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[%s][%s] %s", strings.ToUpper(string(f.Severity)), f.Category, f.Message))
	if f.Line > 0 {
		sb.WriteString(fmt.Sprintf(" (line %d)", f.Line))
	}
	if f.Suggestion != "" {
		sb.WriteString(fmt.Sprintf(" - Suggestion: %s", f.Suggestion))
	}
	return sb.String()
}

// ReviewSummary holds aggregated review results.
type ReviewSummary struct {
	Findings      []Finding `json:"findings"`
	TotalCount    int       `json:"total_count"`
	CriticalCount int       `json:"critical_count"`
	HighCount     int       `json:"high_count"`
	MediumCount   int       `json:"medium_count"`
	LowCount      int       `json:"low_count"`
}

// AggregateFindings deduplicates and sorts findings by severity.
func AggregateFindings(findings []Finding) ReviewSummary {
	seen := make(map[string]bool)
	var unique []Finding

	for _, f := range findings {
		key := f.Key()
		if !seen[key] {
			seen[key] = true
			unique = append(unique, f)
		}
	}

	// Sort by severity (critical first), then by line number
	sort.Slice(unique, func(i, j int) bool {
		ri := SeverityRank(unique[i].Severity)
		rj := SeverityRank(unique[j].Severity)
		if ri != rj {
			return ri < rj
		}
		return unique[i].Line < unique[j].Line
	})

	summary := ReviewSummary{
		Findings:   unique,
		TotalCount: len(unique),
	}

	for _, f := range unique {
		switch f.Severity {
		case SeverityCritical:
			summary.CriticalCount++
		case SeverityHigh:
			summary.HighCount++
		case SeverityMedium:
			summary.MediumCount++
		case SeverityLow:
			summary.LowCount++
		}
	}

	if summary.Findings == nil {
		summary.Findings = []Finding{}
	}

	return summary
}

// MergeFindings merges multiple slices of findings into one.
func MergeFindings(groups ...[]Finding) []Finding {
	var all []Finding
	for _, g := range groups {
		all = append(all, g...)
	}
	return all
}
