# Hotdog Check

Hotdog Check is a Go web app that classifies one uploaded image as `hotdog` or `not_hotdog` using the OpenAI Responses API.

## AI Disclaimer
This software has been written fully with AI. It is an experiment working with SDD (specification driven development) Using GPT-5.3-Codex. You're free to use this software (in case you desparately need a software to check pictures of hotdogs), but I make no guarantee for the state, security or anything in this code.

## Requirements
- Go `1.26+`
- OpenAI API key
- Node.js `24+` (for browser E2E tests)

## Configuration
Required:
- `OPENAI_API_KEY`

Optional:
- `OPENAI_MODEL` (default: `gpt-4.1-mini`)
- `PORT` (default: `8080`)
- `MAX_UPLOAD_MB` (default: `10`)
- `MAX_IMAGE_WIDTH` (default: `8000`)
- `MAX_IMAGE_HEIGHT` (default: `8000`)
- `MAX_IMAGE_PIXELS` (default: `40000000`)
- `OPENAI_TIMEOUT_SECONDS` (default: `20`)
- `OPENAI_MAX_OUTPUT_TOKENS` (default: `32`)
- `RATE_LIMIT_UPLOADS_PER_WINDOW` (default: `30`)
- `RATE_LIMIT_WINDOW_SECONDS` (default: `60`)
- `LOG_LEVEL` (default: `info`, allowed: `debug`, `info`, `warn`, `error`)

## API Notes
- `POST /api/classify` accepts one `multipart/form-data` field named `image`.
- Supported upload types: JPEG, PNG, WEBP, GIF, HEIC, HEIF, SVG.
- Uploads are normalized to PNG before provider submission.
- Decoded image dimensions are validated against configurable max width/height/pixel limits.
- Classification responses return `result` as `hotdog` or `not_hotdog`.
- Error responses always include one of these `error.code` values:
  - `bad_request`
  - `missing_image`
  - `file_too_large`
  - `unsupported_media_type`
  - `invalid_image`
  - `rate_limited`
  - `upstream_rate_limited`
  - `upstream_error`
  - `upstream_timeout`
  - `internal_error`
- Service metrics are exposed via `GET /metrics` (Prometheus text format).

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
- `GET /metrics`

## Build
```powershell
go build ./...
```

## Test
```powershell
go test ./...
```

UI E2E tests (Playwright):
```powershell
npm ci
npx playwright install chromium
npm run test:e2e
```

Notes:
- E2E tests boot the Go server locally and mock `/api/classify` responses in the browser.
- No live OpenAI request is required during E2E execution.

Visual snapshot tests (optional, local):
```powershell
$env:VISUAL_REGRESSION="1"
npm run test:e2e:visual:update
npm run test:e2e:visual
Remove-Item Env:VISUAL_REGRESSION
```

Notes:
- Visual tests compare key UI states to committed Playwright snapshots.
- They are intentionally optional and not enforced in CI by default to avoid cross-platform font/rendering drift.

Quality/Security checks:
```powershell
go test -race ./...
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
npm run audit:deps
```

Manual live OpenAI smoke (GitHub Actions):
- Workflow: `.github/workflows/openai-smoke.yml`
- Trigger: `workflow_dispatch`
- Required repository secret: `OPENAI_API_KEY`
- Validates:
  - server startup
  - `/healthz` and `/readyz`
  - one real `POST /api/classify` request

## Logging
- Application and request logs are structured JSON.
- Timestamps are emitted in UTC RFC3339 format.
- Security headers are set on responses:
  - `Content-Security-Policy`
  - `X-Content-Type-Options: nosniff`
  - `X-Frame-Options: DENY`
  - `Referrer-Policy: no-referrer`

## Release Process
- Release checklist: `spec/RELEASE_CHECKLIST.md`
- Changelog: `CHANGELOG.md`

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
