package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"slice-consulting/internal/llm"
)

// EventType extends llm.EventType with a tool_result variant emitted after
// the server executes a tool call.
type EventType string

const (
	EventTextDelta  EventType = "text_delta"
	EventToolCall   EventType = "tool_call"
	EventToolResult EventType = "tool_result"
	EventMessage    EventType = "message"
	EventEnd        EventType = "end"
	EventError      EventType = "error"
)

type Event struct {
	Type       EventType       `json:"type"`
	TextDelta  string          `json:"text_delta,omitempty"`
	ToolCall   *llm.ToolCall   `json:"tool_call,omitempty"`
	ToolResult *ToolResult     `json:"tool_result,omitempty"`
	Message    *llm.Message    `json:"message,omitempty"`
	Error      string          `json:"error,omitempty"`
}

type ToolResult struct {
	CallID  string `json:"call_id"`
	Output  string `json:"output"`
	IsError bool   `json:"is_error"`
}

type RunInput struct {
	Provider      llm.Provider
	Model         string
	Tools         Toolset
	History       []llm.Message
	MaxIterations int
}

const defaultMaxIterations = 8

// Run executes a full agent turn: call the provider, execute any tool calls it
// emits, feed results back, repeat until it emits a final message with no more
// tool calls (or MaxIterations is reached). The returned channel yields
// streaming events and is closed on completion.
//
// The final conversation history (new assistant + tool messages appended) is
// delivered via EventMessage events, so the caller can persist them.
func Run(ctx context.Context, in RunInput) <-chan Event {
	if in.MaxIterations <= 0 {
		in.MaxIterations = defaultMaxIterations
	}
	out := make(chan Event, 16)
	go func() {
		defer close(out)
		history := append([]llm.Message(nil), in.History...)

		for iter := 0; iter < in.MaxIterations; iter++ {
			events, err := in.Provider.Chat(ctx, llm.ChatRequest{
				Model:    in.Model,
				Messages: history,
				Tools:    in.Tools.Specs,
			})
			if err != nil {
				out <- Event{Type: EventError, Error: err.Error()}
				return
			}

			var assistantText string
			var assistantCalls []llm.ToolCall
			var providerErr error
		streamLoop:
			for ev := range events {
				switch ev.Type {
				case llm.EventTextDelta:
					assistantText += ev.TextDelta
					out <- Event{Type: EventTextDelta, TextDelta: ev.TextDelta}
				case llm.EventToolCall:
					if ev.ToolCall != nil {
						assistantCalls = append(assistantCalls, *ev.ToolCall)
						callCopy := *ev.ToolCall
						out <- Event{Type: EventToolCall, ToolCall: &callCopy}
					}
				case llm.EventEnd:
					break streamLoop
				case llm.EventError:
					providerErr = ev.Err
					break streamLoop
				}
			}
			if providerErr != nil {
				out <- Event{Type: EventError, Error: providerErr.Error()}
				return
			}

			assistantMsg := llm.Message{
				Role:      llm.RoleAssistant,
				Content:   assistantText,
				ToolCalls: assistantCalls,
			}
			history = append(history, assistantMsg)
			am := assistantMsg
			out <- Event{Type: EventMessage, Message: &am}

			if len(assistantCalls) == 0 {
				out <- Event{Type: EventEnd}
				return
			}

			// Execute each tool call and append result messages.
			for _, call := range assistantCalls {
				output, isErr := in.Tools.Exec(ctx, call)
				toolMsg := llm.Message{
					Role:       llm.RoleTool,
					Content:    output,
					ToolCallID: call.ID,
				}
				history = append(history, toolMsg)
				tr := ToolResult{CallID: call.ID, Output: output, IsError: isErr}
				out <- Event{Type: EventToolResult, ToolResult: &tr}
				tm := toolMsg
				out <- Event{Type: EventMessage, Message: &tm}
			}
		}

		out <- Event{Type: EventError, Error: fmt.Sprintf("agent exceeded %d iterations", in.MaxIterations)}
	}()
	return out
}

// Encode a tool call's args for display without losing structure.
func encodeArgs(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

var _ = encodeArgs
