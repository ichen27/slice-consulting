# A real local walkthrough

Run `make demo`, open [127.0.0.1:8096](http://127.0.0.1:8096), and choose **Local demo login**. The demo requires no model key or external account.

1. Inspect the Engineering and Developer notes workspaces.
2. Search `deployment rollback` from the overview. Results come from the running Go API.
3. Open `deployment-rollback.md`. The source viewer shows original Markdown, its path, and the search result's line reference.
4. Open Engineering, select a runbook, and inspect the rich text editor.
5. Toggle Graph to explore links among the eight synthetic documents.
6. Open API access to create a token for [MCP](mcp.md).

## Captured application

These images are screenshots of the actual application, served locally on the Mac mini with `examples/knowledge/`. No customer data, invented dashboard values, or generated interface mockups appear in them. The capture viewport was 1440 × 1000; the narrow overview was checked at 390 × 844.

![EKB workspace overview](media/workspace.png)

![Actual search results with source paths](media/search.png)

![Original Markdown source](media/source.png)

![Markdown note in the browser editor](media/editor.png)

![Knowledge graph from the synthetic corpus](media/graph.png)

## Short recording

![Search and source-inspection walkthrough](media/walkthrough.gif)

[Watch the MP4 recording](media/walkthrough.mp4). The 47-second browser capture is accelerated 2.5× to approximately 19 seconds; it shows real interactions with the running app. No screens were composited or fabricated.

## Capture again

Use any browser capture tool against the locally running demo. For example, with Playwright CLI installed:

```sh
playwright-cli open http://127.0.0.1:8096
playwright-cli resize 1440 1000
playwright-cli snapshot
# Click the Local demo login link using its current snapshot reference.
playwright-cli screenshot --filename docs/media/workspace.png
playwright-cli video-start docs/media/walkthrough.webm --size 1440x1000
# Search and inspect a result using current snapshot references.
playwright-cli video-stop
```

Do not record API token values, OAuth callbacks, or real customer documents. When changing sample content, update `examples/knowledge/` and use a new demo directory or deliberately update only the affected synthetic file; rerunning the demo preserves existing edits.

The overview is responsive. The older rich text and graph surfaces are designed primarily for desktop use. The graph is a navigational view of document relationships; it is not an independent measure of answer quality.
