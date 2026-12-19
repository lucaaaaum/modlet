---
title: Suporte e bugs
description: Onde pedir ajuda, reportar um bug ou sugerir uma funcionalidade.
---

Tudo passa pelas [issues do modlet no GitHub](https://github.com/lucaaaaum/modlet/issues): dúvidas, bugs e ideias. Outra pessoa pode já ter passado pelo mesmo, então procure primeiro nas [issues abertas e fechadas](https://github.com/lucaaaaum/modlet/issues?q=is%3Aissue); se nada bater, [abra uma nova](https://github.com/lucaaaaum/modlet/issues/new).

## Pedindo ajuda

Se algo nestas páginas não está claro, ou o modlet não faz o que você esperava, abra uma issue dizendo o que você está tentando fazer, o que fez e o que aconteceu. Uma dúvida que a documentação deveria ter respondido é um bug da documentação, e ele também é corrigido.

## Reportando um bug

Um bug que pode ser reproduzido é corrigido. Inclua:

- **A versão**: a saída de `modlet version`, ou a release que você baixou.
- **Como ele roda**: o binário, o módulo do NixOS ou uma compilação a partir do código, e a versão do PostgreSQL.
- **O que você fez**: a requisição, com o corpo, ou os passos que levam ao problema.
- **O que aconteceu**, e o que você esperava.
- **O que o modlet disse**: a resposta, as linhas do log em volta do problema e, para uma moderação que deu errado, as tentativas do report (`GET /reports/{id}/attempts/{attemptId}`), cujos `error` e `mcp_tool_calls` geralmente dizem por quê.

**Nunca publique segredos.** Tire chaves de API, tokens (`modlet_…`), segredos de webhook (`whsec_…`) e senhas do banco de tudo o que você colar, e troque dados pessoais nos payloads dos reports por valores inventados.

## Sugerindo uma funcionalidade

Abra uma issue descrevendo o problema que você quer resolver, não só a solução: o que a sua plataforma precisa, e por que o que o modlet faz hoje não basta. O [roadmap](https://github.com/lucaaaaum/modlet/blob/main/ROADMAP.md) lista o que já está planejado.

## Vulnerabilidades de segurança

Não descreva uma vulnerabilidade numa issue pública, onde qualquer pessoa pode lê-la antes de ser corrigida. Em vez disso, [reporte-a em particular](https://github.com/lucaaaaum/modlet/security/advisories/new), pelo botão **Report a vulnerability** na [aba Security](https://github.com/lucaaaaum/modlet/security) do repositório: só os mantenedores a veem, e você acompanha a correção por lá.
