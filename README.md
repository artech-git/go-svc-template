# go-svc-template

Minimal Go HTTP service template.

## Requirements

- Go >= 1.22

## Run

```bash
APP_HTTP_PORT=8080 APP_LOG_LEVEL=debug go run ./cmd/app
# or
APP_HTTP_PORT=8080 APP_LOG_LEVEL=debug make run
```

Endpoints:

- `GET /healthz` – health check
- `GET /version` – build info
