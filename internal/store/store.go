package store

import (
	"fmt"
	"sync"
	"time"

	"github.com/malbinjvc/code-sentry/internal/analyzer"
)

// ReviewStatus represents the status of a review.
type ReviewStatus string

const (
	StatusPending   ReviewStatus = "pending"
	StatusCompleted ReviewStatus = "completed"
	StatusFailed    ReviewStatus = "failed"
)

// Review represents a stored code review.
type Review struct {
	ID        string                 `json:"id"`
	Code      string                 `json:"code,omitempty"`
	Diff      string                 `json:"diff,omitempty"`
	Language  string                 `json:"language"`
	Context   string                 `json:"context,omitempty"`
	Status    ReviewStatus           `json:"status"`
	Summary   *analyzer.ReviewSummary `json:"summary,omitempty"`
	Error     string                 `json:"error,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// Stats holds review statistics.
type Stats struct {
	TotalReviews     int            `json:"total_reviews"`
	CompletedReviews int            `json:"completed_reviews"`
	FailedReviews    int            `json:"failed_reviews"`
	PendingReviews   int            `json:"pending_reviews"`
	TotalFindings    int            `json:"total_findings"`
	BySeverity       map[string]int `json:"by_severity"`
	ByCategory       map[string]int `json:"by_category"`
}

// Store defines the interface for review storage.
type Store interface {
	Create(review Review) error
	Get(id string) (*Review, error)
	List() []Review
	Update(review Review) error
	GetStats() Stats
}

// MemoryStore is an in-memory implementation of Store.
type MemoryStore struct {
	mu      sync.RWMutex
	reviews map[string]Review
	order   []string
}

// NewMemoryStore creates a new in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		reviews: make(map[string]Review),
		order:   make([]string, 0),
	}
}

// Create adds a new review to the store.
func (s *MemoryStore) Create(review Review) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.reviews[review.ID]; exists {
		return fmt.Errorf("review with ID %s already exists", review.ID)
	}

	s.reviews[review.ID] = review
	s.order = append(s.order, review.ID)
	return nil
}

// Get retrieves a review by ID.
func (s *MemoryStore) Get(id string) (*Review, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	review, exists := s.reviews[id]
	if !exists {
		return nil, fmt.Errorf("review with ID %s not found", id)
	}

	return &review, nil
}

// List returns all reviews in creation order.
func (s *MemoryStore) List() []Review {
	s.mu.RLock()
	defer s.mu.RUnlock()

	reviews := make([]Review, 0, len(s.order))
	for _, id := range s.order {
		r := s.reviews[id]
		// Don't include full code in list view
		listReview := Review{
			ID:        r.ID,
			Language:  r.Language,
			Context:   r.Context,
			Status:    r.Status,
			Summary:   r.Summary,
			Error:     r.Error,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
		}
		reviews = append(reviews, listReview)
	}

	return reviews
}

// Update updates an existing review.
func (s *MemoryStore) Update(review Review) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.reviews[review.ID]; !exists {
		return fmt.Errorf("review with ID %s not found", review.ID)
	}

	review.UpdatedAt = time.Now()
	s.reviews[review.ID] = review
	return nil
}

// GetStats returns aggregate statistics.
func (s *MemoryStore) GetStats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := Stats{
		TotalReviews: len(s.reviews),
		BySeverity:   make(map[string]int),
		ByCategory:   make(map[string]int),
	}

	for _, r := range s.reviews {
		switch r.Status {
		case StatusCompleted:
			stats.CompletedReviews++
		case StatusFailed:
			stats.FailedReviews++
		case StatusPending:
			stats.PendingReviews++
		}

		if r.Summary != nil {
			stats.TotalFindings += r.Summary.TotalCount
			stats.BySeverity["critical"] += r.Summary.CriticalCount
			stats.BySeverity["high"] += r.Summary.HighCount
			stats.BySeverity["medium"] += r.Summary.MediumCount
			stats.BySeverity["low"] += r.Summary.LowCount

			for _, f := range r.Summary.Findings {
				stats.ByCategory[string(f.Category)]++
			}
		}
	}

	return stats
}
