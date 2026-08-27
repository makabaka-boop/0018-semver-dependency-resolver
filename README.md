# 语义化版本依赖解析服务

A pure backend API service for component package version publishing and
dependency management, focused on delivering dependency resolution and
semantic version comparison capabilities for software teams and CI/CD pipelines.

## Features

- Publish and yank component versions (validated against SemVer 2.0).
- Resolve complete dependency trees, preferring the highest stable version and
  falling back to pre-releases only when no stable version matches.
- Detect cyclic dependencies and constraint conflicts with structured errors.
- Compare any two semantic versions.
- Query a package's version history (including yanked versions).
- Generate a reproducible lockfile of pinned versions for a resolved tree.
- Produce a resolution report explaining every selection and skip decision.
- Batch resolve multiple root packages in a single request.
- Search packages and versions with filtering and pagination.
- Full audit log for every publish and yank, written atomically with the
  mutation inside a single transaction.
- SQLite persistence (file + WAL mode) behind a `Store` interface.

## Requirements

- Go 1.22+

## Quick start

```sh
# Build
go build ./...

# Run tests
go test -count=1 ./...

# Run (listens on :8080 by default)
DB_PATH=data/resolver.db go run ./cmd/server
```

## API

All responses are JSON. Errors use:
`{"error":{"code":"...","message":"...","details":{...}}}`.

| Method | Path | Description |
| ------ | ---- | ----------- |
| GET  | `/healthz` | Liveness check — `{"status":"ok"}` |
| POST | `/v1/packages/{name}/versions` | Publish a version |
| POST | `/v1/packages/{name}/versions/{v}/yank` | Yank a version |
| POST | `/v1/resolve` | Resolve a dependency tree |
| POST | `/v1/lockfile` | Generate a reproducible lockfile |
| POST | `/v1/report` | Resolve with selection/skip explanations |
| POST | `/v1/batch` | Resolve multiple root packages at once |
| GET  | `/v1/compare?left=..&right=..` | Compare two versions |
| GET  | `/v1/packages/{name}/versions` | List version history |
| GET  | `/v1/search/packages?query=&page=&per_page=` | Search packages (paginated) |
| GET  | `/v1/search/versions?package_name=&state=&page=&per_page=` | Search versions (filtered & paginated) |

### Examples

Publish:

```sh
curl -X POST http://localhost:8080/v1/packages/app/versions \
  -H 'Content-Type: application/json' \
  -d '{"version":"1.2.0","dependencies":[{"package_name":"lib-b","constraint":"^1.0.0"}]}'
```

Resolve:

```sh
curl -X POST http://localhost:8080/v1/resolve \
  -H 'Content-Type: application/json' \
  -d '{"package_name":"app","constraint":"^2.0.0"}'
```

Compare:

```sh
curl 'http://localhost:8080/v1/compare?left=1.0.0&right=1.0.1'
# {"result":-1}
```

## Configuration

| Env var     | Default               | Description |
| ----------- | --------------------- | ----------- |
| `PORT`      | `8080`                | Service port |
| `LISTEN_ADDR` | `:8080`             | Listen address |
| `DB_PATH`   | `data/resolver.db`    | SQLite database path |

## Docker

The Dockerfile is a multi-stage, multi-arch build that works for both
`linux/arm64` and `linux/amd64`.

```sh
docker buildx build --platform linux/amd64,linux/arm64 -t resolver .
docker run --rm -p 8080:8080 resolver
```

## Smoke test

```sh
./scripts/smoke_test.sh
```

The smoke test starts the real server, checks `/healthz`, publishes `a`
(depending on `b ^1.0.0`) and `b 1.2.0`, resolves `a`, yanks `b 1.2.0`,
verifies a subsequent resolve returns 409, then cleans up with a `trap`.

## Project structure

```
cmd/server/main.go        entrypoint & wiring
internal/config           environment configuration
internal/domain           entities & constants
internal/semver           version parsing, comparison, constraint matching
internal/resolver         dependency graph, candidate selection, cycle detection
internal/feature          lockfile, resolution report & batch result models
internal/service          application orchestration & validation
internal/store            persistence interface & SQLite implementation
internal/httpapi          routing, JSON handling, error mapping
```
