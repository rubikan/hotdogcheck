# Hotdog Check Task Backlog

## 1. Usage Notes
- Source of truth: `spec/SPEC.md` (v1.6-draft, 2026-04-19).
- Priority levels:
  - `P0`: required for first complete delivery
  - `P1`: required hardening for stable POC operation
  - `P2`: useful improvement, not required for first delivery
- Status values: `Todo`, `In Progress`, `Blocked`, `Done`.

## 2. Backlog

| ID | Priority | Task | Depends On | Status | Done Criteria |
|---|---|---|---|---|---|
| T001 | P0 | Initialize Go module and base directory structure | - | Done | Buildable module exists with clear package layout. |
| T002 | P0 | Implement config loader and env validation | T001 | Done | Required vars validated, defaults applied, fail-fast behavior implemented. |
| T003 | P0 | Create HTTP server and chi router setup | T001 | Done | Server starts and routes are wired. |
| T004 | P0 | Implement `GET /` handler with template rendering | T003 | Done | Base UI page renders successfully. |
| T005 | P0 | Implement `GET /healthz` liveness endpoint | T003 | Done | Returns `200` when process is running and serving. |
| T006 | P0 | Implement `GET /readyz` readiness endpoint | T003, T012 | Done | Returns `200` only when OpenAI connectivity is available, else `503`. |
| T007 | P0 | Implement multipart upload parser for single `image` file | T003 | Done | Rejects missing/multiple files and supports required field name. |
| T008 | P0 | Enforce MIME allowlist and max upload size | T007, T002 | Done | Correctly returns `415`/`413` with mapped `error.code`. |
| T009 | P0 | Implement safe image decode pipeline | T007 | Done | Invalid/decode-failing images return `422 invalid_image`. |
| T010 | P0 | Implement GIF first-frame extraction | T009 | Done | Animated GIF classification uses first frame only. |
| T011 | P0 | Implement SVG sanitization (deny external/active content) | T009 | Done | Unsafe SVG content is rejected/sanitized according to spec. |
| T012 | P0 | Implement universal PNG rasterization + EXIF stripping | T009, T010, T011 | Done | All accepted formats become lossless PNG at original resolution before AI call. |
| T013 | P0 | Implement OpenAI Responses API client (non-streaming) | T002 | Done | Client can send image+prompt request and parse provider response envelope. |
| T014 | P0 | Implement strict model output parsing (`hotdog`/`not_hotdog`) | T013 | Done | Non-conforming output maps to `502 upstream_error`. |
| T015 | P0 | Implement classify service orchestration | T008, T012, T013, T014 | Done | End-to-end service returns binary result reliably. |
| T016 | P0 | Implement `POST /api/classify` success schema | T015 | Done | Returns `200` with `result`, `request_id`, `model`. |
| T017 | P0 | Implement standardized error response envelope | T003 | Done | All non-2xx responses return spec-compliant error schema with `request_id`. |
| T018 | P0 | Implement error status and `error.code` mapping registry | T017 | Done | All defined codes are used consistently by endpoint and services. |
| T019 | P0 | Implement deterministic classification prompt policy | T013 | Done | Prompt enforces strict binary output and includes policy for real/cartoon/partial/packaging hotdogs. |
| T020 | P0 | Implement timeout + single retry with jittered exponential backoff | T013, T002 | Done | Timeout/retry behavior matches spec defaults and boundaries. |
| T021 | P0 | Build frontend upload interactions (drag/drop/picker/mobile capture) | T004 | Done | User can select one image via all required methods. |
| T022 | P0 | Build preview and evaluating UI state | T021, T016 | Done | Preview, dimming, spinner, and `Evaluating...` display correctly. |
| T023 | P0 | Build result overlays (hotdog/not hotdog) per references | T022 | Done | Overlay position, text, and icon semantics match visual requirements. |
| T024 | P0 | Implement user-facing error state and retry behavior | T022, T017 | Done | Clear non-technical errors shown and retry works without reload. |
| T025 | P0 | Implement theme system (system default + override persistence) | T004 | Done | Theme override persists across reloads. |
| T026 | P1 | Implement per-IP sliding-window rate limiting for `/api/classify` | T003, T002 | Done | Local rate limit returns `429 rate_limited`; scope only `/api/classify`. |
| T027 | P1 | Map upstream provider `429` to `upstream_rate_limited` | T013, T018 | Done | Upstream limits are distinguishable in API responses. |
| T028 | P1 | Add structured logging with request correlation | T003 | Done | Logs include request context and avoid secrets/media bytes. |
| T029 | P1 | Add Dockerfile (multi-stage, non-root runtime) | T001 | Done | Container builds and runs app on configured port. |
| T030 | P1 | Validate container health/readiness endpoints | T029, T005, T006 | Done | `/healthz` and `/readyz` behave as specified in container runtime. |
| T031 | P1 | Create GitHub Actions workflow skeleton | T001 | Done | Workflow exists at `.github/workflows/ci-cd.yml`. |
| T032 | P1 | Add CI jobs for Go 1.26+ test and build | T031 | Done | PR/default branch runs tests and build successfully. |
| T033 | P1 | Add Docker build + GHCR publish conditions | T031, T029 | Done | PR builds image without push; default branch pushes tags. |
| T034 | P1 | Implement image tagging (short SHA + latest) | T033 | Done | Published image tags match spec. |
| T035 | P1 | Add unit tests for validation, transform, mapping, rate limiting | T008, T010, T011, T012, T018, T026 | Done | Core logic has focused unit coverage and passes in CI. |
| T036 | P1 | Add integration tests for `/api/classify` and health endpoints | T016, T017, T018, T006 | Done | Endpoint behavior validated for happy path and key failures. |
| T037 | P1 | Add documentation for local run, env vars, docker run | T002, T029 | Done | Setup/run docs are sufficient for new contributors. |
| T038 | P2 | Add OpenAI connectivity check caching/throttling for `/readyz` | T006 | Done | Readiness checks avoid excessive upstream calls while staying accurate. |
| T039 | P2 | Add extended sample corpus for format and edge-case testing | T035 | Done | Regression set includes JPEG/PNG/WEBP/GIF/HEIC/HEIF/SVG cases. |
| T040 | P2 | Add CI optimization (module/cache tuning) | T032 | Done | CI runtime optimized without behavior regressions. |
| T041 | P2 | Centralize API `error.code` constants and enforce registry usage | T018 | Done | All backend layers reuse one shared code registry and reject unknown response codes. |
| T042 | P2 | Upgrade app/request logs to structured JSON with validated log levels | T028 | Done | Logs are structured JSON with UTC RFC3339 timestamps and `LOG_LEVEL` is validated at startup. |
| T043 | P2 | Add hard request-body limit guard for `/api/classify` | T008 | Done | Oversized multipart bodies are rejected early with `413 file_too_large`. |
| T044 | P2 | Expand README API/ops notes to match implemented behavior | T037 | Done | Documentation includes formats, error codes, and logging behavior as implemented. |
| T045 | P2 | Add configurable decoded image width/height/pixel limits | T009, T002 | Done | Upload pipeline enforces max dimensions and pixel count before expensive processing. |
| T046 | P2 | Enforce SVG rasterization dimension guard before allocation | T011, T045 | Done | Oversized SVG dimensions are rejected before raster target allocation. |
| T047 | P2 | Add regression tests for decoded-dimension and pixel-limit enforcement | T045, T046 | Done | Unit tests cover oversized raster and SVG cases with `422 invalid_image` mapping. |
| T048 | P2 | Extend spec/docs with decoded image limit configuration and acceptance criteria | T037 | Done | SPEC and README document new env vars and expected API behavior. |
| T049 | P2 | Add Playwright-based browser E2E suite for core UI flow | T021, T022, T023, T024 | Done | Browser tests cover evaluating state, both result overlays, and error+retry behavior. |
| T050 | P2 | Integrate UI E2E suite into CI workflow | T049, T031 | Done | GitHub Actions runs E2E tests and publishes artifacts for failures. |
| T051 | P2 | Update spec/docs for mandatory UI automation acceptance | T049, T050 | Done | SPEC/README/plan/acceptance docs include E2E coverage requirements and run instructions. |
| T052 | P2 | Add Playwright visual snapshot regression suite for key UI states | T049 | Done | Snapshot tests cover idle/evaluating/hotdog/not-hotdog/error states with deterministic mocks. |
| T053 | P2 | Capture and commit baseline visual snapshots | T052 | Done | Baseline snapshot artifacts are generated and committed for visual regression checks. |
| T054 | P2 | Document optional visual regression workflow | T052, T037 | Done | README and SPEC explain how and when to run visual snapshot tests. |
| T055 | P2 | Create backlog tranche `T055`-`T075` for post-POC hardening and release readiness | T054 | Done | New tasks are explicitly defined with dependencies and done criteria. |
| T056 | P2 | Align SPEC to v1.6 for security/observability/release operations scope | T055 | Done | SPEC captures new runtime security, metrics, and CI quality expectations. |
| T057 | P2 | Implement security headers middleware across UI/API responses | T003 | Done | Responses include CSP, nosniff, frame deny, and referrer policy headers. |
| T058 | P2 | Add integration tests validating security headers | T057, T036 | Done | Tests assert required security headers on representative endpoints. |
| T059 | P2 | Implement in-process service metrics store | T003 | Done | Metrics collector tracks HTTP and classify counters/duration aggregates. |
| T060 | P2 | Add HTTP metrics middleware for method/path/status and duration collection | T059, T003 | Done | Request metrics are automatically recorded for all endpoints. |
| T061 | P2 | Close localization decision as permanently out-of-scope | T056 | Done | SPEC open points remove localization and document explicit non-goal. |
| T062 | P2 | Instrument classify pipeline with outcome/error/rate-limit metrics | T059, T015, T026 | Done | Classify success, error codes, and local rate-limit events are counted. |
| T063 | P2 | Expose `GET /metrics` endpoint | T059, T060 | Done | Metrics endpoint returns non-empty Prometheus-style payload. |
| T064 | P2 | Add integration tests for `/metrics` content and format basics | T063, T036 | Done | Tests validate endpoint availability and key metric lines. |
| T065 | P2 | Add CI race-detector gate (`go test -race ./...`) | T031, T032 | Done | Pipeline runs race tests and fails on data-race findings. |
| T066 | P2 | Add CI `govulncheck` gate for Go dependency vulnerabilities | T031, T032 | Done | Pipeline installs and executes govulncheck for the module. |
| T067 | P2 | Add CI npm dependency audit gate (`npm audit`) | T031, T050 | Done | Pipeline audits npm dependencies with high/critical threshold. |
| T068 | P2 | Add manual live OpenAI smoke workflow (`workflow_dispatch`) | T031, T013 | Done | Dedicated workflow validates health/readiness/classify with real secret. |
| T069 | P2 | Document live smoke workflow and required secrets | T068, T037 | Done | Docs describe triggering workflow and secret prerequisites. |
| T070 | P2 | Add release checklist document for repeatable delivery | T037 | Done | Checklist includes quality, security, runtime, and publication steps. |
| T071 | P2 | Add baseline changelog for release tracking | T070 | Done | Repository includes changelog with unreleased + initial release entries. |
| T072 | P2 | Add developer quality command shortcuts for dependency audit | T067, T037 | Done | Package scripts expose repeatable local audit command. |
| T073 | P2 | Add Dependabot configuration for Go/npm/Actions ecosystems | T031 | Done | Automated dependency update policy is configured in repository. |
| T074 | P2 | Update implementation plan and README for new hardening tranche | T056, T069, T070 | Done | Plan and README reflect metrics, security, quality gates, and release flow. |
| T075 | P2 | Update acceptance report to include security/metrics/quality evidence | T058, T064, T065, T066, T067, T074 | Done | Acceptance report captures verification for all new tranche items. |

## 3. Suggested Execution Order
1. Complete `T001` to `T020` first to establish backend core and AI pipeline.
2. Complete `T021` to `T025` for end-user functionality.
3. Complete `T026` to `T034` for operational hardening and delivery.
4. Complete `T035` to `T037` to secure acceptance readiness.
5. Treat `T038` to `T040` as optional enhancements after first release.

## 4. Release Readiness Gate
First implementation release can be approved when:
- All `P0` tasks are `Done`.
- `P1` tasks `T026` to `T034` are `Done`.
- Test tasks `T035` and `T036` are `Done`.
