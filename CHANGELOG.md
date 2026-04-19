# Changelog

All notable changes to this project will be documented in this file.

The format is based on Keep a Changelog and follows semantic versioning principles.

## [Unreleased]

### Added
- Security response headers middleware for all endpoints.
- In-process service metrics and `/metrics` endpoint.
- CI quality/security gates (`go test -race`, `govulncheck`, `npm audit`).
- Manual OpenAI smoke workflow (`workflow_dispatch`) for live upstream checks.
- Dependabot configuration for Go, npm, and GitHub Actions dependencies.

## [0.1.0] - 2026-04-19

### Added
- Initial Hotdog Check POC release with:
  - single-image upload flow
  - OpenAI Responses API classification
  - health/readiness endpoints
  - Docker and CI/CD support
  - browser E2E and optional visual regression tests
