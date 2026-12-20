---
title: 简介
description: modlet 是什么，以及一条举报如何变成裁决。
---

*modlet* 取自中古英语后缀 *-let*，意思是"小小的审核员"。它是一个用 LLM 智能体审核内容的 HTTP API，任何能发起 HTTPS 请求的平台都能使用它。

## 工作原理

1. 你的平台通过 `POST /reports` 提交一条**举报**：被举报的内容（使用平台现有的 JSON 格式），以及审核它所用的配置。
2. modlet 立即返回 `201 Created`，举报状态为 `pending`，并将审核任务放入队列。
3. 一个 LLM 智能体读取这条举报。如果你注册了 **MCP 服务器**，它可以调用其中的工具来查找上下文，例如用户的历史记录或被举报的商品。
4. modlet 将智能体的裁决保存为一条**审查**，并通过签名的 **Webhook** 通知你的平台；平台也可以通过 `GET /reports/{id}` 和 `GET /reviews` 读取。

审查会说明这条举报是否成立：

| 裁决           | 含义                                         |
| -------------- | -------------------------------------------- |
| `positive`     | 举报成立：内容违反了规则。                   |
| `negative`     | 举报不成立：内容没有问题。                   |
| `inconclusive` | 即使查询了工具，智能体也无法做出判断。       |

平台如何处理裁决（删除帖子、封禁账号、转交人工）由平台自己决定。modlet 只负责审核。

## 组成部分

| 资源            | 内容                                   | 页面                           |
| --------------- | -------------------------------------- | ------------------------------ |
| `/ai/providers` | LLM API 的账号及其密钥                 | [服务商](providers.md)         |
| `/ai/profiles`  | 命名的审核配置                         | [配置档案](profiles.md)        |
| `/ai/mcp`       | 智能体可以查询的 MCP 服务器            | [MCP 服务器](mcp-servers.md)   |
| `/reports`      | 待审核的举报，以及每次审核的尝试       | [举报](reports.md)             |
| `/reviews`      | 裁决                                   | [审查](reviews.md)             |
| `/webhooks`     | 举报被审查或失败时收到通知的端点       | [Webhook](webhooks.md)         |
| `/tokens`       | API 令牌                               | [认证](authentication.md)      |
| `/groups`       | 令牌的权限组 | [认证](authentication.md#权限组) |

从[快速上手](getting-started.md)开始，它会运行 modlet 并审核第一条举报。API 运行时，完整的接口参考位于 `/docs`，OpenAPI 规范位于 `/openapi.json`（或 `/openapi.yaml`）。

遇到困难或发现了 bug？请看[支持与问题反馈](support.md)。
