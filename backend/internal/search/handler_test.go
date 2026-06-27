package search

import "testing"

func TestSearchHandlerConfig(t *testing.T) {
	h := Handler{AIWorkerURL: "http://ai-worker:8000"}
	if h.AIWorkerURL == "" {
		t.Fatal("AI worker URL is required")
	}
}
