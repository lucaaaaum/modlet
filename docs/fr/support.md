---
title: Support et bugs
description: Où demander de l’aide, signaler un bug ou proposer une fonctionnalité.
---

Tout passe par les [issues de modlet sur GitHub](https://github.com/lucaaaaum/modlet/issues) : questions, bugs et idées. Quelqu’un a peut-être déjà rencontré le même problème, alors cherchez d’abord dans les [issues ouvertes et fermées](https://github.com/lucaaaaum/modlet/issues?q=is%3Aissue) ; si rien ne correspond, [ouvrez-en une nouvelle](https://github.com/lucaaaaum/modlet/issues/new).

## Demander de l’aide

Si quelque chose dans ces pages n’est pas clair, ou si modlet ne fait pas ce que vous attendiez, ouvrez une issue en expliquant ce que vous essayez de faire, ce que vous avez fait et ce qui s’est passé. Une question à laquelle la documentation aurait dû répondre est un bug de la documentation, et il est corrigé lui aussi.

## Signaler un bug

Un bug reproductible est un bug corrigé. Indiquez :

- **La version** : la sortie de `modlet version`, ou la version que vous avez téléchargée.
- **Comment il tourne** : le binaire, le module NixOS ou une compilation depuis les sources, et la version de PostgreSQL.
- **Ce que vous avez fait** : la requête, avec son corps, ou les étapes qui mènent au problème.
- **Ce qui s’est passé**, et ce que vous attendiez à la place.
- **Ce qu’a dit modlet** : la réponse, les lignes de son journal autour du problème et, pour une modération qui a mal tourné, les tentatives du signalement (`GET /reports/{id}/attempts/{attemptId}`), dont `error` et `mcp_tool_calls` disent souvent pourquoi.

**Ne publiez jamais de secrets.** Retirez les clés d’API, les jetons (`modlet_…`), les secrets de webhook (`whsec_…`) et les mots de passe de base de données de tout ce que vous collez, et remplacez les données personnelles des payloads par des valeurs inventées.

## Proposer une fonctionnalité

Ouvrez une issue décrivant le problème à résoudre, pas seulement la solution : ce dont votre plateforme a besoin, et pourquoi ce que fait modlet aujourd’hui ne suffit pas. La [feuille de route](https://github.com/lucaaaaum/modlet/blob/main/ROADMAP.md) liste ce qui est déjà prévu.

## Failles de sécurité

Ne décrivez pas une faille dans une issue publique, où n’importe qui peut la lire avant qu’elle soit corrigée. [Signalez-la plutôt en privé](https://github.com/lucaaaaum/modlet/security/advisories/new), avec le bouton **Report a vulnerability** de l’[onglet Security](https://github.com/lucaaaaum/modlet/security) du dépôt : seuls les mainteneurs la voient, et vous pouvez y suivre la correction.
