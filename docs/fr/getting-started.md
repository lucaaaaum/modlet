---
title: Premiers pas
description: Lancez modlet, émettez un jeton et modérez un premier signalement.
---

Cette page lance modlet sur votre machine et modère un signalement de bout en bout.

## 1. Récupérez le binaire

Téléchargez le binaire de votre système depuis la [dernière version](https://github.com/lucaaaaum/modlet/releases/latest) (`x86_64-linux` ou `aarch64-linux`), ou compilez-le depuis les sources :

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

Sous NixOS, utilisez plutôt le module ; voir [Configuration](configuration.md#sous-nixos).

## 2. Démarrez-le

modlet a besoin d’une base PostgreSQL. Il crée et migre son schéma lui-même au démarrage.

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

`MODLET_ENCRYPTION_KEY` chiffre les clés d’API des fournisseurs dans la base de données. Générez-la une fois, avec `openssl rand -base64 32`, et conservez-la : les clés chiffrées avec elle ne peuvent pas être lues avec une autre.

L’API écoute sur le port `8080`. `GET /ping` ne demande pas de jeton et indique qu’elle tourne. [Configuration](configuration.md) liste les autres réglages.

## 3. Émettez un jeton

Toutes les autres requêtes demandent un jeton d’API. L’API ne peut pas émettre le premier sans jeton, alors le binaire l’émet directement dans la base :

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Il affiche le jeton une seule fois. Conservez-le : modlet n’en garde que le hash. Il appartient au groupe `administrator`, qui peut tout faire ; donnez à vos plateformes des jetons de [groupes](authentication.md#groupes-de-permissions) plus restreints.

```sh
export MODLET_TOKEN='modlet_…'
```

## 4. Enregistrez un fournisseur

Un fournisseur est un compte sur une API de LLM. Son `name` préfixe les modèles que vous choisirez ensuite.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

Voir [Fournisseurs](providers.md) pour les autres types, dont Ollama et tout serveur compatible avec OpenAI.

## 5. Enregistrez un signalement

Un signalement porte le contenu signalé dans `payload`, sous n’importe quelle forme, et la configuration qui le modère. Ici, la configuration est donnée en ligne, et demande à l’agent d’expliquer son verdict dans une `explanation` ; pour ce que vous enregistrez plus d’une fois, créez un [profil](profiles.md) et envoyez son Id.

```sh
curl http://localhost:8080/reports \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "configuration": {
      "model": "openai/gpt-5",
      "extra_review_schema": {
        "type": "object",
        "properties": {
          "explanation": { "type": "string", "description": "Pourquoi vous êtes arrivé à ce verdict, en une ou deux phrases" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "Personne ne veut de toi ici. Déconnecte-toi et ne reviens jamais."
    }
  }'
```

La réponse est le signalement, `pending` :

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## 6. Lisez le verdict

Quand l’agent a terminé, le signalement passe à `reviewed`, et son avis contient le verdict :

```sh
curl "http://localhost:8080/reviews?report_id=019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04" \
  -H "Authorization: Bearer $MODLET_TOKEN"
```

```json
{
  "total_count": 1,
  "items": [
    {
      "status": "positive",
      "extra": {
        "explanation": "Le commentaire vise un utilisateur avec hostilité et rien d’autre : c’est du harcèlement."
      },
      …
    }
  ]
}
```

Le verdict est toujours là ; l’`explanation` est là parce que le signalement l’a demandée. Tout champ dont votre plateforme a besoin se demande de la même façon ; voir [Avis](reviews.md#champs-supplémentaires).

Interroger l’API régulièrement fonctionne, mais une plateforme préfère généralement être prévenue : enregistrez un [webhook](webhooks.md) et ajoutez-le aux `webhooks` du signalement.
