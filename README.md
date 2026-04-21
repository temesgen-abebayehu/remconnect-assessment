# RemConnect Certification Pipeline

A production-ready implementing RemConnect's candidate certification flow — from assessment through enrollment gating, course tracking, and atomic certificate issuance.

Built with **Go**, **Gin**, and **PostgreSQL 16**.

## Prerequisites

- Go 1.22+
- Docker & Docker Compose

## Quick Start

```bash
# Start PostgreSQL
docker compose up -d db

# Verify the database is healthy
docker compose ps

# Copy and configure environment
cp .env.example .env

# Seed demo data
go run ./cmd -seed

# Start the server
go run ./cmd
```

The server runs on `http://localhost:8080`. Migrations are applied automatically on first container start via `docker-entrypoint-initdb.d`.

> If tables are missing after a restart, the data volume already existed. Fix with:
> `docker compose down -v && docker compose up -d db`

## Tests

```bash
go test ./... -v
```

Three integration tests run against the live database:

| Test | Validates |
|------|-----------|
| `TestCooldownEnforcement` | Failed candidates are blocked from retrying within the cooldown window |
| `TestEnrollmentGate` | Enrollment is rejected without a passing prerequisite assessment |
| `TestCertificateIssuanceIsAtomic` | If certificate creation fails, all related writes are rolled back |

> Tests truncate all tables for isolation. Re-seed with `go run ./cmd -seed` after running tests if you need demo data.


## Architecture

```
cmd/main.go                  Entry point, DI wiring, seed flag
config/                      Environment configuration
domain/                      Entities, repository and usecase interfaces
repository/                  PostgreSQL implementations (pgx/v5)
usecase/                     Business logic and transaction orchestration
delivery/controller/         Gin HTTP handlers
delivery/router/             Route registration
infrastructure/database/     Connection pool initializer
templates/                   Server-rendered HTML (dashboard, certificate verification)
migrations/                  SQL schema
```

## Tech Stack

| Technology | Role | Why |
|------------|------|-----|
| Go 1.22 | Language | Fast compilation, strong concurrency, single binary deploy |
| Gin | HTTP framework | Lightweight, fast routing, middleware support |
| pgx/v5 | Database driver | Native PostgreSQL driver with explicit transaction control |
| PostgreSQL 16 | Database | Relational integrity, ACID transactions across tables |
| Docker Compose | Local infrastructure | One-command database setup, consistent environments |
| google/uuid | ID generation | RFC 4122 compliant UUIDs for all entities |
| godotenv | Config | Loads `.env` without external tooling |
