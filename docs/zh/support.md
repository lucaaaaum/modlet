---
title: 支持与问题反馈
description: 在哪里寻求帮助、报告 bug 或提出功能建议。
---

一切都通过 [modlet 的 GitHub issues](https://github.com/lucaaaaum/modlet/issues) 进行：问题、bug 和想法都一样。也许别人已经遇到过同样的情况，所以请先搜索[已开启和已关闭的 issues](https://github.com/lucaaaaum/modlet/issues?q=is%3Aissue)；如果没有找到，再[新建一个](https://github.com/lucaaaaum/modlet/issues/new)。

## 寻求帮助

如果这些页面中有不清楚的地方，或者 modlet 的行为与你的预期不符，请新建一个 issue，说明你想做什么、你做了什么，以及发生了什么。文档本该回答却没有回答的问题，就是文档的 bug，同样会被修复。

## 报告 bug

能复现的 bug 就能修复。请附上：

- **版本**：`modlet version` 的输出，或你下载的版本。
- **运行方式**：二进制文件、NixOS 模块还是从源码构建，以及 PostgreSQL 的版本。
- **你做了什么**：请求及其请求体，或导致问题的步骤。
- **发生了什么**，以及你期望的结果。
- **modlet 的反馈**：响应、问题前后的日志，以及（如果是审核出了问题）举报的尝试记录（`GET /reports/{id}/attempts/{attemptId}`），其中的 `error` 和 `mcp_tool_calls` 通常能说明原因。

**绝不要公开密钥。** 在粘贴任何内容之前，删除其中的 API 密钥、令牌（`modlet_…`）、Webhook 密钥（`whsec_…`）和数据库密码，并把举报 payload 中的个人数据换成虚构的值。

## 提出功能建议

新建一个 issue，描述你想解决的问题，而不只是解决方案：你的平台需要什么，以及为什么 modlet 目前的功能不够用。[路线图](https://github.com/lucaaaaum/modlet/blob/main/ROADMAP.md)列出了已经计划的内容。

## 安全漏洞

不要在公开的 issue 中描述漏洞，因为在修复之前任何人都能看到。请改为通过仓库 [Security 标签页](https://github.com/lucaaaaum/modlet/security)中的 **Report a vulnerability** 按钮[私下报告](https://github.com/lucaaaaum/modlet/security/advisories/new)：只有维护者能看到它，你也可以在那里跟进修复进度。
