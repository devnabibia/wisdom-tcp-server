# Wisdom TCP Server

A Go TCP service that challenges connecting clients with a SHA-256 Proof-of-Work (PoW) puzzle before returning a random wisdom quote. It is a practical example of a custom network protocol with bounded resource use, optional TLS, and operational telemetry.

## Capabilities

- Concurrent TCP request handling with connection deadlines and bounded proof input.
- Cryptographically random challenge seeds and SHA-256 PoW verification.
- Global and per-IP concurrent connection limits.
- Optional TLS 1.2+ for encrypted client/server traffic.
- Graceful shutdown on SIGINT/SIGTERM.
- HTTP health endpoint and Prometheus-format metrics on a separate listener.
- Docker and Docker Compose support.
- Unit, integration, race, fuzz, and benchmark coverage.

PoW is an abuse-resistance mechanism, **not authentication or complete DDoS protection**. Use network-level filtering and upstream DDoS protection for public deployments.

## Run locally

Terminal 1:

```bash
go run ./cmd/server
```

Terminal 2:

```bash
go run ./cmd/client
```

The TCP listener defaults to `:8080`. The metrics/health listener defaults to `127.0.0.1:9090` so it is not publicly exposed by default. Set `METRICS_ADDR=0.0.0.0:9090` only when you intentionally want it reachable outside the container, and protect it with network controls.

- `http://localhost:9090/healthz` — liveness response.
- `http://localhost:9090/metrics` — Prometheus text exposition.

## Configuration

| Variable | Default | Purpose |
|---|---:|---|
| `TCP_ADDR` | `:8080` | TCP listen address |
| `METRICS_ADDR` | `127.0.0.1:9090` | HTTP health/metrics listen address |
| `MAX_CONNECTIONS` | `256` | Maximum simultaneous TCP connections |
| `MAX_CONNECTIONS_PER_IP` | `8` | Maximum simultaneous connections from one IP |
| `POW_DIFFICULTY` | `3` | Leading zeroes required in the SHA-256 proof (1–6) |
| `TLS_CERT_FILE` | unset | Server TLS certificate PEM; enable TLS together with key |
| `TLS_KEY_FILE` | unset | Server TLS private key PEM |
| `TLS_SERVER_NAME` | unset | Client-side TLS server name; enables TLS client mode |
| `CLIENT_TOKEN` | unset | Optional server-side shared client token |
| `TCP_CLIENT_TOKEN` | unset | Client-side token matching `CLIENT_TOKEN` |
| `TCP_SERVER_ADDR` | `127.0.0.1:8080` | Client target host and port |
| `MOCK_WISDOM_QUOTE` | unset | Deterministic quote override for tests |

When `CLIENT_TOKEN` is set, the server requires the matching `TCP_CLIENT_TOKEN` from each client before issuing a challenge. Use a long, random token and TLS together; token authentication alone does not encrypt traffic.

TLS is enabled on the server only when both certificate and key paths are supplied. The client enables TLS when `TLS_SERVER_NAME` is set and verifies the server certificate using the system trust store. Use a certificate whose SAN matches that server name. Do not disable certificate verification in production.

Example server:

```bash
TCP_ADDR=0.0.0.0:8080 \
TLS_CERT_FILE=/run/secrets/server.crt \
TLS_KEY_FILE=/run/secrets/server.key \
MAX_CONNECTIONS=200 \
MAX_CONNECTIONS_PER_IP=5 \
go run ./cmd/server
```

Example client:

```bash
TCP_SERVER_ADDR=your-host.example:8080 \
TLS_SERVER_NAME=your-host.example \
go run ./cmd/client
```

Keep the metrics listener on a private interface or restrict it with a firewall. It is intentionally unauthenticated and should not be exposed as a public management API.

## Go client SDK

Import `github.com/Zmey56/wisdom-tcp-server/pkg/client` and call `client.FetchWisdom(ctx, client.Config{Address: "host:port", Token: "optional-token"})`. Set `TLSConfig` to a `*tls.Config` to enable certificate-verified TLS. The SDK applies a timeout, follows the challenge difficulty advertised by the server, and returns the quote or a descriptive error.

## Docker

Build and run the server:

```bash
docker build -t wisdom-tcp-server -f cmd/server/Dockerfile .
docker run --rm -p 8080:8080 -p 9090:9090 -e METRICS_ADDR=0.0.0.0:9090 wisdom-tcp-server
```

Or use Docker Compose:

```bash
docker compose up --build
```

The Compose configuration publishes both TCP and metrics ports for local development. Restrict port 9090 before using it on a public host.

## Tests and benchmarks

```bash
go test ./...
go test -race ./...
go vet ./...
go test ./pkg/pow -run=^$ -fuzz=FuzzVerifyPoW -fuzztime=10s
go test ./pkg/pow -run=^$ -bench=.
```

The Testcontainers integration suite requires Docker:

```bash
go test -tags=integration ./internal/server
```

## Protocol

1. The server sends `Solve PoW: <seed> with prefix <zeros>`.
2. The client searches for a decimal proof where SHA-256(`seed + proof`) has the required leading zeroes.
3. The client sends the proof followed by a newline.
4. The server returns a quote or rejects the proof.

The current PoW difficulty is intentionally conservative for demonstration. Benchmark on expected client hardware before changing it. Do not use this protocol as a substitute for identity, authorization, or application-level abuse controls.

## Deployment

This application speaks **raw TCP**, not HTTP. Use a host/platform that supports public TCP forwarding. An ordinary static site or HTTP-only serverless function cannot serve this protocol.

For Railway, expose the service's internal TCP port 8080 using Railway TCP Proxy and connect with the exact generated host and port. Keep the metrics listener private. For Fly.io, review the included `fly.toml` and platform-specific TCP/IPv4 requirements before allocating paid networking resources.

See [SECURITY.md](SECURITY.md) for the deployment security baseline.
