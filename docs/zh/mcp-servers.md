---
title: MCP 服务器
description: 为智能体提供工具，查找与被举报内容相关的上下文。
---

一条举报很少能说明一切。这是该用户第一次违规吗？卖家最近十个订单都发货了吗？MCP 服务器让智能体可以向你的平台提问：modlet 在审核时连接它，把它的工具提供给智能体，智能体需要更多上下文时就会调用这些工具。

modlet 通过 Streamable HTTP 使用 [Model Context Protocol](https://modelcontextprotocol.io)。用服务器的端点注册它：

```sh
curl http://localhost:8080/ai/mcp \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "forum",
    "description": "论坛的用户、帖子和审核历史",
    "url": "https://forum.example.com/mcp"
  }'
```

然后通过 Id 或名称把它加入配置档案或举报的 `mcp_servers`。服务器注册后名称不能更改，所以客户端可以依赖它；名称也不能是 UUID，否则会被当作 Id。`GET /ai/mcp` 列出所有服务器。

## 编写工具

智能体根据名称和描述来选择工具，所以请写清楚每个工具返回什么、什么时候有用："返回某个用户最近的 50 条帖子，按时间从新到旧"比"帖子"好得多。只读工具是稳妥的选择。modlet 只负责审核，根据裁决采取行动是你的平台的工作。

## 智能体做了什么

每次调用都会和发起它的尝试一起记录下来：工具、参数、是否成功，以及工具的回答（截断到 10000 字节）。`GET /reports/{id}/attempts/{attemptId}` 在 `mcp_tool_calls` 中按开始顺序返回这些调用，让你看到裁决的依据。

工具返回错误时，只有这一次调用失败：智能体会看到错误并继续。审核开始时无法连接的服务器会导致本次尝试失败，稍后会重试；见[举报](reports.md#尝试与失败)。
