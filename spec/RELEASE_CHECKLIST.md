# Release Checklist

## 1. Scope Freeze
- Confirm target version and release date.
- Confirm `spec/SPEC.md` version/date are up to date.
- Confirm backlog items for release are all `Done`.

## 2. Quality Gates
- Run `go test ./...`.
- Run `go test -race ./...`.
- Run `go build ./...`.
- Run `npm ci`.
- Run `npm run test:e2e`.
- Optionally run visual regression tests:
  - set `VISUAL_REGRESSION=1`
  - run `npm run test:e2e:visual`

## 3. Security Gates
- Run `govulncheck ./...`.
- Run `npm audit --audit-level=high`.
- Ensure CI security jobs are green.

## 4. Runtime Verification
- Start app locally (or in container) with real configuration.
- Verify `/healthz` returns `200`.
- Verify `/readyz` returns `200` with valid OpenAI credentials.
- Verify one real `/api/classify` request works end-to-end.
- Verify `/metrics` is available and non-empty.

## 5. Documentation
- Update `CHANGELOG.md`:
  - move relevant changes from `[Unreleased]` to target version section.
- Update `README.md` if run/configuration changed.
- Update `spec/ACCEPTANCE_REPORT.md` with final verification evidence.

## 6. Delivery
- Tag release commit (`vX.Y.Z`).
- Push tag and confirm CI/CD completion.
- Confirm GHCR image tags:
  - short SHA
  - `latest`
