---
title: Webhooks
description: Soyez prévenu quand un signalement est examiné ou échoue, et vérifiez que c’était bien modlet.
---

Plutôt que d’interroger l’API régulièrement, enregistrez un endpoint de votre plateforme comme webhook : modlet lui envoie un POST quand un signalement est examiné ou échoue.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

L’`url` doit utiliser `https`, ou `http` sur la machine locale. La réponse porte le `secret` du webhook, qui signe chaque livraison. Il n’est affiché qu’à ce moment-là : conservez-le.

Ajoutez ensuite l’Id du webhook aux `webhooks` d’un profil ou d’un signalement. Seuls les webhooks de la configuration d’un signalement sont prévenus à son sujet.

## Événements

| Événement         | Quand                                    | `data`                |
| ----------------- | ---------------------------------------- | --------------------- |
| `report.reviewed` | L’agent a rendu un verdict.              | `report` et `review`  |
| `report.failed`   | La modération a abandonné le signalement. | `report`             |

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

`report` et `review` ont la même forme que dans l’API.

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

## Modifier un webhook

- `PATCH /webhooks/{id}` modifie `url`, `description` et `status`. Un webhook `inactive` ne reçoit rien, pas même les événements des signalements enregistrés pendant qu’il était actif.
- `POST /webhooks/{id}/rotate-secret` émet un nouveau secret et le renvoie. L’ancien cesse aussitôt de signer, nouvelles tentatives comprises : mettez votre plateforme à jour juste après.
