package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenAIStreamingTextAndToolCall(t *testing.T) {
	script := strings.Join([]string{
		`data: {"choices":[{"delta":{"content":"Hel"}}]}`,
		`data: {"choices":[{"delta":{"content":"lo"}}]}`,
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","function":{"name":"list_files","arguments":"{\"dir\""}}]}}]}`,
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":":\"users/me\"}"}}]}}]}`,
		`data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
		`data: [DONE]`,
		``,
	}, "\n\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte(script))
	}))
	defer srv.Close()

	p := NewOpenAI("test-key", srv.URL)
	events, err := p.Chat(context.Background(), ChatRequest{
		Model:    "gpt-4o",
		Messages: []Message{{Role: RoleUser, Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}

	var text strings.Builder
	var gotCall *ToolCall
	var endSeen bool
	for ev := range events {
		switch ev.Type {
		case EventTextDelta:
			text.WriteString(ev.TextDelta)
		case EventToolCall:
			gotCall = ev.ToolCall
		case EventEnd:
			endSeen = true
		case EventError:
			t.Fatalf("unexpected error: %v", ev.Err)
		}
	}
	if text.String() != "Hello" {
		t.Errorf("text = %q, want Hello", text.String())
	}
	if gotCall == nil {
		t.Fatal("missing tool call")
	}
	if gotCall.Name != "list_files" || gotCall.ID != "call_1" {
		t.Errorf("tool call: %+v", gotCall)
	}
	var args map[string]any
	_ = json.Unmarshal(gotCall.Args, &args)
	if args["dir"] != "users/me" {
		t.Errorf("args = %v", args)
	}
	if !endSeen {
		t.Error("no end event")
	}
}
