# WASM Handler

Go service that exposes WebSocket endpoints for formatting Rust with `rustfmt` and compiling Rust source to WASM with `cargo`. Compile results are cached in Redis. The compiled WASM is stored in the cache value; this service does not currently return the artifact over HTTP.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/ws/heartbeat` | Health status and Redis connectivity |
| `GET` | `/ws/format` | WebSocket formatter |
| `GET` | `/ws/compile` | WebSocket compiler |

## Wire protocol

All WebSocket messages use the message type of the incoming frame. Successful responses are base64-encoded JSON. Error responses are also base64-encoded JSON using the same shape as success responses with `Success: false`.

### Format

Input:

```text
base64(Rust source)
```

Output:

```json
{"Success":true,"Data":"base64(formatted Rust source)"}
```

### Compile

Input:

```json
{"CargoToml":"base64(Cargo.toml)","MainRs":"base64(src/lib.rs)"}
```

The first response frame is the plain text `Compiling`. The second frame is:

```json
{"Id":"sha256-cache-key","Success":true,"Message":"Compilation successful!"}
```

Failures return `Success: false` and a diagnostic message.

## Cache

`Id` is the SHA-256 of the structured `{CargoToml, MainRs}` input. Redis values are JSON objects:

```json
{"Success":true,"Message":"base64(status message)","Wasm":"base64(wasm bytes)"}
```

Both successful and failed builds are cached until `REDIS_KEY_LIFETIME` expires.

## Configuration

Copy `.env.example` to `.env` or set environment variables directly.

| Variable | Default | Description |
| --- | --- | --- |
| `WS_PORT` | `3001` | HTTP/WebSocket listen port |
| `REDIS_HOST` | `redis:6379` | Redis address |
| `REDIS_PASSWORD` | empty | Redis password |
| `REDIS_DB` | `0` | Redis database index |
| `REDIS_KEY_LIFETIME` | `24h` | Cache TTL |

Invalid numeric or duration values fall back to defaults.

## Run locally

```bash
go test ./...
go vet ./...
go build ./...
REDIS_HOST=localhost:6379 ./wasm-handler
```

With Docker:

```bash
docker compose up --build
```

The service listens on port 3001 and expects the Rust toolchain with `rustfmt` and the `wasm32-unknown-unknown` target.

## Quality checks

```bash
gofmt -l .
go vet ./...
go test ./...
go build ./...
```

CI runs these checks on pushes to `main` and pull requests.

## Security

These endpoints are unauthenticated and execute `rustfmt` and `cargo` on client-provided input. Cargo can fetch dependencies and execute build scripts. Run this service only in a trusted environment or behind an authenticated sandbox with network and resource limits.

## License

MIT.
