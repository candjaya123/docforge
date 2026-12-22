---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases

### TC-STOCK-004 — Kasus dengan link hilang
- Requirements: FR-STOCK-999
- Acceptance Criteria: AC-STOCK-999
- Type: FUNCTIONAL, POSITIVE
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Preconditions
Barang fixture tersedia.

#### Test Data
Barang fixture sintetis.

#### Test Steps
1. Buka halaman barang.

#### Expected Result
Hasil harus berdasarkan AC yang terhubung, tetapi AC ini tidak ada pada PRD fixture valid.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

## Findings
Not applicable: belum ada pelaksanaan.

## Coverage Notes
Fixture ini harus menghasilkan REFERENCE_MISSING saat dibandingkan dengan `valid/.docforge/PRD.md`.
