# VoltPM — Ultra-Fast Project & Portfolio Management

Electric utility capital project portfolio management platform built for speed.
Dramatically faster than MS Planner / SharePoint / OpenProject.

## Quick Start

```bash
cp .env.example .env
make dev          # Start all services
make seed         # Load sample data
open http://localhost:5173
```

## Architecture

```
SvelteKit (SSR) → Go/Fiber Gateway → gRPC → Go Services → PostgreSQL + Redis
                                                         → NATS JetStream
```

| Component | Tech | Port |
|-----------|------|------|
| Frontend | SvelteKit 2 + Vite | 5173 |
| API Gateway | Go + Fiber v2 | 8080 |
| Projects Service | Go + gRPC | 50051 |
| Realtime Service | Go + WebSocket | 50052 / 8081 |
| Integration Service | Go + gRPC | 50053 |
| PostgreSQL | pg16 + PgBouncer | 5432 / 5433 |
| Redis | Redis 7 | 6379 |
| NATS | JetStream | 4222 |

## Performance Targets
- API P99 latency: < 10ms (cached reads)
- WebSocket event delivery: < 50ms
- Portfolio dashboard load: < 200ms (SSR)
- 500 concurrent users, 10,000 projects, 1M work packages

## Make Commands

```bash
make dev         # Start full stack
make down        # Stop stack
make test        # Run all tests
make migrate     # Run DB migrations
make seed        # Load sample data
make proto       # Regenerate gRPC stubs
make lint        # Lint Go code
make help        # Show all targets
```

## Project Structure

```
services/gateway/          # API gateway + JWT auth
services/projects-svc/     # Portfolio/Project/WP data
services/realtime-svc/     # WebSocket hub
services/integration-svc/  # Maximo/Oracle/PowerPlan connectors
proto/                     # Shared protobuf definitions
web/                       # SvelteKit frontend
infra/k8s/                 # Kubernetes manifests
scripts/                   # Seed data + utilities
```

## Integration

- **IBM Maximo**: Work order status sync → project work packages
- **Oracle Fusion**: GL budget actuals import
- **PowerPlan**: Capital forecast data sync

Configure integration credentials in `.env`.
