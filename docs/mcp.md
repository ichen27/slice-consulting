# Connect an MCP client

EKB implements JSON-RPC MCP over standard input/output. The client launches a local server process against an existing EKB database and data directory. This is not an HTTP MCP endpoint.

## Setup

1. Run `make demo` or start a configured EKB instance.
2. In the web overview, open **API access** and create a token. Store the token in your client's secret configuration; do not commit it.
3. Build the server with `make build`.
4. Configure your MCP client with the executable, `mcp` argument, and environment below. Replace the paths with absolute paths on the machine that runs the client.

```json
{
  "mcpServers": {
    "ekb": {
      "command": "/absolute/path/enterprise-knowledge-base-system/bin/ekb-server",
      "args": ["mcp"],
      "env": {
        "EKB_API_KEY": "YOUR_EKB_API_TOKEN",
        "DATA_DIR": "/absolute/path/enterprise-knowledge-base-system/.demo/data",
        "DB_PATH": "/absolute/path/enterprise-knowledge-base-system/.demo/ekb.db"
      }
    }
  }
}
```

The old `SLICE_API_KEY` variable remains a compatibility alias. The token resolves to an EKB identity. That identity's private, shared, and member-space roots determine accessible documents. Restart the process after changing access or rotating credentials.

## Available tools

| Tool | Inputs | Behavior |
| --- | --- | --- |
| `search` | `query`, optional `scope` | Ranked matches with source path, snippet, line, score |
| `read-file` | `path` | Source text and ETag |
| `list-files` | `dir` | Directory entries |
| `create-file` | `path` | Create an empty document |
| `write-file` | `path`, `content`, optional `if_match` | Update content; pass the read ETag to detect conflicts |
| `delete-file` | `path` | Remove a document |
| `file-status` | `path` | Inspect the document lock status |
| `upload-file` | `path`, base64 `content` | Upload content using the file store |

## A retrieval-first interaction

Ask the client: “Search the Engineering notes for the deployment rollback procedure, read the original document, and explain the database migration caution with its source.”

The underlying search call is:

```json
{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search","arguments":{"query":"deployment rollback","scope":"spaces/engineering/notes"}}}
```

Follow with `read-file` for the returned path. Use the original file as evidence. For an update, read first and pass its ETag as `if_match`; handle conflicts by reconciling against the latest content.

## Limitations

The adapter currently snapshots team membership at process startup. Token revocation prevents a new process from starting, but does not terminate a process already authenticated. Treat an MCP process as a local session and restart it when permissions change. Client support for local stdio servers and secret configuration varies.
