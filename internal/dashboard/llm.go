package dashboard

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Note is one Markdown note fed to the rebuild prompt.
type Note struct {
	Path    string
	Content string
}

// IndexSet is the four index files the LLM emits per rebuild.
type IndexSet struct {
	Clients     string
	Consultants string
	Calendar    string
	WorkLogs    string
	TokensUsed  int
}

// LLMClient is implemented by both the real Anthropic HTTP client and the
// deterministic mock used in tests / when ANTHROPIC_API_KEY is unset.
type LLMClient interface {
	RebuildIndexes(ctx context.Context, notes []Note) (IndexSet, error)
}

// NewLLMClient picks the Anthropic client if ANTHROPIC_API_KEY is set,
// otherwise returns the deterministic MockLLMClient so the dashboard still
// works end-to-end in development.
func NewLLMClient() LLMClient {
	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		model := os.Getenv("DASHBOARD_MODEL")
		if model == "" {
			model = "claude-sonnet-4-6"
		}
		return &AnthropicClient{APIKey: key, Model: model, HTTP: &http.Client{Timeout: 120 * time.Second}}
	}
	return &MockLLMClient{}
}

// ---- Anthropic HTTP client ----

type AnthropicClient struct {
	APIKey string
	Model  string
	HTTP   *http.Client
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system"`
	Messages  []anthropicMessage `json:"messages"`
}

type anthropicResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

func (c *AnthropicClient) RebuildIndexes(ctx context.Context, notes []Note) (IndexSet, error) {
	userMsg := buildUserMessage(notes)
	reqBody := anthropicRequest{
		Model:     c.Model,
		MaxTokens: 8000,
		System:    systemPrompt,
		Messages:  []anthropicMessage{{Role: "user", Content: userMsg}},
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return IndexSet{}, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return IndexSet{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return IndexSet{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return IndexSet{}, fmt.Errorf("anthropic %d: %s", resp.StatusCode, string(raw))
	}
	var parsed anthropicResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return IndexSet{}, err
	}
	if len(parsed.Content) == 0 {
		return IndexSet{}, fmt.Errorf("empty response")
	}
	set, err := splitResponse(parsed.Content[0].Text)
	if err != nil {
		return IndexSet{}, err
	}
	set.TokensUsed = parsed.Usage.InputTokens + parsed.Usage.OutputTokens
	return set, nil
}

// ---- Mock client ----

// MockLLMClient synthesises plausible (but minimal) index content from the
// provided notes so the pipeline is testable and usable without an API key.
type MockLLMClient struct{}

func (m *MockLLMClient) RebuildIndexes(ctx context.Context, notes []Note) (IndexSet, error) {
	var titles []string
	for _, n := range notes {
		titles = append(titles, n.Path)
	}
	sources := strings.Join(mapFn(titles, func(s string) string { return "[[" + trimMD(s) + "]]" }), ", ")
	if sources == "" {
		sources = "_(no notes)_"
	}
	return IndexSet{
		Clients:     "# Clients\n\n_(mock LLM — set ANTHROPIC_API_KEY to enable real extraction)_\n\n## Sample Client\n- **Status:** Active\n- **Engagement:** Placeholder\n- **Consultants:** [[Sample Consultant]]\n- **Source notes:** " + sources + "\n",
		Consultants: "# Consultants\n\n## Sample Consultant\n- **Role:** Mock\n- **Email:** mock@example.com\n- **Active Engagements:** [[Sample Client]]\n- **Source notes:** " + sources + "\n",
		Calendar:    "# Calendar\n\n## Weekly sync\n- **When:** 2026-04-22T10:00:00Z\n- **Duration:** 30m\n- **Attendees:** [[Sample Consultant]]\n- **Client:** [[Sample Client]]\n- **Source notes:** " + sources + "\n",
		WorkLogs:    "# Work Logs\n\n## Sample log\n- **Date:** 2026-04-21\n- **Consultant:** [[Sample Consultant]]\n- **Client:** [[Sample Client]]\n- **Hours:** 1.0\n- **Source notes:** " + sources + "\n",
	}, nil
}

func mapFn(in []string, f func(string) string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = f(s)
	}
	return out
}

func trimMD(p string) string {
	return strings.TrimSuffix(p, ".md")
}
