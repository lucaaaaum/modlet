---
title: MCP servers
description: Give the agent tools to look up context about what was reported.
---

A report rarely says everything. Is this the user's first offence? Did the seller ship the last ten orders? An MCP server lets the agent ask your platform: modlet connects to it while moderating and offers its tools to the agent, which calls them when it needs more context.

modlet speaks the [Model Context Protocol](https://modelcontextprotocol.io) over Streamable HTTP. Register a server with its endpoint:

```sh
curl http://localhost:8080/ai/mcp \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "forum",
    "description": "Users, posts and moderation history of the forum",
    "url": "https://forum.example.com/mcp"
  }'
```

Then add it to a profile's or a report's `mcp_servers`, by its Id or by its name. A server's name can't change once registered, so clients can rely on it, and it can't be a UUID, which would read as an Id. `GET /ai/mcp` lists the servers.

## Writing the tools

The agent picks tools by their names and descriptions, so describe what each returns and when it helps: "Returns the last 50 posts of a user, newest first" is better than "posts". Read-only tools are the safe choice. modlet moderates; acting on the verdict is your platform's job.

## What the agent did

Every call is recorded with the attempt that made it: the tool, the arguments, whether it succeeded and what it answered (cut to 10000 bytes). `GET /reports/{id}/attempts/{attemptId}` returns them in `mcp_tool_calls`, in the order they started, so you can see what a verdict was based on. A tool that answers with an error fails only that call: the agent sees the error and carries on. A server that can't be reached when the moderation starts fails the attempt, which is retried later; see [Reports](reports.md#attempts-and-failures).
