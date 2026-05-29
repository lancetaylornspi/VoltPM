# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Full local stack (Docker required)
cp .env.example .env
make dev          # Build + start all services
make seed         # Load sample data into PostgreSQL
make down         # Stop stack
make down-volumes # Stop + destroy data volumes

# Testing
make test                          # All Go + frontend tests
make test-svc SVC=projects-svc    # Single Go service
cd web && npm run test             # Frontend only

# Code quality
make lint         # golangci-lint on ./services/...

# Database
make migrate      # Run pending migrations (requires running stack)
make migrate-down # Roll back last migration

# Protobuf
make proto        # Regenerate gRPC stubs via scripts/gen-proto.sh

# Debugging
make logs                  # Tail all containers
make logs-gateway          # Tail single service
docker compose ps          # Check container health
```

Frontend dev server runs at http://localhost:5173, API gateway at http://localhost:8080, NATS monitor at http://localhost:8222.

## Architecture

```
SvelteKit (SSR) → Go/Fiber Gateway → gRPC → Go microservices → PostgreSQL + Redis
                                                               → NATS JetStream
```

**Request path:** The SvelteKit frontend communicates exclusively with the gateway (`services/gateway`, port 8080). The gateway holds JWT auth middleware and per-user rate limiting (Redis token bucket), then proxies to internal gRPC services. WebSocket connections (`/ws`) are upgraded at the gateway and proxied to realtime-svc.

**services/gateway** — Go + Fiber v2. Two layers: public (`/auth/token`, `/health`, `/ws`) and protected (`/api/*`, guarded by `middleware.RequireAuth` + `middleware.RateLimit`). All protected routes are handled by `internal/proxy/projects.go`, which translates HTTP to gRPC calls. JWT signing lives in `internal/auth/jwt.go`. Dev token endpoint (`POST /auth/token`) accepts any credentials; `admin@voltpm.local` gets admin role.

**services/projects-svc** — Go + gRPC (port 50051). Three-layer structure: `internal/repository` (raw PostgreSQL via pgx/v5), `internal/service` (business logic + Redis cache), `internal/grpc` (gRPC server translating protobuf ↔ domain types). On project status updates, the service publishes to both Redis pub/sub (`voltpm:project:updated`) and NATS (`voltpm.project.<id>.updated`). gRPC reflection is enabled — use `grpcurl` for manual testing.

**services/realtime-svc** — Go + WebSocket (port 8081). `internal/hub/hub.go` manages client connections and room-based fan-out (room = `portfolio:<id>` or `project:<id>`). Clients subscribe/unsubscribe to rooms via JSON messages over the WebSocket. `internal/subscriber/redis.go` subscribes to the Redis pub/sub channel and calls `hub.Broadcast` to forward events to relevant room members.

**services/integration-svc** — Go (port 50053). Runs three polling adapters on configurable intervals: Maximo (5 min), Oracle Fusion (15 min), PowerPlan (30 min). Adapters only start if their env vars are set. Each adapter publishes NATS events that the projects-svc consumes to update work package / budget data.

**web/** — SvelteKit 2 + TypeScript + Tailwind CSS. All API calls go through `src/lib/api/client.ts`, which handles JWT storage (localStorage), `Authorization` header injection, and 401 handling. State is managed via Svelte stores in `src/lib/stores/`. UI components are split between `src/lib/components/portfolio/` (portfolio/program/project list views) and `src/lib/components/charts/` (BudgetChart, HealthHeatmap). The `RAGBadge` and `StatusBadge` components in `ui/` are used throughout.

## Data Model

Hierarchy: **Portfolio → Program → Project → WorkPackage → Task**

- `project_health` is a materialized RAG (Red/Amber/Green) summary per project, stored separately and updated on status changes.
- `PortfolioRollup` (Redis) caches aggregated budget/health counts for the dashboard. TTL is 30 seconds; invalidated on project status updates.
- DB ENUMs: `project_status`, `rag_status`, `wp_status` — match the string constants in `internal/domain/models.go`.
- All tables have `updated_at` auto-managed by the `touch_updated_at()` PostgreSQL trigger.

## Proto / gRPC

Canonical definitions live in `proto/`. Generated Go stubs are committed under each service's `gen/` directory (both `projects-svc/gen/` and `gateway/gen/`). Re-run `make proto` after any `.proto` change — the gen files must be in sync.

## Key Env Vars

See `.env.example`. NATS is optional — both projects-svc and integration-svc degrade gracefully when `NATS_URL` is absent. Integration adapters (Maximo/Oracle/PowerPlan) only activate when their respective `*_URL` vars are set.

## Performance Notes

Target: API P99 < 10ms (cached), WebSocket delivery < 50ms, dashboard SSR < 200ms. The Redis cache layer in `projects-svc/internal/service/cache.go` is the primary mechanism. Avoid bypassing it for read-heavy paths. PostgreSQL connection pooling goes through PgBouncer (port 5433 → 5432).
