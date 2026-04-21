package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnthropicStreamingTextAndToolUse(t *testing.T) {
	script := strings.Join([]string{
		`data: {"type":"message_start","message":{"id":"m1"}}`,
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hi"}}`,
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":" there"}}`,
		`data: {"type":"content_block_stop","index":0}`,
		`data: {"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"toolu_1","name":"read_file","input":{}}}`,
		`data: {"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{\"path\""}}`,
		`data: {"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":":\"a.md\"}"}}`,
		`data: {"type":"content_block_stop","index":1}`,
		`data: {"type":"message_stop"}`,
		``,
	}, "\n\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte(script))
	}))
	defer srv.Close()

	p := NewAnthropicWithBase("k", srv.URL)
	events, err := p.Chat(context.Background(), ChatRequest{Model: "claude-sonnet-4-6", Messages: []Message{{Role: RoleUser, Content: "hi"}}})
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
	if text.String() != "Hi there" {
		t.Errorf("text=%q", text.String())
	}
	if call == nil || call.Name != "read_file" || call.ID != "toolu_1" {
		t.Fatalf("call: %+v", call)
	}
	var args map[string]any
	_ = json.Unmarshal(call.Args, &args)
	if args["path"] != "a.md" {
		t.Errorf("args=%v", args)
	}
	if !end {
		t.Error("no end")
	}
}
