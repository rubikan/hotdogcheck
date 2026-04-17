# Hotdog Check

Hotdog Check is a Go web app that classifies one uploaded image as `hotdog` or `not_hotdog` using the OpenAI Responses API.

## Requirements
- Go `1.26+`
- OpenAI API key

## Configuration
Required:
- `OPENAI_API_KEY`

Optional:
- `OPENAI_MODEL` (default: `gpt-4.1-mini`)
- `PORT` (default: `8080`)
- `MAX_UPLOAD_MB` (default: `10`)
- `OPENAI_TIMEOUT_SECONDS` (default: `20`)
- `OPENAI_MAX_OUTPUT_TOKENS` (default: `32`)
- `RATE_LIMIT_UPLOADS_PER_WINDOW` (default: `30`)
- `RATE_LIMIT_WINDOW_SECONDS` (default: `60`)
- `LOG_LEVEL` (default: `info`)

## Run Locally
```powershell
$env:OPENAI_API_KEY="your_api_key_here"
go run ./cmd/hotdogcheck
```

App URL:
- `http://localhost:8080`

Health endpoints:
- `GET /healthz`
- `GET /readyz`

## Build
```powershell
go build ./...
```

## Test
```powershell
go test ./...
```

## Docker
Build image:
```powershell
docker build -t hotdogcheck:local .
```

Run container:
```powershell
docker run --rm -p 8080:8080 -e OPENAI_API_KEY=your_api_key_here hotdogcheck:local
```

## CI/CD
Workflow file:
- `.github/workflows/ci-cd.yml`

Behavior:
- Pull requests to `main`: test + build + docker build (no push)
- Push to `main`: test + build + docker build + GHCR push
- `workflow_dispatch`: manual trigger supported
