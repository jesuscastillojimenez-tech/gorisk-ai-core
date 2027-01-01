# GoRisk: a credit risk API in Go

A practice project to learn Go and event-driven backends.

![Dashboard with made-up applications](docs/img/dashboard.png)
<sub>Illustration drawn from the screen's code, with made-up names and amounts.</sub>

**The problem:** an AI model should not approve a loan that breaks the basic rules, or reject a person because it failed.

**The solution:** a fixed rule always comes first, the AI gives a second opinion, and if the AI fails the application waits
for a person. Every step is recorded.

**The result:** a complete backend example that I use to learn. It is not in production.

**Stack:** Go, Gin, GORM, PostgreSQL, MongoDB, Redis, Kafka, Gemini API, React, Docker Compose, Kubernetes manifests.

```mermaid
flowchart LR
  U[React dashboard] --> A[Go API]
  A --> R[Fixed rule: at most 10 monthly incomes]
  R --> G[Gemini]
  A --> P[(PostgreSQL: applications)]
  A --> M[(MongoDB: audit log)]
  A --> C[(Redis: 5 minute cache)]
  A --> K[Kafka: evaluation events]
```

## What to look at

| Topic | Where |
| --- | --- |
| The hard limit lives in code, so no model answer can skip it | `gorisk-ai-core/internal/risk/rules.go` |
| If the AI fails, the application waits for a person instead of being rejected | `gorisk-ai-core/internal/services/ai_service.go` |
| Retries with growing waits when the API is busy | `gorisk-ai-core/internal/services/ai_service.go` |
| Cache-aside reads with Redis | `gorisk-ai-core/internal/handlers/application_handler.go` |

## Run it

You need Docker. `GEMINI_API_KEY` is optional: without it, applications inside the limit stay as `PENDING`.

```bash
docker compose up -d --build
docker exec gorisk-kafka kafka-topics --create --topic risk_evaluations_events --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1
```

- Dashboard: http://localhost:5173
- API health: http://localhost:8080/health

## Tests

```bash
cd gorisk-ai-core && go test ./...
```

## Limits

- It is not production software and has never evaluated a real person. Names and amounts are made up.
- The API has no login, and the Kubernetes files are examples that I have not deployed.

Built by [Jesús Castillo](https://github.com/jesuscastillojimenez-tech).
