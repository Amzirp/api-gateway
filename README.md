# api-gateway

HTTP API gateway with JWT authentication, per-route rate limiting, and request logging. Configured via YAML.

## Build

```bash
go build -o api-gateway .
```

## Usage

```bash
./api-gateway -config gateway.yaml
```

## Configuration

```yaml
listen: ":8080"
jwt_secret: "your-secret"

routes:
  - path: /api/users
    target: http://localhost:3001
    auth: true
    methods: [GET, POST]
    timeout: 10s
    rate_limit:
      requests: 100
      window: 1m
```

| Field | Description |
|-------|-------------|
| `path` | URL prefix to match |
| `target` | Upstream service URL |
| `strip_prefix` | Remove matched prefix before proxying |
| `auth` | Require JWT Bearer token |
| `methods` | Allowed HTTP methods (empty = all) |
| `timeout` | Upstream response timeout |
| `rate_limit` | Sliding window rate limit per IP |

## Auth

Protected routes require an `Authorization: Bearer <token>` header with a valid HS256 JWT signed with `jwt_secret`.

## Features

- Sliding window rate limiter per IP
- JWT verification (HS256)
- Structured request logging via `log/slog`
- Graceful shutdown
- Per-route method filtering
- Prefix stripping
