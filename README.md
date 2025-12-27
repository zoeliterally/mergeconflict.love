# mergeconflict.love

Private Website für Zoe & Michael - eine kleine nerdige Visitenkarte.

## Über das Projekt

Eine minimalistisch gestaltete Website mit Git-Merge-Conflict-Theme, die als digitale Visitenkarte dient.

## Tech Stack

- **Go 1.23** - Backend-Server
- **Docker** - Containerisierung
- **Traefik** - Reverse Proxy & Load Balancer
- **Alpine Linux** - Minimales Base Image

## Lokale Entwicklung

### Voraussetzungen

- Go 1.23 oder höher
- Docker & Docker Compose

### Lokal starten

```bash
# Server direkt starten
go run main.go

# Oder mit Docker Compose
docker compose up --build
```

Der Server läuft dann auf `http://localhost:8080`.

## Docker

### Build

```bash
docker compose build
```

### Start

```bash
docker compose up -d
```

### Logs

```bash
docker compose logs -f
```

### Healthcheck

Der Container hat einen aggressiven Healthcheck konfiguriert:
- **Interval**: 5 Sekunden
- **Timeout**: 2 Sekunden
- **Start Period**: 3 Sekunden
- **Retries**: 2

## Deployment

Das Projekt ist für den Einsatz mit Traefik konfiguriert:

- Domain: `mergeconflict.love`
- Port: `8080`
- TLS: Automatisch via Traefik CertResolver
- Network: `traefik_net` (extern)

## Projektstruktur

```
.
├── main.go              # Go HTTP Server
├── Dockerfile           # Multi-stage Docker Build
├── docker-compose.yml   # Docker Compose Konfiguration
├── go.mod              # Go Module Definition
└── README.md           # Diese Datei
```

## Lizenz

Privat - Alle Rechte vorbehalten.

