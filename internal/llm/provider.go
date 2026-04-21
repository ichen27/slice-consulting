package llm

import "context"

// Provider is an LLM backend that supports streaming chat with optional tool use.
// Implementations normalize their wire format into the shared Event channel.
type Provider interface {
	Name() string
	Chat(ctx context.Context, req ChatRequest) (<-chan Event, error)
}
