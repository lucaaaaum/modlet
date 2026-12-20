---
title: Introduction
description: Ce qu’est modlet et comment un signalement devient un verdict.
---

Du suffixe *-let* du moyen anglais, un *modlet* est un petit modérateur. C’est une API HTTP qui modère du contenu avec un agent LLM : toute plateforme capable de faire un appel HTTPS peut s’en servir.

## Comment ça marche

1. Votre plateforme enregistre un **signalement** avec `POST /reports` : le contenu signalé, dans le format JSON où la plateforme le stocke déjà, et la configuration qui le modère.
2. modlet répond `201 Created` immédiatement, avec le signalement `pending`, et met sa modération en file d’attente.
3. Un agent LLM lit le signalement. Si vous avez enregistré des **serveurs MCP**, il peut appeler leurs outils pour chercher du contexte, comme l’historique de l’utilisateur ou l’annonce signalée.
4. modlet enregistre le verdict de l’agent sous forme d’**avis** et prévient votre plateforme par un **webhook** signé, ou la plateforme le lit avec `GET /reports/{id}` et `GET /reviews`.

Un avis dit si le signalement est fondé :

| Verdict        | Signification                                                          |
| -------------- | ---------------------------------------------------------------------- |
| `positive`     | Le signalement est fondé : le contenu enfreint les règles.             |
| `negative`     | Le signalement n’est pas fondé : le contenu est correct.               |
| `inconclusive` | L’agent n’a pas pu trancher, même après avoir consulté ses outils.     |

Ce que votre plateforme fait du verdict (retirer une publication, suspendre un compte, le confier à un humain) la regarde. modlet ne fait que modérer.

## Les éléments

| Ressource       | Ce qu’elle contient                                       | Page                                    |
| --------------- | --------------------------------------------------------- | --------------------------------------- |
| `/ai/providers` | Comptes sur des API de LLM et leurs clés                  | [Fournisseurs](providers.md)            |
| `/ai/profiles`  | Configurations de modération nommées                      | [Profils](profiles.md)                  |
| `/ai/mcp`       | Serveurs MCP que l’agent peut consulter                   | [Serveurs MCP](mcp-servers.md)          |
| `/reports`      | Signalements à modérer, et les tentatives de les modérer  | [Signalements](reports.md)              |
| `/reviews`      | Les verdicts                                              | [Avis](reviews.md)                      |
| `/webhooks`     | Endpoints prévenus quand un signalement est examiné ou échoue | [Webhooks](webhooks.md)             |
| `/tokens`       | Jetons d’API                                              | [Authentification](authentication.md)   |
| `/groups`       | Groupes de permissions des jetons | [Authentification](authentication.md#groupes-de-permissions) |

Commencez par [Premiers pas](getting-started.md), qui lance modlet et modère un premier signalement. Pendant que l’API tourne, sa référence complète se trouve à `/docs`, et la spécification OpenAPI à `/openapi.json` (ou `/openapi.yaml`).

Bloqué, ou vous avez trouvé un bug ? Voir [Support et bugs](support.md).
