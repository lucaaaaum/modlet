---
title: Serveurs MCP
description: Donnez à l’agent des outils pour chercher du contexte sur ce qui a été signalé.
---

Un signalement dit rarement tout. Est-ce la première infraction de l’utilisateur ? Le vendeur a-t-il livré ses dix dernières commandes ? Un serveur MCP permet à l’agent de poser la question à votre plateforme : modlet s’y connecte pendant la modération et propose ses outils à l’agent, qui les appelle quand il lui faut plus de contexte.

modlet parle le [Model Context Protocol](https://modelcontextprotocol.io) en Streamable HTTP. Enregistrez un serveur avec son endpoint :

```sh
curl http://localhost:8080/ai/mcp \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "forum",
    "description": "Utilisateurs, messages et historique de modération du forum",
    "url": "https://forum.example.com/mcp"
  }'
```

Ajoutez-le ensuite aux `mcp_servers` d’un profil ou d’un signalement, par son Id ou par son nom. Le nom d’un serveur ne change plus une fois enregistré, les clients peuvent donc s’y fier, et il ne peut pas être un UUID, qui se lirait comme un Id. `GET /ai/mcp` liste les serveurs.

## Écrire les outils

L’agent choisit les outils d’après leur nom et leur description : décrivez donc ce que chacun renvoie et quand il est utile. « Renvoie les 50 derniers messages d’un utilisateur, du plus récent au plus ancien » vaut mieux que « messages ». Les outils en lecture seule sont le choix sûr. modlet modère ; agir sur le verdict est le travail de votre plateforme.

## Ce qu’a fait l’agent

Chaque appel est enregistré avec la tentative qui l’a fait : l’outil, les arguments, s’il a réussi et ce qu’il a répondu (tronqué à 10000 octets). `GET /reports/{id}/attempts/{attemptId}` les renvoie dans `mcp_tool_calls`, dans l’ordre où ils ont commencé, pour que vous voyiez sur quoi un verdict s’est fondé.

Un outil qui répond par une erreur fait échouer ce seul appel : l’agent voit l’erreur et continue. Un serveur injoignable au début de la modération fait échouer la tentative, qui est relancée plus tard ; voir [Signalements](reports.md#tentatives-et-échecs).
