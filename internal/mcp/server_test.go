package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestInitializeHandshake(t *testing.T) {
	in := makeRequest("initialize", 1, map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "test", "version": "1.0"},
	})
	out := &bytes.Buffer{}
	srv := NewServer(nil, nil, "test-key")
	srv.Serve(bufio.NewReader(strings.NewReader(in)), out)

	// Wait for response

	resp := readResponse(t, out)
	if resp["id"] != float64(1) {
		t.Fatalf("expected id 1, got %v", resp["id"])
	}
	result := resp["result"].(map[string]any)
	if result["protocolVersion"] != "2024-11-05" {
		t.Fatalf("unexpected protocol version: %v", result["protocolVersion"])
	}
	info := result["serverInfo"].(map[string]any)
	if info["name"] != "enterprise-knowledge-base-system" {
		t.Fatalf("unexpected server name: %v", info["name"])
	}
}

func TestToolsList(t *testing.T) {
	in := makeRequest("initialize", 1, map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "test", "version": "1.0"},
	}) + makeRequest("tools/list", 2, nil)
	out := &bytes.Buffer{}
	srv := NewServer(nil, nil, "test-key")
	srv.Serve(bufio.NewReader(strings.NewReader(in)), out)

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 response lines, got %d: %s", len(lines), out.String())
	}

	var resp map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &resp); err != nil {
		t.Fatalf("failed to parse second response: %v", err)
	}

	result := resp["result"].(map[string]any)
	tools := result["tools"].([]any)
	names := make([]string, len(tools))
	for i, tool := range tools {
		names[i] = tool.(map[string]any)["name"].(string)
	}
	expected := []string{"read-file", "write-file", "create-file", "delete-file", "list-files", "search", "file-status", "upload-file"}
	for _, exp := range expected {
		found := false
		for _, name := range names {
			if name == exp {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing tool: %s", exp)
		}
	}
}

func makeRequest(method string, id int, params any) string {
	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
	}
	if params != nil {
		req["params"] = params
	}
	b, _ := json.Marshal(req)
	return string(b) + "\n"
}

func readResponse(t *testing.T, out *bytes.Buffer) map[string]any {
	t.Helper()
	line := strings.TrimSpace(out.String())
	if line == "" {
		t.Fatal("no response")
	}
	// Take first line
	firstLine := strings.Split(line, "\n")[0]
	var resp map[string]any
	if err := json.Unmarshal([]byte(firstLine), &resp); err != nil {
		t.Fatalf("failed to parse response: %v\nraw: %s", err, firstLine)
	}
	return resp
}

func TestNotificationsDoNotReceiveReplies(t *testing.T) {
	var out bytes.Buffer
	srv := NewServer(nil, nil, "key")
	srv.Serve(bufio.NewReader(strings.NewReader(`{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n")), &out)
	if out.Len() != 0 {
		t.Fatalf("notification received reply: %s", out.String())
	}
}
