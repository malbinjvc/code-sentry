package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/malbinjvc/code-sentry/internal/agent"
	"github.com/malbinjvc/code-sentry/internal/app"
	"github.com/malbinjvc/code-sentry/internal/client"
	"github.com/malbinjvc/code-sentry/internal/store"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize Claude client
	var claudeClient client.Client
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey != "" {
		claudeClient = client.NewHTTPClientWithKey(apiKey)
		log.Println("Claude API client initialized with API key")
	} else {
		log.Println("WARNING: ANTHROPIC_API_KEY not set - agent review endpoints will fail")
		log.Println("Direct analysis endpoints (/analyze/security, /analyze/bugs) will still work")
		claudeClient = &noopClient{}
	}

	// Initialize components
	registry := agent.NewToolRegistry()
	reviewAgent := agent.NewAgent(claudeClient, registry)
	reviewStore := store.NewMemoryStore()

	// Create app
	application := app.New(reviewAgent, reviewStore, registry)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("CodeSentry starting on %s", addr)
	if err := http.ListenAndServe(addr, application.Handler()); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// noopClient is a fallback client when no API key is configured.
type noopClient struct{}

func (c *noopClient) SendMessage(_ client.Request) (*client.Response, error) {
	return nil, fmt.Errorf("ANTHROPIC_API_KEY is not configured - cannot use agent review")
}
