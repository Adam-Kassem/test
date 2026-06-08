# Rate Limiter Template

A simple Go HTTP server with a basic in-memory rate limiter.

## Run

    go run .

The server listens on port `8080` by default. Set `PORT` to change it.

## Endpoints

- `GET /` - root welcome payload
- `GET /health` - health check
- `GET /hello` - greeting with request rate limiting

## Test

    go test ./...
