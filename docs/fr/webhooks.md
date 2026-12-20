---
title: Webhooks
description: Soyez averti de ce qui arrive aux signalements, et vérifiez que c’était modlet.
---

Au lieu d’interroger régulièrement, enregistrez un endpoint de votre plateforme comme webhook, et modlet lui envoie un POST quand quelque chose arrive à un signalement : il est enregistré, examiné, échoue, et plus encore.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

L’`url` doit utiliser `https`, ou `http` sur la machine locale. La réponse porte le `secret` du webhook, qui signe chaque livraison. Il n’est affiché qu’à ce moment-là : conservez-le.

Ajoutez ensuite l’Id du webhook aux `webhooks` d’un profil ou d’un signalement, et il est averti de ces signalements. Ou créez-le avec `"global": true` pour être averti de tous les signalements, comme le ferait un tableau de bord. Un webhook global ne peut pas être ajouté à un profil ni à un signalement, et les profils auxquels il a été ajouté avant de devenir global le gardent, sans que rien ne lui parvienne deux fois.

## Événements

| Événement | Quand | `data` |
| --- | --- | --- |
| `report.registered` | Le signalement a été enregistré. | `report` |
| `report.reviewed` | L’agent a rendu un verdict. | `report` et `review` |
| `report.failed` | La modération a abandonné le signalement. | `report` |
| `report.canceled` | Le signalement a été annulé. | `report` |
| `report.reprocessed` | Le signalement est repassé à `pending`. | `report` |
| `attempt.finished` | Une tentative s’est terminée, réussie ou échouée. | `report` et `attempt` |
| `tool_call.finished` | L’agent a appelé un outil MCP. Averti à la fin de sa tentative, avant `attempt.finished`. | `report`, `attempt` et `tool_call` |

Un webhook reçoit `report.reviewed` et `report.failed`, sauf s’il choisit ses `events` à sa création ou à sa modification, comme `"events": ["attempt.finished", "tool_call.finished"]`.

```json
{
  "type": "report.reviewed",
  "timestamp": "2026-12-19T18:32:04Z",
  "data": {
    "report": { "id": "019f3b01-…", "status": "reviewed", "payload": { … }, … },
    "review": { "status": "positive", "extra": { "action": "remove_and_suspend" }, … }
  }
}
```

`report`, `review`, `attempt` et `tool_call` ont les mêmes formes que dans l’API.

## Vérifier une livraison

Les livraisons suivent [Standard Webhooks](https://www.standardwebhooks.com) : ses bibliothèques les vérifient dans la plupart des langages. Chacune porte trois en-têtes :

| En-tête             | Valeur                                                                           |
| ------------------- | -------------------------------------------------------------------------------- |
| `webhook-id`        | L’Id de l’événement, identique à chaque nouvelle tentative : servez-vous-en pour ignorer les doublons. |
| `webhook-timestamp` | Le moment de l’envoi, en secondes Unix : refusez les anciennes pour empêcher les rejeux. |
| `webhook-signature` | `v1,` suivi d’un HMAC-SHA256, en base64, de `{id}.{timestamp}.{body}`.           |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

Vérifiez le corps brut, avant de l’analyser : la signature porte sur les octets exacts envoyés par modlet.

## Nouvelles tentatives

Répondez par n’importe quel `2xx` pour accepter une livraison. Toute autre réponse, un délai dépassé (15 secondes) ou une redirection, que modlet ne suit pas, la fait échouer, et elle est relancée avec un délai croissant. Chaque webhook reçoit sa propre livraison : un endpoint en panne ne retarde aucun autre.

## Historique des livraisons

modlet enregistre chaque livraison et chaque tentative de l’envoyer, pour que vous puissiez vérifier qu’un événement a bien atteint votre plateforme.

- `GET /webhooks/{id}/deliveries` liste les livraisons d’un webhook, de la plus récente à la plus ancienne. Filtrez-les avec `status` et `report_id`.
- `GET /webhooks/{id}/deliveries/{deliveryId}` ajoute le `body` tel qu’il a été envoyé et ses `attempts`, chacune avec le `response_status` renvoyé par votre endpoint (absent quand rien n’est revenu, comme lors d’un délai dépassé) et, en cas d’échec, l’`error`.

Le `status` d’une livraison est l’un de ceux-ci :

| Statut      | Signification                                                  |
| ----------- | -------------------------------------------------------------- |
| `pending`   | Pas encore livrée ; modlet continue d’essayer.                 |
| `succeeded` | Votre endpoint l’a acceptée.                                   |
| `failed`    | modlet a abandonné après sa dernière tentative.                |
| `skipped`   | Le webhook était `inactive` quand son tour est venu.           |

## Modifier un webhook

- `PATCH /webhooks/{id}` modifie l’`url`, la `description`, le `status`, `global` et `events` ; un `events` vide rétablit les deux par défaut. Un webhook `inactive` ne reçoit rien, pas même les événements des signalements enregistrés pendant qu’il était actif.
- `POST /webhooks/{id}/rotate-secret` émet un nouveau secret et le renvoie. L’ancien cesse aussitôt de signer, nouvelles tentatives comprises : mettez votre plateforme à jour juste après.
