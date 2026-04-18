# Hotdog Check Acceptance Report

- Date: 2026-04-18
- Scope baseline: `spec/SPEC.md` (v1.3-draft)
- Verification snapshot: `main` branch local workspace

## Summary
- P0 backlog tasks: `Done`
- P1 backlog tasks: `Done`
- P2 backlog tasks: `Done`
- Automated checks:
  - `go vet ./...` passed
  - `go test ./...` passed
  - `go build ./...` passed

## Spec Section 14 Mapping

### 14.1 Functional Acceptance
- Single image upload flow implemented.
- Drag/drop + file picker + camera input hint implemented.
- Preview + evaluating state implemented (`Evaluating...`, dimmed image, spinner).
- Result overlays implemented for both `Hotdog` and `Not hotdog`.

### 14.2 API Acceptance
- `POST /api/classify` returns:
  - success schema with `result`, `request_id`, `model`
  - standardized error schema with `error.code` + `request_id`
- Upload and decode validations mapped to expected status codes.
- Decoded dimension/pixel limit violations map to `422 invalid_image`.
- Local rate limiting returns `429 rate_limited`.
- Upstream `429` maps to `upstream_rate_limited`.
- `/healthz` and `/readyz` semantics implemented.

### 14.3 Operational Acceptance
- Dockerfile, `.dockerignore`, and GH Actions pipeline implemented.
- CI workflow includes:
  - Go 1.26+ setup
  - test/build
  - docker build
  - GHCR push conditions
  - short SHA + `latest` tags
  - container smoke test for `/healthz` and `/readyz`

## Residual Notes
- Local Docker daemon was not available in this workstation session, so runtime container checks are validated via CI workflow steps rather than local execution.
