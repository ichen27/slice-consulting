package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type OpenAI struct {
	apiKey  string
	baseURL string
	client  *http.Client
	label   string
}

// NewOpenAI returns an OpenAI-compatible provider. baseURL may be empty for the
// public API; set it to e.g. http://localhost:1234/v1 for LM Studio.
func NewOpenAI(apiKey, baseURL string) *OpenAI {
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	return &OpenAI{apiKey: apiKey, baseURL: strings.TrimRight(baseURL, "/"), client: http.DefaultClient, label: "openai"}
}

// NewLMStudio is a convenience constructor that defaults to LM Studio's local server.
func NewLMStudio(baseURL string) *OpenAI {
	if baseURL == "" {
		baseURL = "http://localhost:1234/v1"
	}
	p := NewOpenAI("lm-studio", baseURL)
	p.label = "lmstudio"
	return p
}

func (o *OpenAI) Name() string { return o.label }

type oaMessage struct {
	Role       string           `json:"role"`
	Content    string           `json:"content,omitempty"`
	ToolCalls  []oaToolCall     `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
	Name       string           `json:"name,omitempty"`
}

type oaToolCall struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Function oaCallFunction `json:"function"`
}

type oaCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type oaTool struct {
	Type     string       `json:"type"`
	Function oaToolDef    `json:"function"`
}

type oaToolDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type oaRequest struct {
	Model    string      `json:"model"`
	Messages []oaMessage `json:"messages"`
	Tools    []oaTool    `json:"tools,omitempty"`
	Stream   bool        `json:"stream"`
}

func (o *OpenAI) Chat(ctx context.Context, req ChatRequest) (<-chan Event, error) {
	msgs := make([]oaMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		om := oaMessage{Role: string(m.Role), Content: m.Content, ToolCallID: m.ToolCallID}
		for _, tc := range m.ToolCalls {
			om.ToolCalls = append(om.ToolCalls, oaToolCall{
				ID: tc.ID, Type: "function",
				Function: oaCallFunction{Name: tc.Name, Arguments: string(tc.Args)},
			})
		}
		msgs = append(msgs, om)
	}
	tools := make([]oaTool, 0, len(req.Tools))
	for _, t := range req.Tools {
		tools = append(tools, oaTool{Type: "function", Function: oaToolDef{
			Name: t.Name, Description: t.Description, Parameters: t.Schema,
		}})
	}
	body, err := json.Marshal(oaRequest{Model: req.Model, Messages: msgs, Tools: tools, Stream: true})
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if o.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+o.apiKey)
	}
	resp, err := o.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		b, _ := readAll(resp.Body, 2048)
		resp.Body.Close()
		return nil, fmt.Errorf("openai: %s: %s", resp.Status, string(b))
	}

	out := make(chan Event, 8)
	go func() {
		defer resp.Body.Close()
		defer close(out)
		parseOpenAIStream(resp.Body, out)
	}()
	return out, nil
}

type oaStreamChoice struct {
	Delta        oaStreamDelta `json:"delta"`
	FinishReason string        `json:"finish_reason"`
	Index        int           `json:"index"`
}

type oaStreamDelta struct {
	Role      string              `json:"role"`
	Content   string              `json:"content"`
	ToolCalls []oaStreamToolCall  `json:"tool_calls"`
}

type oaStreamToolCall struct {
	Index    int            `json:"index"`
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Function oaCallFunction `json:"function"`
}

type oaStreamChunk struct {
	Choices []oaStreamChoice `json:"choices"`
}

func parseOpenAIStream(r interface{ Read(p []byte) (int, error) }, out chan<- Event) {
	scanner := bufio.NewScanner(newReader(r))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	pendingCalls := map[int]*ToolCall{}
	pendingArgs := map[int]*strings.Builder{}
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}
		var chunk oaStreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		for _, ch := range chunk.Choices {
			if ch.Delta.Content != "" {
				out <- Event{Type: EventTextDelta, TextDelta: ch.Delta.Content}
			}
			for _, tc := range ch.Delta.ToolCalls {
				call, ok := pendingCalls[tc.Index]
				if !ok {
					call = &ToolCall{}
					pendingCalls[tc.Index] = call
					pendingArgs[tc.Index] = &strings.Builder{}
				}
				if tc.ID != "" {
					call.ID = tc.ID
				}
				if tc.Function.Name != "" {
					call.Name = tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					pendingArgs[tc.Index].WriteString(tc.Function.Arguments)
				}
			}
			if ch.FinishReason == "tool_calls" || ch.FinishReason == "stop" {
				// flush accumulated tool calls in index order
				for i := 0; i < len(pendingCalls); i++ {
					if c, ok := pendingCalls[i]; ok {
						args := pendingArgs[i].String()
						if args == "" {
							args = "{}"
						}
						c.Args = json.RawMessage(args)
						cc := *c
						out <- Event{Type: EventToolCall, ToolCall: &cc}
					}
				}
				pendingCalls = map[int]*ToolCall{}
				pendingArgs = map[int]*strings.Builder{}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		out <- Event{Type: EventError, Err: err}
		return
	}
	out <- Event{Type: EventEnd}
}
