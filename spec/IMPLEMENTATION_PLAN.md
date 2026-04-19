# Hotdog Check Implementation Plan

## 1. Purpose
This plan translates `SPEC.md` into a practical delivery sequence for implementation, testing, and release.

## 2. Scope Baseline
Implementation scope is strictly aligned to `spec/SPEC.md` version `1.6-draft` dated `2026-04-19`.

## 3. Delivery Strategy
- Build vertical slices early to reduce integration risk.
- Keep architecture simple for POC constraints.
- Reach a runnable end-to-end baseline first, then harden.
- Validate each milestone with objective acceptance checks.

## 4. Target Architecture (POC)
- Go backend with `go-chi/chi`.
- Server-rendered UI using Go `html/template`.
- Plain JavaScript and CSS frontend behavior.
- OpenAI Responses API integration for classification.
- Single container Docker runtime.
- GitHub Actions CI/CD for test/build/image publishing.

## 5. Milestones

### M1: Project Bootstrap and Skeleton
Goals:
- Initialize Go module and package structure.
- Add HTTP server with routes: `/`, `/api/classify`, `/healthz`, `/readyz`.
- Add config loading from environment variables with fail-fast validation.

Exit Criteria:
- App starts locally and serves placeholder UI at `/`.
- Health endpoints return expected baseline responses.
- Config validation fails startup when required secrets are missing.

### M2: Upload Intake and Media Processing
Goals:
- Implement multipart upload for a single `image` field.
- Enforce MIME allowlist and upload size limit.
- Implement secure decoding pipeline.
- Implement preprocessing rules:
  - GIF first frame only
  - SVG sanitization with no external/active content
  - decoded width/height/pixel guard before expensive image processing
  - rasterize all accepted formats to PNG (lossless, source resolution)
  - EXIF stripping

Exit Criteria:
- Invalid inputs produce correct status codes and `error.code` values.
- Valid sample files across all supported formats are accepted.
- Preprocessed output consistently produces PNG bytes for model input.

### M3: OpenAI Classification Integration
Goals:
- Implement OpenAI Responses API client (non-streaming).
- Build deterministic prompt and strict result extraction.
- Return only `hotdog` / `not_hotdog`.
- Add timeout, one retry with exponential backoff + jitter.

Exit Criteria:
- `POST /api/classify` returns required success/error schemas.
- Unknown/invalid model output is mapped to `502 upstream_error`.
- Request IDs are included in all responses.

### M4: UI States and User Flow
Goals:
- Implement upload UI interactions (drag/drop, picker, mobile capture hint).
- Implement preview behavior.
- Implement evaluating state (`Evaluating...`, dimmed preview, spinner).
- Implement final overlays matching visual references.
- Add theme system (system default + persisted override).
- Add clear retry path for all user-facing error conditions.

Exit Criteria:
- End-to-end user flow is functional from upload to result.
- Overlay/text/position behavior matches `SPEC.md`.
- Theme override persists across reloads.

### M5: Rate Limiting and Operational Hardening
Goals:
- Implement per-IP sliding-window rate limiting for `/api/classify` only.
- Distinguish local and upstream rate limit responses.
- Finalize `/readyz` behavior with OpenAI connectivity checks.
- Add structured logging and avoid secret/media leakage.

Exit Criteria:
- Exceeding local rate limit returns `429 rate_limited`.
- Upstream rate limits return `429 upstream_rate_limited`.
- `/readyz` returns `200` only when OpenAI connectivity is available; otherwise `503`.

### M6: Docker and CI/CD
Goals:
- Add production Dockerfile (multi-stage preferred, non-root runtime).
- Confirm container serves app and health endpoints.
- Add GitHub Actions workflow with Go `1.26+` setup.
- Implement PR and default-branch behavior for test/build/docker/push.
- Tag images with short SHA and `latest`.

Exit Criteria:
- Container starts and passes liveness/readiness checks.
- CI passes on pull request and default-branch push.
- GHCR image publication works on default branch pushes.

### M7: Final Verification and Handover
Goals:
- Execute acceptance checklist from `SPEC.md` section 14.
- Run browser automation tests for upload/evaluating/result/error+retry flow.
- Run optional visual snapshot regression checks for key UI states.
- Close known gaps, document run instructions and env vars.
- Freeze implementation for review.

Exit Criteria:
- All acceptance criteria met or explicitly tracked as defects.
- Documentation is complete enough for handoff to another agent/developer.

### M8: Post-POC Hardening and Release Operations
Goals:
- Add runtime security headers for UI/API responses.
- Add `/metrics` endpoint and classify/HTTP service metrics.
- Expand CI with race, vulnerability, and dependency-audit quality gates.
- Add manual live OpenAI smoke workflow for secrets-backed validation.
- Add governance artifacts (release checklist, changelog, dependency update policy).

Exit Criteria:
- Security headers verified by integration tests.
- `/metrics` endpoint is available and validated by tests.
- CI quality/security gates are present and enforced.
- Manual smoke workflow is documented and runnable via `workflow_dispatch`.
- Release checklist and changelog exist and are maintained.

## 6. Cross-Cutting Practices
- Keep API schemas stable and versioned in code.
- Treat all upload input as untrusted data.
- Keep functions small and testable.
- Add unit tests for validation, transformation, mapping, and rate limit logic.
- Add integration tests for key endpoint paths and status mapping.

## 7. Risks and Mitigations
- HEIC/HEIF decoding support may vary by library/platform.
  - Mitigation: pick a proven library early and add format-focused tests.
- SVG sanitization complexity can introduce security gaps.
  - Mitigation: sanitize then rasterize, deny-by-default for unsupported constructs.
- Upstream AI behavior may vary.
  - Mitigation: strict output contract, normalization, and defensive error mapping.

## 8. Definition of Done
- Code fulfills all `MUST` requirements in `SPEC.md`.
- CI pipeline is green.
- Docker image is buildable and runnable.
- Acceptance criteria in `SPEC.md` section 14 pass.
