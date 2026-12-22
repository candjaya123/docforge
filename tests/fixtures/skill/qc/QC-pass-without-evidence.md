---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

## Test Cases

### TC-STOCK-001 — Penyesuaian valid tersimpan
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL, POSITIVE
- Priority: CRITICAL
- Execution: MANUAL
- Status: PASS

#### Preconditions
Barang fixture tersedia.

#### Test Data
Penyesuaian +3 dengan alasan sintetis.

#### Test Steps
1. Simpan penyesuaian +3.

#### Expected Result
Saldo bertambah 3 dan catatan tersimpan.

#### Actual Result
Works.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

## Findings
Not applicable: fixture ini tidak memiliki observasi yang dapat dipercaya.

## Coverage Notes
Fixture invalid: PASS tidak disertai actor, waktu, environment/build, atau evidence.
