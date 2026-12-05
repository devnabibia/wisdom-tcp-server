# Wisdom TCP Server

A concurrent Go TCP server that returns a random quote after a client solves a SHA-256 Proof-of-Work (PoW) challenge. The challenge-response step raises the cost of automated connection abuse.

## Features

- Cryptographically random challenge seeds
- SHA-256 proof-of-work verification
- Concurrent TCP client handling
- Per-connection read/write deadlines
- Bounded proof input
- Graceful listener shutdown on SIGINT/SIGTERM
- Configurable listen address

## Requirements

- Go 1.22+
- Docker (optional)

## Run locally

Start the server:

```bash
go run ./cmd/server
```

The server listens on `:8080` by default. Override it with `TCP_ADDR`:

```bash
TCP_ADDR=127.0.0.1:9090 go run ./cmd/server
```

In another terminal, run the client:

```bash
go run ./cmd/client
```

## Docker

Build and run the server:

```bash
docker build -t wisdom-tcp-server -f cmd/server/Dockerfile .
docker run --rm -p 8080:8080 wisdom-tcp-server
```

Build the client image:

```bash
docker build -t wisdom-tcp-client -f cmd/client/Dockerfile .
```

The client container must be given a reachable TCP server address; `localhost` inside a container refers to that container, not the host.

## Tests

```bash
go test ./...
```

The integration test in `internal/server` uses Testcontainers and therefore requires Docker. Run it separately when Docker is available:

```bash
go test -tags=integration ./internal/server
```

## Protocol

1. Server sends `Solve PoW: <seed> with prefix <zeros>`.
2. Client finds a decimal proof such that SHA-256(`seed + proof`) starts with the required zeroes.
3. Client sends the proof followed by a newline.
4. Server returns a quote or rejects the proof.

The current difficulty is intentionally conservative for local demonstration. Benchmark and tune it against your expected client hardware and traffic before exposing the service publicly.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `TCP_ADDR` | `:8080` | TCP listen address |
| `MOCK_WISDOM_QUOTE` | empty | Override quote for tests |

## Security note

PoW is one abuse-resistance layer, not a complete DDoS defense. Public deployments should also use network-level filtering, connection limits, monitoring, and an upstream DDoS-protection provider. Raw TCP services cannot be deployed as ordinary static sites or HTTP-only serverless functions.
