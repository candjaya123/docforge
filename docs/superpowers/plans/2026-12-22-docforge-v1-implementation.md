# DocForge v1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. This is a proposed execution plan; review product decisions before implementation.

**Goal:** Deliver the complete local DocForge v1 workflow, from project registration and document creation through validated QC and a trustworthy dashboard, on explicitly tested platforms and agent runtimes.

**Architecture:** Keep `skills/docforge/` as the single source for agent instructions and templates. Add one Go core shared by CLI and a loopback HTTP server; store active project data only in each project's `.docforge/`, with a small user registry containing paths and IDs. Embed a read-first web UI in the Go binary. AI judgment remains in the skill; parsing, validation, hashes, writes, QC metrics, and readiness gates are deterministic.

**Tech Stack:** Go standard library where sufficient; a Markdown AST parser and strict YAML decoder selected and pinned during Task 1; TypeScript, React, and Vite for the dashboard; Python standard library remains only for the existing skill installer and package tests. No runtime database, Node installation, LLM API key, or network service is required for the installed binary.

**Spec:** [DocForge Master Development Plan](../../../DocForge_Master_Development_Plan.md), especially §§1–11. The existing [skill contract](../../../skills/docforge/references/documents.md), fixtures, and [skill implementation plan](2026-12-07-docforge-skill.md) are inputs, not proof that the new CLI exists.

## Definition of usable

“100% usable” means every v1 Definition of Done item and applicable AT-01–AT-24 passes on each **declared supported** platform and runtime. It does not mean every model, operating system, project, or generated document is guaranteed correct. A release must disclose untested combinations and must never turn an unknown QC result into PASS or release approval.

## Global constraints

- Active files are `<project>/.docforge/project.yaml` and at most one active `PRD.md`, `TDD.md`, `INFRA.md`, `TASKS.md`, and `QC.md`; create no empty document placeholders or global document copies.
- Project schema version is `1`; preserve stable IDs, UTF-8, LF/CRLF input, human-readable Markdown, and existing source files. Reject unsupported versions and malformed syntax with diagnostics.
- Project identity is UUID. Registry loss and project moves are recoverable; duplicate copies of one UUID require an explicit relink or fork decision.
- Core runs offline. No production deployment, browser shell execution, credential broker, telemetry, or automatic source-code changes are included in v1.
- `READ-ONLY` and `DRY-RUN` cause zero writes. Material approval is a human review of a specific content hash and scope; do not claim cryptographic proof of identity.
- QC expected results derive from the saved PRD. PASS/FAIL need actual result, actor, timestamp, environment/build or justified equivalent, and evidence. Stale results never count as current PASS.
- Bind the dashboard to `127.0.0.1` by default. Reject hostile hosts/origins, path escapes, unsafe Markdown, oversized requests, and secret exposure.
- Release support is limited to platform and agent/version combinations actually smoke tested. Keep the current skill-only release usable throughout development.

## Approach and delivery order

The master plan proposes a Go core plus embedded web UI. Build one complete vertical path first: register → save PRD → validate → generate and record QC → inspect in dashboard. Then deepen approval, change impact, hardening, and cross-platform packaging. A CLI-only release would leave the v1 dashboard requirement unmet; a dashboard-first release would show unvalidated status. Neither is the v1 target.

Each task below ends with a reviewable, independently testable result. Tasks 1–7 create the command-line product, Tasks 8–9 provide the local dashboard, and Tasks 10–11 close agent integration and release. For every behavior change: write the failing test, run it, implement the smallest passing change, run the focused and existing regression tests, and review the diff. Because this checkout has no `.git` metadata, commit steps begin only after the repository is placed under version control; do not auto-initialize Git merely to execute this plan.

## File map

| Path | Responsibility |
|---|---|
| `cmd/docforge/main.go`, `internal/cli/` | Command parsing, text/JSON output, stable exit codes; no business rules. |
| `internal/project/` | Root selection, UUID identity, init/register/relink, small global registry. |
| `internal/document/` | Markdown/YAML parse, canonical entities, template access, content and entity fingerprints. |
| `internal/validation/` | Structural and cross-document diagnostics; no AI semantic claims. |
| `internal/platform/` | Canonical path checks, bounded reads, project locks, atomic replacement. |
| `internal/workflow/` | Approval, dependency impact, stale state, scoped readiness. |
| `internal/qc/` | Case links, result records, coverage and pass-rate formulas. |
| `internal/context/` | Selective, secret-filtered project context for agents. |
| `internal/server/` | Loopback HTTP, read API, embedded static assets, request security. |
| `web/` | Read-first dashboard, accessible navigation and states. |
| `tests/fixtures/` | Synthetic valid, invalid, changed, moved, secret, and hostile projects. |
| `tests/evals/` | Agent behavior scenarios and measured runtime results. |
| `scripts/`, `docs/` | Builds, packaging, installation, troubleshooting, compatibility evidence. |

## Review focus

These cases can hurt real users even when ordinary fixtures pass. The owning tasks below must test them:

1. A project root is a symlink/junction or a source path escapes the project: deny access and leave files intact (Tasks 2–4).
2. A manual editor changes a document between preview and write: reject the stale hash and preserve the manual edit (Task 4).
3. One AC changes while another QC case retains a valid PASS: invalidate only the linked result, and show the old result as history (Tasks 6–7).
4. A PASS record has missing or secret-bearing evidence: reject or redact it; never display the secret in CLI/API/UI (Tasks 7–9).
5. The registry is absent, a project moved, or the dashboard opens with no project: show a recoverable state rather than fake health (Tasks 2, 8–9).

---

### Task 1: Freeze executable contracts and establish the Go build

**Files:** Create `go.mod`, `cmd/docforge/main.go`, `internal/cli/cli.go`, `internal/cli/cli_test.go`, `internal/document/schema.go`; update `skills/docforge/references/documents.md` only for approved clarifications; add CI configuration appropriate to the repository host once known.

**Interface:** `docforge version`, `docforge doctor --json`, and `docforge --help`; JSON envelope with `schema_version`, data or diagnostics, and exit codes `0` success, `1` validation, `2` invalid input, `3` conflict, `4` denied, `5` IO/unavailable.

- [x] Write tests asserting version/help output, JSON envelope, exit codes, and no stdout secret on error; run them red.
- [x] Fix exact grammar, allowed fields/enums, approval metadata, dependency fingerprint version, and canonical hash rules against the existing five templates and fixtures. Record decisions in `schema.go` and the document contract; resolve contradictions before parser work.
- [x] Select compatible maintained Markdown/YAML libraries, pin versions and licenses, implement CLI skeleton, then run `go test ./...` and `go vet ./...` green.
- [x] Run existing `python -m unittest discover -s tests/install -p 'test_*.py'`; confirm the skill-only package remains unchanged and usable.

**Gate:** A buildable offline binary with stable command/error conventions and a frozen schema for subsequent tasks. Covers the foundation for AT-12 and AT-17.

### Task 2: Project identity, registration, and recovery

**Files:** Create `internal/project/project.go`, `internal/project/registry.go`, matching `_test.go` files; add `internal/cli/project.go`; add synthetic moved/duplicate projects under `tests/fixtures/project/`.

**Interface:** `init --parent PATH --name NAME`, `register --project PATH`, `projects list --json`, `projects relink --id UUID --path PATH`; `Resolve` returns a canonical root and UUID or a typed conflict.

- [x] Test empty-folder init, existing-repo import, nested working directory, repeated init/register, moved project, lost registry, and duplicate UUID copy; run focused tests red.
- [x] Implement root and registry operations without modifying application source or overwriting existing `.docforge/` data. Store only UUID, path, and timestamps in the user registry.
- [x] Test symlink/junction roots and the ambiguous parent with two projects; reject alias roots safely and require the canonical path.
- [x] Run `go test ./internal/project ./internal/cli` and a CLI fixture smoke; verify unchanged source-file hashes.

**Gate:** Project identity survives restart and move, and registration is idempotent. Covers AT-01, AT-13, and relevant AT-19/21.

### Task 3: Parse and validate the five document contracts

**Files:** Create `internal/document/parse.go`, `internal/document/hash.go`, `internal/validation/validation.go`, their `_test.go` files, and `internal/cli/docs_read.go`; extend existing valid/invalid fixtures only where the frozen contract requires it.

**Interface:** `docs get KIND --project PATH`, `docs validate --project PATH --target KIND|ALL --json`. Diagnostics carry code, severity, document, entity, message, and action; preserve exact source line where possible.

- [x] Write fixture tests for all five valid documents, malformed frontmatter, duplicate IDs, dangling links, wrong document kind, unsupported schema, unknown core fields, CRLF, Unicode, empty/oversized input, and untrusted source paths; run red.
- [x] Enforce documented status/priority/state/type/execution enums and reject unknown top-level fields on known entity kinds, with focused tests.
- [x] Parse YAML strictly and Markdown by AST; build entity/link indexes and versioned content/entity hashes. Keep semantic AI judgment out of the validator.
- [x] Validate cross-document link types, AC ownership, and source containment; report unresolved required values and never read `.env`, private keys, `.git`, or build directories as context.
- [x] Run `go test ./internal/document ./internal/validation ./internal/cli` and compare diagnostics against fixture expectations.

**Gate:** Humans receive actionable errors without silent repair. Covers AT-12, AT-14/15 for the parser boundary, and AT-21.

### Task 4: Safe document writes and optimistic concurrency

**Files:** Create `internal/platform/files.go`, `internal/platform/lock.go`, `internal/platform/*_test.go`, `internal/cli/docs_write.go`; keep candidate input in stdin or memory.

**Interface:** `docs diff KIND --project PATH --stdin`, `docs write KIND --project PATH --expect-hash HASH --stdin`; a successful write returns new hash and changed IDs.

- [x] Test dry-run/diff zero writes, wrong root, stale hash, simultaneous writers, interrupted replacement, disk/permission failure, unsafe path, and cleanup of owned temporary files; run red.
- [x] Implement bounded stdin, candidate validation, project lock, hash recheck inside the lock, same-filesystem temporary file, durable replacement as supported per platform, and rollback/error reporting. Never overwrite source files or create permanent candidate copies.
- [x] Test a manual edit after preview: the write returns exit `3` and leaves the manual bytes unchanged. Test external editor races as best effort and document the limit.
- [x] Run focused race tests where supported and full `go test ./...`; inspect destination and temp inventory after injected failures.

**Gate:** One document write is safe and conflict-aware; no claim of multi-file atomicity. Covers AT-11, AT-19, AT-21, and the write part of AT-23.

### Task 5: Selective context and basic status

**Files:** Create `internal/context/context.go`, `internal/workflow/status.go`, their `_test.go` files, and `internal/cli/context_status.go`.

**Interface:** `context --project PATH --scope PROJECT|MODULE:name|FEATURE:name|ID --json`, `status --project PATH --json`, `doctor --json`. Status distinguishes ABSENT, DRAFT, IN_REVIEW, APPROVED, and computed NEEDS_REVIEW, plus `unknown` where evidence is absent.

- [x] Test scoped retrieval, missing document, unknown ID, source injection text, secret fixtures, empty project, and no LLM key/network; run red.
- [x] Keep CLI context bounded to saved `.docforge/` documents and have the skill distinguish documented, observed, proposed, and unknown facts; do not ingest arbitrary project files.
- [x] Implement structural status and doctor from actual files/capabilities; do not calculate release-ready until QC and approval tasks are complete.
- [x] Run CLI JSON snapshot tests and the full Go suite offline.

**Gate:** An agent can resume from files without transcript memory and without secret exposure. Covers AT-04, AT-15, AT-17, and part of AT-18.

### Task 6: Approval, dependency fingerprints, and change impact

**Files:** Create `internal/workflow/approval.go`, `internal/workflow/impact.go`, `_test.go` files, and `internal/cli/workflow.go`; update document examples for finalized approval metadata.

**Interface:** `docs approve KIND --project PATH --scope SCOPE --expect-hash HASH`, `impact --project PATH --changes-only --json`; approval records actor, UTC time, scope, hash, and algorithm version. A human must explicitly invoke approval after seeing the target diff.

- [x] Test approval of exact hash/scope, changed content after approval, new/retired ID, one changed AC, unrelated entity, missing fingerprint, and partial multi-document sync; run red.
- [x] Implement versioned fingerprints and a dependency graph from PRD to TDD/TASKS/QC and relevant INFRA, then to task/QC consumers. Report affected and unknown links separately.
- [x] Mark only affected derived entities NEEDS_REVIEW. Preserve untouched approvals/results; retain prior result history when invalidating a QC case.
- [x] Run focused impact tests and `go test ./...`; compare before/after manifests to prove unrelated documents were not rewritten.

**Gate:** Human approval cannot survive a changed hash, and impact is scoped. Covers AT-03, AT-10, and AT-23.

### Task 7: QC records, metrics, and release readiness

**Files:** Create `internal/qc/qc.go`, `internal/qc/metrics.go`, `internal/qc/record.go`, matching `_test.go` files, `internal/workflow/readiness.go`, and `internal/cli/qc.go`.

**Interface:** `qc coverage --project PATH --json`, `qc record --project PATH --case TC-ID --stdin`, `status --project PATH --json`. Record input includes actual result, actor, UTC execution time, environment/build or justified equivalent, evidence reference/attestation, and expected content hash.

- [x] Test missing PRD, unapproved PRD, ambiguous AC, uncovered approved AC, zero denominator (`N/A`), PASS without evidence, stale PASS, FAIL/blocker, skipped case, and one unrelated valid PASS; run red.
- [x] Separate case planning from execution records. Reject unsupported status transitions or missing evidence; sanitize evidence and preserve previous result on invalidation.
- [x] Compute requirement coverage, AC coverage, executed coverage, pass rate, and all excluded counts independently. Gate release on approved scope, current target-build results, no blocking defect, and explicit operational approvals; show reasons, not a single AI score.
- [x] Run full Go suite and CLI end-to-end scenario: approved PRD → linked QC → recorded result → changed AC → only related case stale → readiness blocked.

**Gate:** QC and release status are reproducible from files, never inferred from agent prose. Covers AT-06–10 and AT-20.

### Task 8: Secure loopback server and read API

**Files:** Create `internal/server/server.go`, `internal/server/api.go`, `internal/server/security.go`, matching `_test.go` files, and `internal/cli/serve.go`.

**Interface:** `serve --bind 127.0.0.1 --port 8765`; read endpoints for project list/detail, allowlisted document kind, traceability, QC, INFRA metadata, and diagnostics. Registration/relink stay in CLI for v1 unless a fully tested same-origin write path is added.

- [x] Test empty/missing/moved registry, changed document refresh, hostile Host/Origin, non-loopback bind, path traversal, encoded path, oversized payload, secret fixture, and malicious Markdown; run red.
- [x] Serve bounded JSON from the same Go services as CLI; enforce UUID and document-kind allowlists, loopback binding, origin/host checks, restrictive CSP, no CORS, and no arbitrary path or command endpoint.
- [x] Embed built static assets; reject unsafe HTML and remote media fetches in document display. If a state-changing HTTP endpoint is later added, require local session plus CSRF tests before enabling it.
- [x] Run HTTP integration tests with a real loopback listener and full Go suite. The packaged final11 listener returned the embedded dashboard and doctor/project APIs on 127.0.0.1, then stopped cleanly.
- [ ] Repeat the full core smoke on a host with network access disabled.

**Gate:** Server works offline, cannot expose workspace paths or secrets through untrusted requests, and reflects current CLI state. Covers AT-14–17 and AT-22.

### Task 9: Read-first dashboard

**Files:** Create `web/package.json`, lockfile, Vite/TypeScript config, `web/src/` views/components/tests, and embedded build wiring in `internal/server/`; add accessibility/browser tests.

**Interface:** Overview, projects, project detail with five document tabs, diagnostics, traceability, QC, INFRA, and doctor. Display current/unknown/stale states and `N/A` explicitly. Use a single read API client.

- [x] Write component tests for empty registry, missing file, moved project, stale result, zero denominator, malformed document, and escaped Markdown; run red.
- [x] Implement concise navigation and read-only views, manual refresh plus visible-tab polling, loading/error states, and no fabricated health score.
- [x] Show saved QC case details, evidence, and prior result history in the QC view; keep rendering inert text.
- [x] Complete keyboard/contrast checks and browser end-to-end fixture across CLI edits and refreshed dashboard state.
- [x] Build assets and run a browser end-to-end fixture: create/edit via CLI, refresh UI, inspect exact changed status; verify no Node runtime is needed for the installed binary.
- [x] Run frontend typecheck/tests/build, Go tests, and a keyboard/accessibility check on core pages.

**Gate:** A user can inspect truthful project health and QC without using the CLI for reading. Covers AT-16, AT-17, and AT-24.

### Task 10: Bind the existing skill to the real CLI

**Files:** Update `skills/docforge/SKILL.md`, routed references under `skills/docforge/references/`, `tests/evals/skill-cases.md`, and measured `tests/evals/skill-results.md`.

**Interface:** Skill probes installed `docforge --help`/version, uses actual commands for project/doc/QC operations, and states when CLI is absent. It still asks for material decisions and never invents PASS or approval.

- [x] Write evaluation cases for INIT/IMPORT twice, PRD interview/improvement, read-only query, material review, QC from PRD, actual result recording, one AC change, runtime switch, prompt injection, and missing CLI; capture before/after file manifests.
- [x] Update skill references only after CLI behavior is proven. Keep single canonical templates and existing installer ownership semantics.
- [ ] Run the complete behavioral evaluation set on fresh agent contexts. The current evidence includes a PRD DRAFT write through the packaged CLI and read-only resume; QC and other runtime cases remain open. Record runtime/model/version, expected versus observed behavior, failures, and retests.
- [x] Rebuild the 11-file skill package only after its content passes validation; rerun the Python installer/release suite.

**Gate:** The skill actually drives the binary for tested runtimes and falls back honestly when unavailable. Covers AT-02–06, AT-18, and AT-19.

### Task 11: Compatibility, dogfood, packaging, and release decision

**Files:** Add build/release scripts, capability matrix, install/upgrade/uninstall/troubleshooting docs; update `README.md` and `tests/evals/skill-results.md`; dogfood only on a non-confidential project.

**Interface:** Per-platform archive contains binary, canonical skill, README, and third-party notices; an adjacent checksum file verifies the archive. `docforge doctor`, install, upgrade, and uninstall have documented commands. Uninstall preserves every project `.docforge/` directory.

- [x] Pin frontend direct dependency versions and document the Go/npm license inventory; generate third-party notices from the licenses linked into the product binary.
- [x] Run `gofmt`, `go vet`, `go test`, frontend typecheck/tests/build, Python suite, archive byte/hash checks, and offline packaged-binary smoke.
- [ ] Execute AT-01–AT-24 in a traceable matrix. The initial matrix and evidence limits are recorded in `docs/acceptance-results.md`, but several cases remain PARTIAL. For each platform/runtime claimed supported, test real install, discovery, read, write, GRILL, QC, dashboard, update, and uninstall; record exact versions and limitations. Start with Windows x64, add Linux x64/macOS only after actual smoke passes.
- [ ] Dogfood a full project flow on non-confidential material: idea/import → approved PRD → TDD/INFRA/TASKS/QC → actual test evidence → changed requirement → stale/retest → dashboard/readiness → agent restart → project move/relink. Compare file manifests before/after and inspect secret exposure.
- [x] Review all v1 DoD checkboxes against available evidence, publish the remaining blocker list in `docs/acceptance-results.md`, and retain the `0.2.0-preview` label. Full v1 release approval remains open until the applicable gates pass.

**Gate:** One tested, installable, recoverable, offline v1 release with explicit capability limits. Covers remaining AT-01–24 and the product DoD.

## Acceptance matrix and checkpoints

| Acceptance test | Owning task(s) | Evidence required |
|---|---|---|
| AT-01 | 2 | Repeated init/import preserves identity and source bytes. |
| AT-02 | 10 | Sparse idea produces sourced draft and questions, without invented rules. |
| AT-03 | 6, 10 | Conflict and material change receive scoped diff and human review. |
| AT-04 | 5, 10 | Query cites saved document/source and makes no writes. |
| AT-05 | 10 | Small-project recommendation is grounded and proportional. |
| AT-06 | 7, 10 | Missing PRD blocks QC creation. |
| AT-07 | 7, 10 | Approved PRD requirements/AC map to current cases or explicit gaps. |
| AT-08 | 7 | PASS without actual evidence is rejected. |
| AT-09 | 7 | Authorized execution records actor, time, environment/build, and evidence. |
| AT-10 | 6, 7 | One changed AC stales only related QC; added/retired FR changes coverage. |
| AT-11 | 4 | Stale/concurrent/failing write preserves previous bytes. |
| AT-12 | 1, 3 | Unsupported version and malformed Markdown return actionable diagnostics. |
| AT-13 | 2 | Moved/lost-registry project recovers same UUID; duplicate copy is explained. |
| AT-14 | 2, 3, 8, 10 | Path escape, malicious Markdown, and source instructions are contained. |
| AT-15 | 3, 5, 7–9 | Secret fixtures never appear in context, evidence output, API, or UI. |
| AT-16 | 8, 9 | Empty/missing/moved project and manual edit have truthful UI states. |
| AT-17 | 1, 5, 8, 9, 11 | Packaged CLI/dashboard/validation work offline without Node or LLM key. |
| AT-18 | 5, 10, 11 | Fresh agent resumes from the same saved files. |
| AT-19 | 2, 4, 10, 11 | Read-only/dry-run/cleanup cause zero project mutations; uninstall preserves data. |
| AT-20 | 7 | Zero denominator is N/A; stale critical case/failure blocks release. |
| AT-21 | 2–4, 11 | Paths, Unicode, CRLF, and supported OS builds are exercised. |
| AT-22 | 8 | Host/origin, cross-site write attempt, and oversized requests are rejected. |
| AT-23 | 4, 6 | Approval hash invalidates; partial sync reports completed and outstanding work. |
| AT-24 | 9 | Keyboard, contrast, loading/error states, and truthful metrics are checked. |

| Checkpoint | Observable result | Required before advancing |
|---|---|---|
| A — local core | Tasks 1–4 pass; create/register/validate/write is safe | No overwrite, stale-write, or path-escape failures |
| B — complete CLI path | Tasks 5–7 pass; approval, impact, QC, readiness work on fixtures | No false PASS/approval; one-AC invalidation is selective |
| C — local product | Tasks 8–9 pass; UI agrees with CLI on multiple fixtures | No exposed secret/host/path issue; offline binary works |
| D — release candidate | Tasks 10–11 pass; measured agent/platform matrix and dogfood | Every applicable AT and DoD item has evidence |

The master plan estimates Phases 2–5 at 16–26 focused person-days for one experienced Go/TS developer, plus unfinished foundation and release work. Re-estimate after Checkpoint A using actual velocity; this is not a delivery date.

## Plan self-review

- Scope: Tasks 1–11 cover identity, five documents, safe writes, approval, context, QC, dashboard, skill integration, security, compatibility, and installation. Deferred v1 exclusions remain outside the plan.
- Contract consistency: CLI verbs, document kinds, status names, exit codes, and release thresholds follow the master plan. Task 1 locks remaining field/hash details before dependent code.
- Evidence: Each task has a failing-test step, passing command or end-to-end gate, and concrete fixture or runtime observation. Historical skill evaluations are not treated as proof of the new binary.
- Schema, approval, and hash decisions were implemented in `internal/document/schema.go`, the document contract, and workflow tests. This checkout has Git metadata but no commits or configured remote/host, so hosted CI was not configured; local Go/frontend/Python and package checks are the current verification path. Remaining execution gates are summarized in [progress.md](../../../.superpowers/sdd/2026-12-22-docforge-v1-implementation/progress.md).
