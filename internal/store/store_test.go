package store

import (
	"testing"
	"time"

	"github.com/malbinjvc/code-sentry/internal/analyzer"
)

func TestMemoryStoreCreate(t *testing.T) {
	s := NewMemoryStore()
	review := Review{
		ID:        "test-1",
		Code:      "fmt.Println()",
		Language:  "go",
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}

	err := s.Create(review)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Duplicate should fail
	err = s.Create(review)
	if err == nil {
		t.Error("expected error on duplicate create")
	}
}

func TestMemoryStoreGet(t *testing.T) {
	s := NewMemoryStore()
	review := Review{
		ID:       "test-1",
		Code:     "code here",
		Language: "go",
		Status:   StatusPending,
	}
	s.Create(review)

	got, err := s.Get("test-1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.ID != "test-1" {
		t.Errorf("expected ID test-1, got %s", got.ID)
	}
	if got.Code != "code here" {
		t.Errorf("expected code 'code here', got %s", got.Code)
	}
}

func TestMemoryStoreGetNotFound(t *testing.T) {
	s := NewMemoryStore()
	_, err := s.Get("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent review")
	}
}

func TestMemoryStoreList(t *testing.T) {
	s := NewMemoryStore()

	for i := 0; i < 3; i++ {
		s.Create(Review{
			ID:       "test-" + string(rune('a'+i)),
			Language: "go",
			Status:   StatusCompleted,
		})
	}

	reviews := s.List()
	if len(reviews) != 3 {
		t.Errorf("expected 3 reviews, got %d", len(reviews))
	}

	// List should not include code
	for _, r := range reviews {
		if r.Code != "" {
			t.Error("list should not include code field")
		}
	}
}

func TestMemoryStoreListEmpty(t *testing.T) {
	s := NewMemoryStore()
	reviews := s.List()
	if len(reviews) != 0 {
		t.Errorf("expected 0 reviews, got %d", len(reviews))
	}
}

func TestMemoryStoreUpdate(t *testing.T) {
	s := NewMemoryStore()
	review := Review{
		ID:     "test-1",
		Status: StatusPending,
	}
	s.Create(review)

	review.Status = StatusCompleted
	summary := &analyzer.ReviewSummary{TotalCount: 5}
	review.Summary = summary

	err := s.Update(review)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	got, _ := s.Get("test-1")
	if got.Status != StatusCompleted {
		t.Errorf("expected completed, got %s", got.Status)
	}
	if got.Summary.TotalCount != 5 {
		t.Errorf("expected 5 findings, got %d", got.Summary.TotalCount)
	}
}

func TestMemoryStoreUpdateNotFound(t *testing.T) {
	s := NewMemoryStore()
	err := s.Update(Review{ID: "nonexistent"})
	if err == nil {
		t.Error("expected error for nonexistent review update")
	}
}

func TestMemoryStoreGetStats(t *testing.T) {
	s := NewMemoryStore()

	s.Create(Review{ID: "r1", Status: StatusCompleted, Summary: &analyzer.ReviewSummary{
		TotalCount:    3,
		CriticalCount: 1,
		HighCount:     1,
		MediumCount:   1,
		Findings: []analyzer.Finding{
			{Category: analyzer.CategorySecurity},
			{Category: analyzer.CategoryBug},
			{Category: analyzer.CategoryStyle},
		},
	}})
	s.Create(Review{ID: "r2", Status: StatusFailed})
	s.Create(Review{ID: "r3", Status: StatusPending})

	stats := s.GetStats()
	if stats.TotalReviews != 3 {
		t.Errorf("expected 3 total, got %d", stats.TotalReviews)
	}
	if stats.CompletedReviews != 1 {
		t.Errorf("expected 1 completed, got %d", stats.CompletedReviews)
	}
	if stats.FailedReviews != 1 {
		t.Errorf("expected 1 failed, got %d", stats.FailedReviews)
	}
	if stats.PendingReviews != 1 {
		t.Errorf("expected 1 pending, got %d", stats.PendingReviews)
	}
	if stats.TotalFindings != 3 {
		t.Errorf("expected 3 findings, got %d", stats.TotalFindings)
	}
	if stats.BySeverity["critical"] != 1 {
		t.Errorf("expected 1 critical, got %d", stats.BySeverity["critical"])
	}
	if stats.ByCategory["security"] != 1 {
		t.Errorf("expected 1 security, got %d", stats.ByCategory["security"])
	}
}

func TestMemoryStoreGetStatsEmpty(t *testing.T) {
	s := NewMemoryStore()
	stats := s.GetStats()
	if stats.TotalReviews != 0 {
		t.Errorf("expected 0 total reviews, got %d", stats.TotalReviews)
	}
}
