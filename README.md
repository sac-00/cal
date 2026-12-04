# cal

Backend Go qui expose des métriques organisées par **topic**, avec une interface web
type calendrier GitHub montrant la récurrence des événements.

## Modèle de données

Chaque métrique :

```json
{
  "id": 1,
  "topic": "sport",
  "content": "Course à pied 5km",
  "timestamp": "2025-01-05T10:00:00Z",
  "created_at": "2025-01-05T11:00:00Z"
}
```

La source est le fichier JSON [`data/metrics.json`](data/metrics.json).

## API

| Endpoint | Description |
|---|---|
| `GET /metrics` | Tous les événements |
| `GET /metrics?topic=sport` | Événements d'un topic |
| `GET /metrics?from=2025-01-01&to=2025-03-31` | Événements entre deux dates ( `YYYY-MM-DD` ou RFC3339, bornes incluses) |
| `GET /metrics?meta=1` | Métadonnées seules (sans `content`) |
| `GET /topics` | Liste des topics disponibles |
| `GET /healthz` | Sonde de santé |

## Lancement local

```sh
go build -o cal .
./cal -addr :8080 -data data/metrics.json -web web
```

Puis ouvrir http://localhost:8080 — l'interface sert `/metrics` en direct.

## Interface web

Page statique dans [`web/`](web) : calendrier de contributions façon GitHub (53 semaines),
sélecteur de topic, infobulle par jour et détail des événements au clic.
Elle charge `/metrics` si le backend tourne, sinon `data/metrics.json` (GitHub Pages).

## Déploiement CD (GitHub Pages)

À chaque push sur `main`, le workflow [`.github/workflows/pages.yml`](.github/workflows/pages.yml) :

1. build le backend et exécute les tests ;
2. assemble le site statique (`web/` + `data/`) ;
3. le déploie sur GitHub Pages via `actions/deploy-pages`.

Activer **Settings → Pages → Source: GitHub Actions** sur le dépôt.
