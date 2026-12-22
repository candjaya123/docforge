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
- Execution: MANUAL_OR_AUTOMATED
- Status: NOT_TESTED

#### Preconditions
Barang fixture dan akun petugas tersedia di environment pengujian yang diizinkan.

#### Test Data
Barang fixture, jumlah +3, alasan "koreksi hitung"; credential lewat runner yang disetujui.

#### Test Steps
1. Catat saldo awal barang fixture.
2. Kirim penyesuaian +3 dengan alasan.
3. Baca saldo dan catatan penyesuaian.

#### Expected Result
Satu catatan tersimpan dan saldo bertambah 3.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

### TC-STOCK-002 — Jumlah nol ditolak
- Requirements: FR-STOCK-001, BR-STOCK-001
- Acceptance Criteria: AC-STOCK-002, AC-STOCK-004
- Type: FUNCTIONAL, NEGATIVE
- Priority: CRITICAL
- Execution: MANUAL_OR_AUTOMATED
- Status: NOT_TESTED

#### Preconditions
Barang fixture dan akun petugas tersedia; saldo awal diketahui.

#### Test Data
Jumlah 0, alasan "koreksi hitung".

#### Test Steps
1. Catat saldo dan jumlah catatan awal.
2. Coba simpan penyesuaian dengan jumlah 0.
3. Baca saldo dan jumlah catatan lagi.

#### Expected Result
Input ditolak; saldo dan jumlah catatan tidak berubah.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

### TC-STOCK-003 — Riwayat menampilkan detail
- Requirements: FR-STOCK-002
- Acceptance Criteria: AC-STOCK-003
- Type: FUNCTIONAL, POSITIVE
- Priority: HIGH
- Execution: MANUAL_OR_AUTOMATED
- Status: NOT_TESTED

#### Preconditions
Setidaknya satu penyesuaian fixture sudah tersimpan; peninjau internal memiliki akses.

#### Test Data
Catatan fixture dengan barang, jumlah, alasan, dan waktu yang diketahui.

#### Test Steps
1. Buka riwayat sebagai peninjau internal.
2. Temukan catatan fixture.

#### Expected Result
Daftar memuat barang, jumlah perubahan, alasan, dan waktu yang cocok dengan catatan fixture.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

## Findings
Not applicable: belum ada test yang dijalankan; temuan baru dicatat setelah observasi nyata.

## Coverage Notes
Empat AC aktif dalam PRD dipetakan ke tiga kasus draft. Ini adalah pemetaan rencana, bukan coverage resmi atau hasil PASS; PRD dan QC masih DRAFT.
