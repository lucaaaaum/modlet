---
title: Servidores MCP
description: Dê ao agente ferramentas para buscar contexto sobre o que foi denunciado.
---

Um report raramente diz tudo. É a primeira infração do usuário? O vendedor entregou os últimos dez pedidos? Um servidor MCP deixa o agente perguntar à sua plataforma: o modlet se conecta a ele durante a moderação e oferece as ferramentas dele ao agente, que as chama quando precisa de mais contexto.

O modlet fala o [Model Context Protocol](https://modelcontextprotocol.io) sobre Streamable HTTP. Registre um servidor com o endpoint dele:

```sh
curl http://localhost:8080/ai/mcp \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "forum",
    "description": "Usuários, posts e histórico de moderação do fórum",
    "url": "https://forum.example.com/mcp"
  }'
```

Depois, adicione-o aos `mcp_servers` de um perfil ou de um report, pelo Id ou pelo nome. O nome de um servidor não muda depois de registrado, então os clientes podem contar com ele, e não pode ser um UUID, que seria lido como Id. `GET /ai/mcp` lista os servidores.

## Escrevendo as ferramentas

O agente escolhe as ferramentas pelo nome e pela descrição, então descreva o que cada uma devolve e quando ajuda: "Devolve os últimos 50 posts de um usuário, do mais recente para o mais antigo" é melhor que "posts". Ferramentas só de leitura são a escolha segura. O modlet modera; agir sobre o veredito é trabalho da sua plataforma.

## O que o agente fez

Cada chamada fica registrada com a tentativa que a fez: a ferramenta, os argumentos, se deu certo e o que ela respondeu (cortado em 10000 bytes). `GET /reports/{id}/attempts/{attemptId}` as devolve em `mcp_tool_calls`, na ordem em que começaram, para você ver em que um veredito se baseou.

Uma ferramenta que responde com erro faz falhar só aquela chamada: o agente vê o erro e segue em frente. Um servidor que não pode ser alcançado quando a moderação começa faz a tentativa falhar, e ela é repetida depois; veja [Reports](reports.md#tentativas-e-falhas).
