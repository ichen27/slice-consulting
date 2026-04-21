package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"slice-consulting/internal/llm"
	"slice-consulting/internal/mcp"
)

// Toolset bundles the LLM-facing tool specs with an executor that knows how
// to run each call against the MCP adapters.
type Toolset struct {
	Specs []llm.ToolSpec
	Exec  func(ctx context.Context, call llm.ToolCall) (output string, isError bool)
}

// BuildToolset wraps the caller's scoped MCP store and searcher as a fixed
// catalog of six tools (list_files, read_file, write_file, create_file,
// delete_file, search).
func BuildToolset(store *mcp.ScopedStore, searcher *mcp.ScopedSearcher) Toolset {
	specs := []llm.ToolSpec{
		{
			Name:        "list_files",
			Description: "List files and folders under a directory in the workspace. Paths are rooted at 'users/<your-id>' (your private vault) or 'shared'.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"dir":{"type":"string","description":"Directory path"}},"required":["dir"]}`),
		},
		{
			Name:        "read_file",
			Description: "Read a markdown file's contents. Returns JSON with 'content' and 'etag' fields. Use the etag when calling write_file.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`),
		},
		{
			Name:        "write_file",
			Description: "Write (create or overwrite) a markdown file. If you read the file first, pass its etag as 'if_match' to avoid overwriting concurrent edits. Pass empty string to force-write.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"},"if_match":{"type":"string"}},"required":["path","content"]}`),
		},
		{
			Name:        "create_file",
			Description: "Create an empty file at the given path. Fails if the file already exists.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`),
		},
		{
			Name:        "delete_file",
			Description: "Delete a file from the workspace.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`),
		},
		{
			Name:        "search",
			Description: "Full-text search across markdown files in the workspace. Returns matches with path, line, and snippet.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"query":{"type":"string"},"scope":{"type":"string","description":"Optional directory scope; defaults to your vault"}},"required":["query"]}`),
		},
	}

	exec := func(ctx context.Context, call llm.ToolCall) (string, bool) {
		switch call.Name {
		case "list_files":
			var args struct {
				Dir string `json:"dir"`
			}
			if err := json.Unmarshal(call.Args, &args); err != nil {
				return errJSON(err), true
			}
			entries, err := store.ListFiles(args.Dir)
			if err != nil {
				return errJSON(err), true
			}
			b, _ := json.Marshal(map[string]any{"entries": entries})
			return string(b), false
		case "read_file":
			var args struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal(call.Args, &args); err != nil {
				return errJSON(err), true
			}
			data, etag, err := store.ReadFile(args.Path)
			if err != nil {
				return errJSON(err), true
			}
			b, _ := json.Marshal(map[string]any{"content": string(data), "etag": etag})
			return string(b), false
		case "write_file":
			var args struct {
				Path    string `json:"path"`
				Content string `json:"content"`
				IfMatch string `json:"if_match"`
			}
			if err := json.Unmarshal(call.Args, &args); err != nil {
				return errJSON(err), true
			}
			etag, err := store.WriteFile(args.Path, []byte(args.Content), args.IfMatch)
			if err != nil {
				return errJSON(err), true
			}
			b, _ := json.Marshal(map[string]any{"path": args.Path, "etag": etag, "bytes": len(args.Content)})
			return string(b), false
		case "create_file":
			var args struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal(call.Args, &args); err != nil {
				return errJSON(err), true
			}
			if err := store.CreateFile(args.Path); err != nil {
				return errJSON(err), true
			}
			return fmt.Sprintf(`{"path":%q,"created":true}`, args.Path), false
		case "delete_file":
			var args struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal(call.Args, &args); err != nil {
				return errJSON(err), true
			}
			if err := store.DeleteFile(args.Path); err != nil {
				return errJSON(err), true
			}
			return fmt.Sprintf(`{"path":%q,"deleted":true}`, args.Path), false
		case "search":
			var args struct {
				Query string `json:"query"`
				Scope string `json:"scope"`
			}
			if err := json.Unmarshal(call.Args, &args); err != nil {
				return errJSON(err), true
			}
			results, err := searcher.Search(args.Query, args.Scope)
			if err != nil {
				return errJSON(err), true
			}
			b, _ := json.Marshal(map[string]any{"results": results})
			return string(b), false
		default:
			return fmt.Sprintf(`{"error":"unknown tool: %s"}`, call.Name), true
		}
	}

	return Toolset{Specs: specs, Exec: exec}
}

func errJSON(err error) string {
	b, _ := json.Marshal(map[string]any{"error": err.Error()})
	return string(b)
}
