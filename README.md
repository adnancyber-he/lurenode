# GoHoneypot (Luernode)

A modular, safe network honeypot written in Go. It exposes configurable SSH, HTTP, FTP, Telnet, and MySQL protocol endpoints and records interaction metadata as JSON Lines in an append-only `.log` file.

## Run locally

Prerequisites: Go 1.23+.

```powershell
go mod download
go run ./cmd/honeypot -config configs/config.yaml
```

The API listens only on the loopback address by default. Protocol listeners bind to `0.0.0.0` by default.

## Configuration

Edit `configs/config.yaml`. Events are appended to `logs/honeypot.log` as JSON Lines. Captured passwords are never stored; authentication payloads are recorded as `[redacted]`.

## API

- `GET /api/health`
- `GET /api/events?limit=100`
- `GET /api/stats`

## Security

Run in an isolated VM or dedicated environment. Restrict outbound traffic and only expose protocol ports that are required. Do not use credentials observed by the honeypot to access third-party systems. The service handlers do not execute attacker commands or expose host filesystem paths.

## Tests

```powershell
go test ./...
```
