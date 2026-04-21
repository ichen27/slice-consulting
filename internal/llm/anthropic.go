package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Anthropic struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

func NewAnthropic(apiKey string) *Anthropic {
	return &Anthropic{apiKey: apiKey, baseURL: "https://api.anthropic.com/v1", client: http.DefaultClient}
}

func NewAnthropicWithBase(apiKey, baseURL string) *Anthropic {
	if baseURL == "" {
		baseURL = "https://api.anthropic.com/v1"
	}
	return &Anthropic{apiKey: apiKey, baseURL: strings.TrimRight(baseURL, "/"), client: http.DefaultClient}
}

func (a *Anthropic) Name() string { return "anthropic" }

type antContent struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   string          `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

type antMessage struct {
	Role    string       `json:"role"`
	Content []antContent `json:"content"`
}

type antTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type antRequest struct {
	Model     string       `json:"model"`
	MaxTokens int          `json:"max_tokens"`
	System    string       `json:"system,omitempty"`
	Messages  []antMessage `json:"messages"`
	Tools     []antTool    `json:"tools,omitempty"`
	Stream    bool         `json:"stream"`
}

func (a *Anthropic) Chat(ctx context.Context, req ChatRequest) (<-chan Event, error) {
	var system string
	msgs := make([]antMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		switch m.Role {
		case RoleSystem:
			if system != "" {
				system += "\n\n"
			}
			system += m.Content
		case RoleUser:
			msgs = append(msgs, antMessage{Role: "user", Content: []antContent{{Type: "text", Text: m.Content}}})
		case RoleAssistant:
			blocks := []antContent{}
			if m.Content != "" {
				blocks = append(blocks, antContent{Type: "text", Text: m.Content})
			}
			for _, tc := range m.ToolCalls {
				blocks = append(blocks, antContent{Type: "tool_use", ID: tc.ID, Name: tc.Name, Input: tc.Args})
			}
			msgs = append(msgs, antMessage{Role: "assistant", Content: blocks})
		case RoleTool:
			msgs = append(msgs, antMessage{Role: "user", Content: []antContent{{
				Type: "tool_result", ToolUseID: m.ToolCallID, Content: m.Content,
			}}})
		}
	}
	tools := make([]antTool, 0, len(req.Tools))
	for _, t := range req.Tools {
		tools = append(tools, antTool{Name: t.Name, Description: t.Description, InputSchema: t.Schema})
	}
	body, err := json.Marshal(antRequest{
		Model: req.Model, MaxTokens: 4096, System: system,
		Messages: msgs, Tools: tools, Stream: true,
	})
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", a.baseURL+"/messages", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", a.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		b, _ := readAll(resp.Body, 2048)
		resp.Body.Close()
		return nil, fmt.Errorf("anthropic: %s: %s", resp.Status, string(b))
	}
	out := make(chan Event, 8)
	go func() {
		defer resp.Body.Close()
		defer close(out)
		parseAnthropicStream(resp.Body, out)
	}()
	return out, nil
}

type antStreamEvent struct {
	Type         string          `json:"type"`
	Index        int             `json:"index"`
	Delta        json.RawMessage `json:"delta"`
	ContentBlock json.RawMessage `json:"content_block"`
}

type antBlockText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type antBlockToolUse struct {
	Type  string          `json:"type"`
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

type antDelta struct {
	Type        string `json:"type"`
	Text        string `json:"text"`
	PartialJSON string `json:"partial_json"`
}

func parseAnthropicStream(r io.Reader, out chan<- Event) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	type blockState struct {
		kind    string
		toolID  string
		toolNm  string
		argsBuf strings.Builder
	}
	blocks := map[int]*blockState{}

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" {
			continue
		}
		var ev antStreamEvent
		if err := json.Unmarshal([]byte(data), &ev); err != nil {
			continue
		}
		switch ev.Type {
		case "content_block_start":
			var raw map[string]any
			_ = json.Unmarshal(ev.ContentBlock, &raw)
			kind, _ := raw["type"].(string)
			st := &blockState{kind: kind}
			if kind == "tool_use" {
				var tu antBlockToolUse
				_ = json.Unmarshal(ev.ContentBlock, &tu)
				st.toolID = tu.ID
				st.toolNm = tu.Name
			}
			blocks[ev.Index] = st
		case "content_block_delta":
			var d antDelta
			_ = json.Unmarshal(ev.Delta, &d)
			st := blocks[ev.Index]
			if st == nil {
				continue
			}
			switch d.Type {
			case "text_delta":
				if d.Text != "" {
					out <- Event{Type: EventTextDelta, TextDelta: d.Text}
				}
			case "input_json_delta":
				st.argsBuf.WriteString(d.PartialJSON)
			}
		case "content_block_stop":
			st := blocks[ev.Index]
			if st == nil {
				continue
			}
			if st.kind == "tool_use" {
				args := st.argsBuf.String()
				if args == "" {
					args = "{}"
				}
				out <- Event{Type: EventToolCall, ToolCall: &ToolCall{
					ID: st.toolID, Name: st.toolNm, Args: json.RawMessage(args),
				}}
			}
			delete(blocks, ev.Index)
		case "message_stop":
			out <- Event{Type: EventEnd}
			return
		case "error":
			out <- Event{Type: EventError, Err: fmt.Errorf("anthropic stream error: %s", data)}
			return
		}
	}
	if err := scanner.Err(); err != nil {
		out <- Event{Type: EventError, Err: err}
		return
	}
	out <- Event{Type: EventEnd}
}
