package mcp

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
)

// Store abstracts filesystem operations for the MCP server.
type Store interface {
	ReadFile(path string) ([]byte, string, error)
	WriteFile(path string, data []byte, ifMatch string) (string, error)
	CreateFile(path string) error
	DeleteFile(path string) error
	ListFiles(dir string) ([]FileEntry, error)
	IsLocked(path string) bool
}

// FileEntry represents a file or directory listing entry.
type FileEntry struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
}

// SearchResult represents a single search match.
type SearchResult struct {
	Path    string `json:"path"`
	Snippet string `json:"snippet"`
	Line    int    `json:"line"`
	Score   int    `json:"score"`
}

// Searcher abstracts full-text search for the MCP server.
type Searcher interface {
	Search(query, scope string) ([]SearchResult, error)
}

// Server is the MCP JSON-RPC 2.0 server.
type Server struct {
	store    Store
	searcher Searcher
	apiKey   string
}

// NewServer creates a new MCP server with the given store, searcher, and API key.
func NewServer(store Store, searcher Searcher, apiKey string) *Server {
	return &Server{
		store:    store,
		searcher: searcher,
		apiKey:   apiKey,
	}
}

// JSON-RPC types

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *rpcError   `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// toolDefinition describes an MCP tool.
type toolDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"inputSchema"`
}

// Serve reads JSON-RPC requests from in and writes responses to out.
func (s *Server) Serve(in *bufio.Reader, out io.Writer) {
	mu := make(chan struct{}, 1)
	mu <- struct{}{}

	writeResponse := func(resp rpcResponse) {
		<-mu
		data, _ := json.Marshal(resp)
		fmt.Fprintf(out, "%s\n", data)
		mu <- struct{}{}
	}

	for {
		line, err := in.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return
			}
			return
		}
		if line == "" || line == "\n" {
			continue
		}

		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			writeResponse(rpcResponse{
				JSONRPC: "2.0",
				ID:      nil,
				Error:   &rpcError{Code: -32700, Message: "Parse error"},
			})
			continue
		}

		// JSON-RPC notifications have no id and must not receive a response.
		if req.ID == nil {
			continue
		}
		result, rpcErr := s.handleRequest(req)
		resp := rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
		}
		if rpcErr != nil {
			resp.Error = rpcErr
		} else {
			resp.Result = result
		}
		writeResponse(resp)
	}
}

func (s *Server) handleRequest(req rpcRequest) (interface{}, *rpcError) {
	switch req.Method {
	case "initialize":
		return s.handleInitialize(req.Params)
	case "tools/list":
		return s.handleToolsList()
	case "tools/call":
		return s.handleToolsCall(req.Params)
	default:
		return nil, &rpcError{Code: -32601, Message: "Method not found"}
	}
}

func (s *Server) handleInitialize(params json.RawMessage) (interface{}, *rpcError) {
	return map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{},
		},
		"serverInfo": map[string]interface{}{
			"name":    "enterprise-knowledge-base-system",
			"version": "1.0.0",
		},
	}, nil
}

func (s *Server) handleToolsList() (interface{}, *rpcError) {
	tools := []toolDefinition{
		{
			Name:        "read-file",
			Description: "Read the contents of a file",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string", "description": "File path to read"},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "write-file",
			Description: "Write content to an existing file",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path":     map[string]interface{}{"type": "string", "description": "File path to write"},
					"content":  map[string]interface{}{"type": "string", "description": "Content to write"},
					"if_match": map[string]interface{}{"type": "string", "description": "ETag for optimistic concurrency"},
				},
				"required": []string{"path", "content"},
			},
		},
		{
			Name:        "create-file",
			Description: "Create a new file",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string", "description": "File path to create"},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "delete-file",
			Description: "Delete a file",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string", "description": "File path to delete"},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "list-files",
			Description: "List files in a directory",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"dir": map[string]interface{}{"type": "string", "description": "Directory path to list"},
				},
				"required": []string{"dir"},
			},
		},
		{
			Name:        "search",
			Description: "Full-text search across files",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{"type": "string", "description": "Search query"},
					"scope": map[string]interface{}{"type": "string", "description": "Directory scope to search within"},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "file-status",
			Description: "Get lock status of a file",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path": map[string]interface{}{"type": "string", "description": "File path to check status"},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "upload-file",
			Description: "Upload binary content to a file (base64 encoded)",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"path":    map[string]interface{}{"type": "string", "description": "Destination file path"},
					"content": map[string]interface{}{"type": "string", "description": "Base64-encoded file content"},
				},
				"required": []string{"path", "content"},
			},
		},
	}
	return map[string]interface{}{"tools": tools}, nil
}

func (s *Server) handleToolsCall(params json.RawMessage) (interface{}, *rpcError) {
	var p struct {
		Name      string                 `json:"name"`
		Arguments map[string]interface{} `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, &rpcError{Code: -32602, Message: "Invalid params"}
	}

	if s.store == nil && p.Name != "search" {
		return nil, &rpcError{Code: -32603, Message: "Store not configured"}
	}

	switch p.Name {
	case "read-file":
		path, ok := p.Arguments["path"].(string)
		if !ok {
			return nil, &rpcError{Code: -32602, Message: "path required"}
		}
		data, etag, err := s.store.ReadFile(path)
		if err != nil {
			return nil, &rpcError{Code: -32603, Message: err.Error()}
		}
		return map[string]interface{}{
			"content": []map[string]interface{}{
				{"type": "text", "text": string(data)},
			},
			"etag": etag,
		}, nil

	case "write-file":
		path, _ := p.Arguments["path"].(string)
		content, _ := p.Arguments["content"].(string)
		ifMatch, _ := p.Arguments["if_match"].(string)
		if path == "" {
			return nil, &rpcError{Code: -32602, Message: "path required"}
		}
		etag, err := s.store.WriteFile(path, []byte(content), ifMatch)
		if err != nil {
			return nil, &rpcError{Code: -32603, Message: err.Error()}
		}
		return map[string]interface{}{
			"content": []map[string]interface{}{
				{"type": "text", "text": "File written successfully"},
			},
			"etag": etag,
		}, nil

	case "create-file":
		path, _ := p.Arguments["path"].(string)
		if path == "" {
			return nil, &rpcError{Code: -32602, Message: "path required"}
		}
		if err := s.store.CreateFile(path); err != nil {
			return nil, &rpcError{Code: -32603, Message: err.Error()}
		}
		return map[string]interface{}{
			"content": []map[string]interface{}{
				{"type": "text", "text": "File created successfully"},
			},
		}, nil

	case "delete-file":
		path, _ := p.Arguments["path"].(string)
		if path == "" {
			return nil, &rpcError{Code: -32602, Message: "path required"}
		}
		if err := s.store.DeleteFile(path); err != nil {
			return nil, &rpcError{Code: -32603, Message: err.Error()}
		}
		return map[string]interface{}{
			"content": []map[string]interface{}{
				{"type": "text", "text": "File deleted successfully"},
			},
		}, nil

	case "list-files":
		dir, _ := p.Arguments["dir"].(string)
		if dir == "" {
			return nil, &rpcError{Code: -32602, Message: "dir required"}
		}
		entries, err := s.store.ListFiles(dir)
		if err != nil {
			return nil, &rpcError{Code: -32603, Message: err.Error()}
		}
		data, _ := json.Marshal(entries)
		return map[string]interface{}{
			"content": []map[string]interface{}{
				{"type": "text", "text": string(data)},
			},
		}, nil

	case "search":
		if s.searcher == nil {
			return nil, &rpcError{Code: -32603, Message: "Searcher not configured"}
		}
		query, _ := p.Arguments["query"].(string)
		scope, _ := p.Arguments["scope"].(string)
		if query == "" {
			return nil, &rpcError{Code: -32602, Message: "query required"}
		}
		if scope == "" {
			scope = "."
		}
		results, err := s.searcher.Search(query, scope)
		if err != nil {
			return nil, &rpcError{Code: -32603, Message: err.Error()}
		}
		data, _ := json.Marshal(results)
		return map[string]interface{}{
			"content": []map[string]interface{}{
				{"type": "text", "text": string(data)},
			},
		}, nil

	case "file-status":
		path, _ := p.Arguments["path"].(string)
		if path == "" {
			return nil, &rpcError{Code: -32602, Message: "path required"}
		}
		locked := s.store.IsLocked(path)
		data, _ := json.Marshal(map[string]interface{}{"locked": locked})
		return map[string]interface{}{
			"content": []map[string]interface{}{
				{"type": "text", "text": string(data)},
			},
		}, nil

	case "upload-file":
		path, _ := p.Arguments["path"].(string)
		content, _ := p.Arguments["content"].(string)
		if path == "" {
			return nil, &rpcError{Code: -32602, Message: "path required"}
		}
		decoded, decodeErr := base64.StdEncoding.DecodeString(content)
		if decodeErr != nil {
			return nil, &rpcError{Code: -32602, Message: "content must be valid base64"}
		}
		_, err := s.store.WriteFile(path, decoded, "")
		if err != nil {
			return nil, &rpcError{Code: -32603, Message: err.Error()}
		}
		return map[string]interface{}{
			"content": []map[string]interface{}{
				{"type": "text", "text": "File uploaded successfully"},
			},
		}, nil

	default:
		return nil, &rpcError{Code: -32601, Message: fmt.Sprintf("Unknown tool: %s", p.Name)}
	}
}
