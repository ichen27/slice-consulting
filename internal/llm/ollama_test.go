package llm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOllamaStreamingTextAndToolCall(t *testing.T) {
	script := strings.Join([]string{
		`{"message":{"role":"assistant","content":"Hel"},"done":false}`,
		`{"message":{"role":"assistant","content":"lo"},"done":false}`,
		`{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"search","arguments":{"query":"foo"}}}]},"done":true}`,
		``,
	}, "\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Write([]byte(script))
	}))
	defer srv.Close()

	p := NewOllama(srv.URL)
	events, err := p.Chat(context.Background(), ChatRequest{Model: "llama3.2", Messages: []Message{{Role: RoleUser, Content: "hi"}}})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	var text strings.Builder
	var call *ToolCall
	var end bool
	for ev := range events {
		switch ev.Type {
		case EventTextDelta:
			text.WriteString(ev.TextDelta)
		case EventToolCall:
			call = ev.ToolCall
		case EventEnd:
			end = true
		case EventError:
			t.Fatalf("err: %v", ev.Err)
		}
	}
	if text.String() != "Hello" {
		t.Errorf("text=%q", text.String())
	}
	if call == nil || call.Name != "search" {
		t.Fatalf("call=%+v", call)
	}
	if !end {
		t.Error("no end")
	}
}
