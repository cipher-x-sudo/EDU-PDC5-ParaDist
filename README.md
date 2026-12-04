## Distributed Hash Cracker (DHC)

This project is a small distributed hash‑cracking system with:

- a **master** control plane (`master/`) exposing REST + gRPC,
- stateless **workers** (`worker/`) that execute chunks of work,
- a **PostgreSQL** backend (`db/schema.sql`), and
- a Svelte/Vite **dashboard** (`dashboard/`) for monitoring.

Everything is wired together for containerized deployment via the files in `docker/`.

### Project layout

- `db/` – database schema (PostgreSQL)
  - `schema.sql` – defines `tasks`, `chunks`, `workers`, `results`.
- `master/` – control plane
  - `main.go` – reads env config, starts REST (`api`) + gRPC (`grpc`) servers and handles SIGINT/SIGTERM.
  - `api/` – HTTP API for creating tasks (`/tasks`).
  - `grpc/` – gRPC `ControlService` implementation used by workers.
  - `storage/` – DB access layer aligned with `db/schema.sql`.
  - `scheduler/chunk_generator.go` – brute/wordlist chunk generation helpers.
- `worker/` – cracking worker processes
  - `main.go` – connects to master, requests chunks, executes them and submits results; handles SIGINT/SIGTERM.
  - `engine/` – hash engine + brute/wordlist strategies.
  - `grpc/` – worker‑side gRPC client.
- `proto/` – shared gRPC definitions and generated Go types
  - `control.proto`, `control.pb.go`, `control_grpc.pb.go`.
- `dashboard/` – Svelte + Vite dashboard UI
  - talks to the master REST API (default `http://localhost:8080`).
- `docker/` – deployment assets
  - `Dockerfile.master` – builds the master service image.
  - `Dockerfile.worker` – builds the worker image.
  - `Dockerfile.dashboard` – builds the static dashboard image.
  - `docker-compose.yml` – local/dev full‑stack deployment.
- `deploy/` – additional deployment assets (e.g. wordlists).

### Runtime configuration

Configuration is passed via environment variables with sensible defaults.

**Master (`master/main.go`):**

- `DHC_DB_DSN` – PostgreSQL DSN  
  - default: `postgres://dhc_user:dhc_pass@localhost:5432/dhc?sslmode=disable` (or `@db:5432` in Docker).
- `DHC_GRPC_ADDR` – gRPC listen address (default `:50051`).
- `DHC_HTTP_ADDR` – HTTP listen address for the REST API (default `:8080`).
- `DHC_CORS_ORIGIN` – Allowed CORS origin for REST API (default `http://localhost:3000`).

**Worker (`worker/main.go`):**

- `DHC_CTRL_ADDR` – master gRPC endpoint (default `localhost:50051` or `master:50051` in Docker).
- `DHC_WORKER_ID` – worker identifier (default `worker-1`).

### Local deployment with Docker Compose

From the `docker/` directory:

```bash
cd docker
docker compose up --build
```

This will start:

- `db` – PostgreSQL 16 with the schema automatically applied
  - `POSTGRES_DB=dhc`, `POSTGRES_USER=dhc_user`, `POSTGRES_PASSWORD=dhc_pass`
- `master` – REST + gRPC control plane
  - REST API on `http://localhost:8080`
  - gRPC on `localhost:50051`
- `worker` – one cracking worker connected to the master
- `dashboard` – Svelte UI on `http://localhost:3000`

The database schema is initialized automatically the first time the `db` volume is created via
the `../db/schema.sql` bind‑mount into `/docker-entrypoint-initdb.d/schema.sql`.

To scale the number of workers:

```bash
cd docker
docker compose up --scale worker=5 -d
```

Each container will run the same worker binary; you can override `DHC_WORKER_ID` per instance
with additional worker services if you need distinct IDs.

### Creating tasks (examples)

Once the stack is running, you can hit the REST API directly.

**Brute‑force task example:**

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "id": "task-brute-1",
    "hash": "900150983cd24fb0d6963f7d28e17f72",
    "hash_type": "md5",
    "mode": "brute",
    "charset": "abc",
    "min_length": 3,
    "max_length": 3
  }'
```

**Wordlist task example:**

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "id": "task-wordlist-1",
    "hash": "5d41402abc4b2a76b9719d911017c592",
    "hash_type": "md5",
    "mode": "wordlist",
    "wordlist": "/app/wordlists/test.txt"
  }'
```

**Note:** In Docker, wordlist paths should be relative to `/app/wordlists` (the mounted volume). The wordlist files must exist in the `deploy/wordlists/` directory on the host machine.

Workers will pick up generated chunks via gRPC, execute them and submit results back to the master.

### Production Readiness

This codebase has been reviewed and fixed for production deployment. Key improvements include:

- **Database schema alignment:** All code now correctly uses schema-defined status values (`pending`/`done` instead of `queued`/`completed`)
- **Task completion logic:** Tasks are automatically marked complete when all chunks finish, even if the hash isn't found
- **Input validation:** Hash format, hash type, and mode-specific fields are validated before task creation
- **Connection pooling:** Database connections are properly pooled for better performance
- **CORS security:** CORS is restricted to specific origins (configurable via `DHC_CORS_ORIGIN`)
- **Graceful shutdown:** All servers support graceful shutdown with proper cleanup
- **Error handling:** Improved error handling distinguishes between "no work available" and actual errors

### Wordlist Files

For wordlist-based tasks, ensure wordlist files are placed in the `deploy/wordlists/` directory. This directory is automatically mounted to both master and worker containers at `/app/wordlists`. When creating wordlist tasks, use paths like `/app/wordlists/yourfile.txt`.


