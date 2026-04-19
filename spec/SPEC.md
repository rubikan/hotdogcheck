# Hotdog Check Specification

## 0. Document Metadata
- Version: 1.6-draft
- Date: 2026-04-19
- Purpose: Implementation baseline for agentic coding

## 1. Goal
This specification defines functional and technical requirements for a web application where users upload one image and receive a binary classification result:
- `hotdog`
- `not_hotdog`

The document is intentionally explicit so coding agents can implement, test, and deploy with minimal interpretation risk.

## 2. Scope
### 2.1 In Scope
- Single-page web application with one image upload flow.
- Upload methods:
  - drag and drop
  - click-to-select file dialog
  - direct camera capture on mobile devices (when browser/device supports it)
- Image preview before and during analysis.
- AI-based image classification using OpenAI Responses API.
- Light/Dark theme with system detection and user override.
- Containerization via Docker.
- CI/CD via GitHub Actions:
  - test
  - build
  - browser E2E tests for core UI upload/classification states
  - quality/security checks
  - Docker image build
  - push image to GitHub Container Registry (GHCR) on default branch pushes
- Optional visual snapshot regression tests for key UI states.

### 2.2 Out of Scope
- User accounts, authentication, authorization, roles.
- Multi-image upload or batch processing.
- Persistent media library/history for users.
- Frontend frameworks (for example React, Vue, Angular).
- Formal accessibility compliance (WCAG) requirements. This project is a small POC.

Note: Go `html/template` is explicitly allowed and required.

## 3. Normative Terms
- `MUST`: mandatory requirement.
- `SHOULD`: recommended requirement; deviations require rationale.
- `MAY`: optional requirement.

## 4. Global Conventions
### 4.1 Language
All code, comments, logs, UI texts, user messages, and technical documentation MUST be in English.

### 4.2 Runtime Configuration
All runtime configuration MUST be provided via environment variables.

### 4.3 Time and Logging
- Timestamps in logs SHOULD be UTC in RFC3339 format.
- Logs SHOULD be structured (JSON or key-value).

## 5. User Interface Requirements
### 5.1 General
- The app MUST provide exactly one page.
- The page MUST contain one upload area for exactly one image at a time.
- Multi-file selection/upload MUST be disabled.
- Re-uploading a new image MUST replace the current image and reset result state.

### 5.2 Upload and Preview
- Supported interaction modes MUST include:
  - drag and drop
  - file picker
  - mobile camera capture via file input with camera hint (`capture`) where supported
- After user image selection, a preview MUST be displayed immediately.

### 5.3 Evaluation State
- During backend analysis:
  - the image preview MUST appear dimmed (reduced opacity)
  - a spinner/throbber MUST be shown
  - text `Evaluating...` MUST be displayed below the spinner
- Visual style MUST match the intent of `Evaluating.png`.

### 5.4 Result State Overlays
After analysis completes, exactly one of the following overlays MUST be shown:

1. Hotdog result:
- position: top overlay
- label text: `Hotdog`
- overlay color: green background with white text
- below the label, a green semicircle protrudes from the box
- inside the semicircle, a white checkmark icon
- visual intent reference: `Hot_Dog.png`

2. Not hotdog result:
- position: bottom overlay
- label text: `Not hotdog`
- overlay color: red background with white text
- above the label, a red semicircle protrudes from the box
- inside the semicircle, a white X icon
- visual intent reference: `Not_Hot_Dog.png`

### 5.5 Theme Behavior
- App MUST support `light` and `dark` appearance.
- Default theme MUST follow system preference.
- User MUST be able to override theme manually.
- Override MUST persist across reloads (for example `localStorage`).

## 6. Functional Requirements
### 6.1 Allowed Inputs
- Backend MUST accept these MIME types:
  - `image/jpeg`
  - `image/png`
  - `image/webp`
  - `image/gif`
  - `image/heic`
  - `image/heif`
  - `image/svg+xml`
- Maximum upload size MUST be configurable via `MAX_UPLOAD_MB` and default to `10`.
- Maximum decoded image width MUST be configurable via `MAX_IMAGE_WIDTH` and default to `8000`.
- Maximum decoded image height MUST be configurable via `MAX_IMAGE_HEIGHT` and default to `8000`.
- Maximum decoded image pixel count MUST be configurable via `MAX_IMAGE_PIXELS` and default to `40000000`.
- If unsupported type or invalid file is uploaded, request MUST fail with clear error response.
- GIF inputs MUST be analyzed using the first frame only.
- All accepted image inputs MUST be sanitized and rasterized to PNG before provider submission.
- Rasterization MUST preserve original pixel resolution.
- PNG rasterization MUST use lossless encoding defaults.
- For SVG, external resources and active content (for example scripts) MUST NOT be allowed.

### 6.2 Classification Behavior
- The system MUST perform binary classification only: `hotdog` or `not_hotdog`.
- The backend MUST not return ambiguous categories to frontend.
- Classification request timeout MUST be configurable via `OPENAI_TIMEOUT_SECONDS` and default to `20`.
- Classification policy: anything the model classifies as hotdog counts as `hotdog`, including real, cartoon, partial, and packaging depictions.

### 6.3 Error Handling (User-Facing)
The UI MUST display a clear, non-technical error message for:
- invalid file type
- file too large
- upload rate limit reached
- network/API timeout
- upstream AI service error
- unknown internal error

The user MUST be able to retry without page reload.

### 6.4 Runtime Observability
- Backend MUST expose service metrics at `GET /metrics`.
- Metrics output SHOULD be compatible with Prometheus text exposition.
- Metrics MUST include at least:
  - HTTP request counts by method/path/status
  - HTTP request duration aggregates by method/path
  - classify outcome counts (`hotdog`/`not_hotdog`)
  - classify error counts by `error.code`
  - local classify rate-limit count

## 7. HTTP/API Contract
### 7.1 Endpoints
- `GET /` returns HTML UI.
- `POST /api/classify` accepts one image and returns classification.
- `GET /healthz` returns liveness status.
- `GET /readyz` returns readiness status.
- `GET /metrics` returns service metrics.

### 7.2 Request: `POST /api/classify`
- Content-Type: `multipart/form-data`
- Required form field name: `image`
- Exactly one file MUST be provided.

### 7.3 Success Response
Status: `200 OK`

```json
{
  "result": "hotdog",
  "request_id": "2f7d5a0e-7e23-4f10-9f10-b8df2c5de4f9",
  "model": "OPENAI_MODEL_VALUE"
}
```

Response fields:
- `result` MUST be `hotdog` or `not_hotdog`.
- `request_id` MUST be present for traceability.
- `model` MUST be the effective model name used.

### 7.4 Error Response
All non-2xx responses MUST use this shape:

```json
{
  "error": {
    "code": "unsupported_media_type",
    "message": "Uploaded file is not a supported image type."
  },
  "request_id": "2f7d5a0e-7e23-4f10-9f10-b8df2c5de4f9"
}
```

Status mapping:
- `400` malformed request or missing file
- `413` file too large
- `415` unsupported media type
- `422` image decode/validation failed
- `429` local IP rate limit or upstream rate limit
- `502` upstream AI provider error
- `504` upstream timeout
- `500` internal server error

### 7.5 Error Code Registry
The `error.code` field MUST use one of the values below:
- `bad_request` (`400`)
- `missing_image` (`400`)
- `file_too_large` (`413`)
- `unsupported_media_type` (`415`)
- `invalid_image` (`422`)
- `rate_limited` (`429`, local IP sliding-window limit)
- `upstream_rate_limited` (`429`, upstream provider limit)
- `upstream_error` (`502`)
- `upstream_timeout` (`504`)
- `internal_error` (`500`)

### 7.6 Health Endpoint Semantics
- `GET /healthz` (liveness) MUST return `200` when the Go API process is started and serving requests.
- `GET /readyz` (readiness) MUST return `200` only when liveness is true and OpenAI API connectivity is confirmed.
- `GET /readyz` MUST return `503` when the OpenAI connectivity check fails or times out.

## 8. AI Integration Requirements
### 8.1 Provider and Model
- OpenAI Responses API MUST be used.
- Model MUST be configurable via `OPENAI_MODEL`.
- API key MUST be provided via `OPENAI_API_KEY`.
- Requests MUST be non-streaming.

### 8.2 Output Contract with Model
Backend MUST enforce deterministic machine-readable output from model:
- expected semantic output: `hotdog` or `not_hotdog`
- backend MUST validate/normalize model output before returning to UI
- if provider output is not parseable or outside allowed values, backend MUST return `502`
- backend SHOULD request strict JSON output in this shape:

```json
{
  "result": "hotdog"
}
```

### 8.3 Prompting and Reliability
- The classification prompt SHOULD instruct strict binary decision.
- Prompt MUST explicitly include the classification policy from section 6.2 (real, cartoon, partial, packaging are valid hotdog depictions).
- Temperature SHOULD be set low (`0` if supported).
- `max_output_tokens` SHOULD default to `32`.
- At most one retry MAY be used for transient provider failures (5xx/timeout/rate-limit).
- Retry backoff SHOULD use exponential backoff with jitter, starting at `300ms`.

## 9. Security and Privacy Requirements
- Backend MUST validate MIME type and decode image safely (do not trust extension only).
- Uploaded images MUST NOT be persisted permanently.
- Temporary files (if used) MUST be deleted immediately after processing.
- EXIF metadata MUST be stripped from uploaded images before provider submission for formats that carry EXIF metadata.
- Backend MUST reject decoded images that exceed configured width, height, or pixel-count limits to prevent decompression-bomb style resource exhaustion.
- Backend MUST enforce upload rate limiting per client IP.
- Rate limiting MUST use a sliding-window policy.
- Rate limiting scope MUST be `/api/classify` only.
- Upload rate limit values MUST be configurable via environment variables.
- API key MUST never be exposed to frontend.
- Logs MUST NOT contain raw image bytes or secrets.
- Responses SHOULD include hardened security headers:
  - `Content-Security-Policy`
  - `X-Content-Type-Options: nosniff`
  - `X-Frame-Options: DENY`
  - `Referrer-Policy: no-referrer`

## 10. Technical Architecture
### 10.1 Backend
- Language: Go.
- Router: `go-chi/chi`.
- Minimum Go version MUST be `1.26+`.
- Backend SHOULD be split into clear packages:
  - HTTP handlers
  - validation/upload
  - AI client
  - domain/result mapping

### 10.2 Frontend
- Server-side rendering MUST use Go `html/template`.
- Client behavior MUST use plain JavaScript.
- Styling MUST use plain CSS.
- No frontend build tool is required.

## 11. Environment Variables
Required:
- `OPENAI_API_KEY`

Optional with defaults:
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
- `LOG_LEVEL` (default: `info`)

Startup MUST fail fast with clear log message if required variables are missing.

## 12. Docker Requirements
- Application MUST be runnable as a single container.
- Docker image SHOULD use multi-stage build.
- Runtime container SHOULD run as non-root user.
- Container MUST expose configurable HTTP port (`PORT`, default `8080`).
- Container MUST provide liveness endpoint at `/healthz`.
- Container MUST provide readiness endpoint at `/readyz`.
- Configuration MUST be environment-variable based only.

## 13. CI/CD Requirements (GitHub Actions)
### 13.1 Workflow Location and Trigger
- Workflow file MUST exist under `.github/workflows/ci-cd.yml`.
- Triggers:
  - pull requests to default branch: run test + build + docker build, no registry push
  - push to default branch: run test + build + docker build + push to GHCR
  - `workflow_dispatch` SHOULD be enabled

### 13.2 Pipeline Stages
Pipeline MUST include at least:
1. Setup Go toolchain with version `1.26+`
2. Go test (`go test ./...`)
3. Go race test (`go test -race ./...`)
4. Go build
5. Browser E2E tests for the upload/classification flow
6. Security checks (`govulncheck` and dependency audit)
7. Docker image build
8. GHCR push (default branch push only)

### 13.5 Manual Smoke Workflow
- Repository SHOULD provide a manual `workflow_dispatch` smoke workflow that runs live checks against OpenAI using repository secrets.
- Smoke workflow SHOULD verify:
  - server startup
  - `/healthz` and `/readyz`
  - one real `/api/classify` request

### 13.3 Image Naming and Tagging
- Registry target MUST be `ghcr.io/<owner>/<repo>`.
- Image tags MUST include:
  - short commit SHA (7 chars)
  - `latest` (for default branch pushes)

### 13.4 Permissions
Workflow MUST use least-privilege permissions and include `packages: write` only where needed for image push.

## 14. Testing and Acceptance Criteria
The implementation is accepted only if all criteria below are met.

### 14.1 Functional Acceptance
- User can upload exactly one valid image.
- User can upload via drag-drop and file picker on desktop.
- On mobile-compatible browsers, camera capture is offered.
- Preview is shown after upload.
- Evaluating state displays dimmed image, spinner, and text `Evaluating...`.
- Result overlay matches required position/style/text for both outcomes.

### 14.2 API Acceptance
- `POST /api/classify` returns valid schema on success.
- Invalid inputs return correct status and error schema.
- Images exceeding configured decoded width/height/pixel limits return `422 invalid_image`.
- Exceeding IP upload limit returns `429` with error code for rate limiting.
- `request_id` is present on both success and error.
- GIF uploads are classified using first frame only.
- `/healthz` reports liveness of the Go API process.
- `/readyz` reports readiness only when OpenAI API connectivity is available.
- `/metrics` returns non-empty metric payload.

### 14.3 Operational Acceptance
- App starts via Docker and serves UI/API.
- `/healthz` returns success when app is healthy.
- `/readyz` returns success only when end-to-end readiness is available.
- CI workflow runs successfully on PR and on default branch push.
- CI includes race/security checks (`go test -race`, `govulncheck`, dependency audit).

### 14.6 Security Header Acceptance
- `GET /` and API endpoints include security headers:
  - `Content-Security-Policy`
  - `X-Content-Type-Options: nosniff`
  - `X-Frame-Options: DENY`
  - `Referrer-Policy: no-referrer`

### 14.4 UI Automation Acceptance
- Automated browser tests MUST verify the upload flow against the running application.
- Tests MUST cover:
  - evaluating state visible while classification is pending
  - successful `hotdog` result overlay
  - successful `not_hotdog` result overlay
  - error state with retry path
- UI automation tests MAY mock `/api/classify` responses to keep runs deterministic and independent of live upstream AI responses.

### 14.5 Visual Regression Acceptance (Optional)
- The project SHOULD maintain Playwright visual snapshots for key UI states:
  - idle page state
  - evaluating state
  - hotdog result overlay
  - not-hotdog result overlay
  - error with retry state
- Visual snapshots MAY run as optional local checks instead of mandatory CI gates.
- Snapshot tests SHOULD use deterministic mocked `/api/classify` responses.

## 15. Open Points
No open points for this version.
Localization is explicitly out of scope and will not be implemented.
