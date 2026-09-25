# MCP integration guide

Synthetic reference for the demo corpus

## Purpose

Model Context Protocol gives an external client a structured way to discover tools and retrieve knowledge. EKB exposes file operations and ranked search through a local stdio process.

## Connection

Build the EKB server, create an API token in the web interface, and configure the client to launch the server in MCP mode. Set EKB_API_KEY, DATA_DIR, and DB_PATH in that process environment. Use absolute paths for both storage locations.

## Retrieval workflow

Search for a topic, inspect the returned source path and line reference, then read the full file. Cite the source in the final answer. Scope demo queries to spaces/engineering/notes to search the sample team.

## Boundary

The stdio adapter permits the connected identity's private directory, shared directory, and team spaces. Team memberships are read when the process starts. Restart the MCP process after changing access. Consult the repository MCP documentation before connecting production data.
