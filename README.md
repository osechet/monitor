# monitor

A small Go backend that ingests information from DAQs (Data AcQuisition
devices) and stores it in PostgreSQL/PostGIS, for later display on a UI.

## Architecture

Simplified hexagonal architecture (ports & adapters). The core has no
dependency on HTTP or on PostgreSQL — it only depends on interfaces
(ports) it defines itself.

```
                 driving adapters                 core                 driven adapter
                 ────────────────           ─────────────────         ────────────────
DAQ  ── HTTP ──▶ daqhttp.Handler ──▶ ports.DAQIngestionPort ──┐
                                                               ├─▶ services.DAQService ──▶ ports.DAQRepository ──▶ postgis.Repository ──▶ PostGIS
UI   ── HTTP ──▶ uihttp.Handler  ──▶ ports.DAQQueryPort     ──┘
```

- `internal/core/domain` — the business objects: `DAQ` and `Reading`,
  sharing the minimum common attributes (id, position, last seen).
- `internal/core/ports` — the three ports:
  - `DAQIngestionPort` (driving): how new readings enter the system.
  - `DAQQueryPort` (driving): how a UI reads DAQ state/history back out.
  - `DAQRepository` (driven): how the core persists/retrieves data,
    implemented by an outbound adapter.
- `internal/core/services` — `DAQService` implements both driving ports
  on top of the `DAQRepository` driven port.
- `internal/adapters/inbound/daqhttp` — HTTP adapter DAQs push readings
  to (`POST /daqs/{id}/readings`). Drives `DAQIngestionPort`.
- `internal/adapters/inbound/uihttp` — HTTP adapter a UI reads from
  (`GET /daqs`, `GET /daqs/{id}`, `GET /daqs/{id}/readings`). Drives
  `DAQQueryPort`.
- `internal/adapters/outbound/postgis` — implements `DAQRepository` on
  top of PostgreSQL + PostGIS.

### Handling different kinds of DAQs

Every DAQ shares the minimum common attributes — id, position and last
seen. Beyond that, a `Reading.Type` (e.g. `weather-station`,
`water-level-sensor`) tags what kind of device sent it, and an open
`Reading.Data map[string]any` payload carries whatever type-specific
measurements that device reports (e.g. `{"temperature_c": 21.4}` vs.
`{"level_m": 1.8}`). It's stored as JSONB, so new DAQ types don't require
schema changes.

## Running locally

### Whole stack (Docker Compose)

Spins up PostGIS, applies migrations, and builds/runs the server, all wired
together — the fastest way to try the API end to end:

```sh
docker compose up -d --build
curl localhost:8080/healthz
```

This starts three services: `db` (PostGIS), `migrate` (applies
`migrations/*.sql` and exits), and `server` (waits on both, then listens on
`localhost:8080`). Re-run `docker compose up -d --build` after code changes
to rebuild the server image. Tear down with `docker compose down` (add `-v`
to also drop the database volume).

### Server on the host, DB in Docker

Useful when iterating on the Go code without rebuilding a container each time:

```sh
docker compose up -d db
psql "postgres://monitor:monitor@localhost:5432/monitor" -f migrations/0001_init.sql

go run ./cmd/server
```

Environment variables:

| Variable       | Default                                              |
|----------------|-------------------------------------------------------|
| `DATABASE_URL` | `postgres://monitor:monitor@localhost:5432/monitor`  |
| `HTTP_ADDR`    | `:8080`                                              |

### Example: a DAQ pushing a reading

```sh
curl -X POST localhost:8080/daqs/station-1/readings \
  -H 'Content-Type: application/json' \
  -d '{
    "type": "weather-station",
    "lat": 48.8566,
    "lon": 2.3522,
    "data": {"temperature_c": 21.4, "humidity_pct": 55}
  }'
```

### Example: a UI querying DAQ state

```sh
curl localhost:8080/daqs
curl localhost:8080/daqs/station-1
curl localhost:8080/daqs/station-1/readings
```
