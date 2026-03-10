package app

import (
	"net/http"

	"github.com/malbinjvc/code-sentry/internal/agent"
	"github.com/malbinjvc/code-sentry/internal/store"
)

// App holds the application dependencies and sets up routes.
type App struct {
	agent    *agent.Agent
	store    store.Store
	registry *agent.ToolRegistry
	mux      *http.ServeMux
}

// New creates a new App with the given dependencies.
func New(ag *agent.Agent, st store.Store, registry *agent.ToolRegistry) *App {
	a := &App{
		agent:    ag,
		store:    st,
		registry: registry,
		mux:      http.NewServeMux(),
	}
	a.setupRoutes()
	return a
}

// setupRoutes registers all HTTP routes.
func (a *App) setupRoutes() {
	a.mux.HandleFunc("/health", a.handleHealth)
	a.mux.HandleFunc("/review", a.handleReviewCode)
	a.mux.HandleFunc("/review/diff", a.handleReviewDiff)
	a.mux.HandleFunc("/reviews", a.handleReviews)
	a.mux.HandleFunc("/reviews/", a.handleGetReview)
	a.mux.HandleFunc("/analyze/security", a.handleAnalyzeSecurity)
	a.mux.HandleFunc("/analyze/bugs", a.handleAnalyzeBugs)
	a.mux.HandleFunc("/tools", a.handleListTools)
	a.mux.HandleFunc("/stats", a.handleStats)
}

// handleReviews routes to list reviews (only GET /reviews without trailing path).
func (a *App) handleReviews(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/reviews" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	a.handleListReviews(w, r)
}

// Handler returns the HTTP handler with middleware applied.
func (a *App) Handler() http.Handler {
	return Chain(a.mux, SecurityHeaders, Logger)
}
