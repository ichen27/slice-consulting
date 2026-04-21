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

type Ollama struct {
	baseURL string
	client  *http.Client
}

func NewOllama(baseURL string) *Ollama {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	return &Ollama{baseURL: strings.TrimRight(baseURL, "/"), client: http.DefaultClient}
}

func (o *Ollama) Name() string { return "ollama" }

type olMessage struct {
	Role      string         `json:"role"`
	Content   string         `json:"content"`
	ToolCalls []olToolCall   `json:"tool_calls,omitempty"`
}

type olToolCall struct {
	Function olToolFn `json:"function"`
}

type olToolFn struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type olTool struct {
	Type     string      `json:"type"`
	Function olToolDef   `json:"function"`
}

type olToolDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type olRequest struct {
	Model    string      `json:"model"`
	Messages []olMessage `json:"messages"`
	Tools    []olTool    `json:"tools,omitempty"`
	Stream   bool        `json:"stream"`
}

type olChunk struct {
	Message olMessage `json:"message"`
	Done    bool      `json:"done"`
	Error   string    `json:"error"`
}

func (o *Ollama) Chat(ctx context.Context, req ChatRequest) (<-chan Event, error) {
	msgs := make([]olMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		role := string(m.Role)
		if m.Role == RoleTool {
			role = "tool"
		}
		om := olMessage{Role: role, Content: m.Content}
		for _, tc := range m.ToolCalls {
			om.ToolCalls = append(om.ToolCalls, olToolCall{
				Function: olToolFn{Name: tc.Name, Arguments: tc.Args},
			})
		}
		msgs = append(msgs, om)
	}
	tools := make([]olTool, 0, len(req.Tools))
	for _, t := range req.Tools {
		tools = append(tools, olTool{Type: "function", Function: olToolDef{
			Name: t.Name, Description: t.Description, Parameters: t.Schema,
		}})
	}
	body, err := json.Marshal(olRequest{Model: req.Model, Messages: msgs, Tools: tools, Stream: true})
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := o.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		b, _ := readAll(resp.Body, 2048)
		resp.Body.Close()
		return nil, fmt.Errorf("ollama: %s: %s", resp.Status, string(b))
	}
	out := make(chan Event, 8)
	go func() {
		defer resp.Body.Close()
		defer close(out)
		parseOllamaStream(resp.Body, out)
	}()
	return out, nil
}

func parseOllamaStream(r io.Reader, out chan<- Event) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	idx := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var chunk olChunk
		if err := json.Unmarshal([]byte(line), &chunk); err != nil {
			continue
		}
		if chunk.Error != "" {
			out <- Event{Type: EventError, Err: fmt.Errorf("ollama: %s", chunk.Error)}
			return
		}
		if chunk.Message.Content != "" {
			out <- Event{Type: EventTextDelta, TextDelta: chunk.Message.Content}
		}
		for _, tc := range chunk.Message.ToolCalls {
			idx++
			out <- Event{Type: EventToolCall, ToolCall: &ToolCall{
				ID:   fmt.Sprintf("call_%d", idx),
				Name: tc.Function.Name,
				Args: tc.Function.Arguments,
			}}
		}
		if chunk.Done {
			out <- Event{Type: EventEnd}
			return
		}
	}
	if err := scanner.Err(); err != nil {
		out <- Event{Type: EventError, Err: err}
		return
	}
	out <- Event{Type: EventEnd}
}
