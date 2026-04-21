package agent

import (
	"context"
	"encoding/json"
	"testing"

	"slice-consulting/internal/llm"
)

// fakeProvider emits scripted sequences. On iteration N it emits script[N].
type fakeProvider struct {
	scripts [][]llm.Event
	iter    int
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) Chat(ctx context.Context, req llm.ChatRequest) (<-chan llm.Event, error) {
	ch := make(chan llm.Event, len(f.scripts[f.iter])+1)
	for _, e := range f.scripts[f.iter] {
		ch <- e
	}
	ch <- llm.Event{Type: llm.EventEnd}
	close(ch)
	f.iter++
	return ch, nil
}

func TestAgentRunWithToolLoop(t *testing.T) {
	fp := &fakeProvider{
		scripts: [][]llm.Event{
			{
				{Type: llm.EventTextDelta, TextDelta: "looking..."},
				{Type: llm.EventToolCall, ToolCall: &llm.ToolCall{
					ID: "c1", Name: "list_files", Args: json.RawMessage(`{"dir":"users/u"}`),
				}},
			},
			{
				{Type: llm.EventTextDelta, TextDelta: "done"},
			},
		},
	}
	called := 0
	tools := Toolset{
		Specs: []llm.ToolSpec{{Name: "list_files"}},
		Exec: func(ctx context.Context, call llm.ToolCall) (string, bool) {
			called++
			return `{"entries":["a.md"]}`, false
		},
	}

	events := Run(context.Background(), RunInput{
		Provider: fp,
		Model:    "test",
		Tools:    tools,
		History:  []llm.Message{{Role: llm.RoleUser, Content: "list my files"}},
	})

	var textParts []string
	var toolCalls []*llm.ToolCall
	var toolResults []*ToolResult
	var messages []*llm.Message
	var ended bool
	for ev := range events {
		switch ev.Type {
		case EventTextDelta:
			textParts = append(textParts, ev.TextDelta)
		case EventToolCall:
			toolCalls = append(toolCalls, ev.ToolCall)
		case EventToolResult:
			toolResults = append(toolResults, ev.ToolResult)
		case EventMessage:
			messages = append(messages, ev.Message)
		case EventEnd:
			ended = true
		case EventError:
			t.Fatalf("unexpected error: %s", ev.Error)
		}
	}
	if called != 1 {
		t.Errorf("tool called %d times, want 1", called)
	}
	if len(toolCalls) != 1 || toolCalls[0].Name != "list_files" {
		t.Errorf("tool calls: %+v", toolCalls)
	}
	if len(toolResults) != 1 || toolResults[0].IsError {
		t.Errorf("tool results: %+v", toolResults)
	}
	if len(textParts) != 2 {
		t.Errorf("text parts: %v", textParts)
	}
	// messages: assistant (iter 1) + tool + assistant (iter 2) = 3
	if len(messages) != 3 {
		t.Errorf("messages: %d, want 3", len(messages))
	}
	if !ended {
		t.Error("no end event")
	}
}

func TestAgentRunHitsIterationCap(t *testing.T) {
	// Provider always asks for a tool, never stops
	scripts := make([][]llm.Event, 10)
	for i := range scripts {
		scripts[i] = []llm.Event{{Type: llm.EventToolCall, ToolCall: &llm.ToolCall{
			ID: "c", Name: "list_files", Args: json.RawMessage(`{"dir":"users/u"}`),
		}}}
	}
	fp := &fakeProvider{scripts: scripts}
	tools := Toolset{
		Specs: []llm.ToolSpec{{Name: "list_files"}},
		Exec: func(ctx context.Context, call llm.ToolCall) (string, bool) {
			return `{}`, false
		},
	}

	events := Run(context.Background(), RunInput{
		Provider: fp, Model: "test", Tools: tools,
		History: []llm.Message{{Role: llm.RoleUser, Content: "hi"}}, MaxIterations: 3,
	})
	var gotError bool
	for ev := range events {
		if ev.Type == EventError {
			gotError = true
		}
	}
	if !gotError {
		t.Error("expected iteration cap error")
	}
}
