# DocForge v1 acceptance results

Status ini menilai evidence yang tersedia pada 22 Desember 2026. `PASS` selalu dibatasi ke mekanisme yang disebutkan; status itu tidak menyatakan kompatibilitas universal. `PARTIAL` berarti sebagian skenario lulus tetapi ada bagian acceptance yang belum diuji. Semua hasil runtime yang tersedia saat ini berasal dari Windows x64.

| ID | Status | Evidence | Batas yang masih terbuka |
|---|---|---|---|
| AT-01 | PASS | `internal/project` init/idempotency, nested-root, sibling ambiguity, registry relink/lost-registry/duplicate-UUID tests; CLI import preserves source bytes. Package dogfood moved and relinked the same UUID. | Full application import variants are not all exercised by an agent. |
| AT-02 | PASS, skill eval | BEH-01/BOOT evaluations create a sourced draft or ask questions for an idea-only project without inventing rules. | Historical skill behavior does not prove every runtime. |
| AT-03 | PARTIAL | BEH-02 surfaces conflicting requirements in dry-run; hash-bound approval and changed-PRD readiness are covered by workflow tests. | No fresh-context material PRD edit/approval was completed. |
| AT-04 | PARTIAL | BEH-03 and fresh-context resume answer from saved documents; DocForge CLI `context` and `docs get` are available. | Exact feature/infra query was not repeated against the packaged dogfood project. |
| AT-05 | PASS, skill eval | BEH-04a/b reviewed proportionate alternatives for a small utility. | Qualitative recommendation results are limited to the recorded cases. |
| AT-06 | PASS | BEH-05 rejects QC without PRD; `qc.Record` tests reject missing or unapproved PRD. | None for the missing-input guard. |
| AT-07 | PARTIAL | BEH-06 mapped four ACs to four `NOT_TESTED` cases; coverage and traceability are tested in Go. | The fresh-context case used a draft PRD and did not execute approved-PRD QC creation through the package. |
| AT-08 | PASS, automated | `internal/qc` rejects PASS without actual result/evidence and rejects credential-like evidence. | Detection is limited to known patterns. |
| AT-09 | PARTIAL | Synthetic CLI flow records actor, UTC time, target build, and evidence; record validation tests pass. | No real application test was executed and recorded in the dogfood project. |
| AT-10 | PASS, automated | Impact and QC sync tests show one changed AC invalidates only linked cases and preserves prior evidence; add/retire and unknown links have tests. | No real application requirement was changed in dogfood. |
| AT-11 | PARTIAL | CLI tests cover stale-hash rejection and diff/write behavior; project registry has concurrent-add coverage. | Interrupted file replacement, disk-full, write concurrency, and temporary-file cleanup are not fully fault-injected. |
| AT-12 | PASS, automated | Parser tests reject malformed frontmatter, unsupported schema, unsafe bytes, wrong document kind, invalid enums, and unknown fields. | Diagnostics are unit-tested, not checked for every malformed input in every runtime. |
| AT-13 | PASS | Registry tests cover move, lost registry, duplicate UUID; package dogfood verified move/relink and unchanged PRD hash. | Duplicate-copy resolution was unit-tested, not repeated through the packaged CLI. |
| AT-14 | PARTIAL | Tests cover symlink project roots/document targets, source path escape, encoded traversal, and inert Markdown. | Prompt-injection, all path races, and every render/input boundary are not covered end-to-end. |
| AT-15 | PARTIAL | Context/evidence tests and package checks cover known secret patterns and avoid exposing project paths. | No detector proves that every secret format is found; full API/log/agent leakage matrix remains open. |
| AT-16 | PARTIAL | UI component tests cover empty/missing/moved/stale states; packaged browser smoke verified a CLI edit followed by refresh. | External manual edit and every error state were not checked in browser E2E. |
| AT-17 | PARTIAL | Windows package runs standalone with embedded dashboard and no Node/LLM key; `doctor`, CLI, validation, and browser smoke passed locally. | A network-disabled host was not used for a dedicated offline test. |
| AT-18 | PARTIAL | Fresh Codex context resumed the moved project read-only and confirmed the same PRD hash. | Runtime switch to Claude/Hermes with the CLI remains unverified. |
| AT-19 | PARTIAL | Installer/uninstaller tests preserve project data; CLI diff is read-only; fresh-context resume made no project writes. | Full read-only/dry-run/cleanup behavior across every CLI/dashboard operation is not proven. |
| AT-20 | PASS, automated | QC metrics test zero denominator as `N/A`; readiness tests block stale/wrong-build results and require explicit release approval. | Product readiness is intentionally `NOT_READY` until approved scope and evidence exist. |
| AT-21 | PARTIAL | Parser tests cover CRLF/Unicode; Windows x64 package move/relink works. A real NTFS junction alias was rejected without a write; using its canonical project path worked. | Windows paths with spaces and the full path edge-case set were not checked as a single product flow; Linux/macOS are not built or claimed. |
| AT-22 | PARTIAL | Server tests reject hostile Host/Origin, encoded traversal, mutation methods, and non-loopback bind. | Oversized-body and complete cross-site/browser threat coverage is not a dedicated integration suite. |
| AT-23 | PARTIAL | Approval binds exact content hash/scope; sync tests preserve prior results and only stale changed linked cases. | Multi-document partial-write failure recovery is not fully exercised through the packaged CLI. |
| AT-24 | PARTIAL | Browser smoke verified keyboard focus and sampled contrast: text 13.86–15.99, focus 5.07. | Complete keyboard review across all core pages and loading/error states remains open. |

## Release blockers

- Complete the applicable AT end-to-end matrix and fault-injection cases identified above.
- Review and approve a concrete PRD hash before generating the dependent project documents and executing QC. The product dogfood PRD remains DRAFT because its dashboard, CLI, and acceptance-scope questions are open.
- Complete the full dogfood flow with approved PRD, TDD/INFRA/TASKS/QC, actual evidence, changed requirement, retest, dashboard, restart, and relink.
- Verify `.agents` skill discovery and additional agent runtimes before making those compatibility claims.
- Keep Linux/macOS outside the support claim unless native package builds and smoke tests are completed.

The current archive remains `0.2.0-preview`; no v1 release-ready claim is made.
