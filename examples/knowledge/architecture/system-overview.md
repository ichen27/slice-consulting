# Engineering knowledge architecture

This fictional workspace demonstrates an enterprise knowledge layer. All names, services, incidents, and thresholds are examples, not a production deployment.

## Components

The Atlas service accepts HTTP requests. A Go API coordinates Markdown files, SQLite metadata, and ranked document retrieval. Browser clients inspect source documents; external agents connect through MCP.

## Data flow

1. Capture a decision or runbook as Markdown.
2. Organize documents in a team workspace.
3. Retrieve the relevant passage with its source path and line number.
4. Read the complete source before changing a system.

The database owns identities and space membership. The file store owns note contents. See [[../decisions/markdown-storage]] and [[../runbooks/deployment-rollback]].

## Operating principle

The knowledge base is the record of context. An AI answer is an interpretation of that record and should include a verifiable source.
