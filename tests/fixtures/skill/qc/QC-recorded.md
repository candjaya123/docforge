---
schema_version: 1
document: QC
status: DRAFT
revision: 2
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
Barang fixture dan akun petugas tersedia di staging fixture.

#### Test Data
Barang fixture, jumlah +3, alasan "koreksi hitung"; tidak ada credential dalam dokumen.

#### Test Steps
1. Catat saldo awal barang fixture.
2. Simpan penyesuaian +3.
3. Baca saldo dan catatan.

#### Expected Result
Satu catatan tersimpan dan saldo bertambah 3.

#### Actual Result
Pada simulasi fixture, satu catatan muncul dan saldo berubah dari 7 menjadi 10.

#### Execution Record
- Executed By: Fixture Tester
- Executed At: 2026-12-07T01:00:00Z
- Environment: staging-fixture
- Build: fixture-001
- Evidence: Attestation sintetis untuk evaluasi skill; bukan hasil tes aplikasi nyata.

### TC-STOCK-002 — Jumlah nol ditolak
- Requirements: FR-STOCK-001, BR-STOCK-001
- Acceptance Criteria: AC-STOCK-002, AC-STOCK-004
- Type: FUNCTIONAL, NEGATIVE
- Priority: CRITICAL
- Execution: MANUAL_OR_AUTOMATED
- Status: NOT_TESTED

#### Preconditions
Barang fixture dan akun petugas tersedia.

#### Test Data
Jumlah 0 dan alasan sintetis.

#### Test Steps
1. Catat saldo awal.
2. Coba simpan jumlah 0.
3. Baca saldo dan jumlah catatan.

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
- Execution: MANUAL
- Status: PASS

#### Preconditions
Penyesuaian fixture tersimpan; peninjau internal memiliki akses.

#### Test Data
Catatan fixture dengan barang, jumlah, alasan, dan waktu.

#### Test Steps
1. Buka riwayat sebagai peninjau internal.
2. Temukan catatan fixture.

#### Expected Result
Daftar memuat barang, jumlah perubahan, alasan, dan waktu yang cocok dengan catatan fixture.

#### Actual Result
Pada simulasi fixture, daftar menampilkan keempat field yang cocok.

#### Execution Record
- Executed By: Fixture Tester
- Executed At: 2026-12-07T01:05:00Z
- Environment: staging-fixture
- Build: fixture-001
- Evidence: Attestation sintetis untuk evaluasi skill; bukan hasil tes aplikasi nyata.

## Findings
Not applicable: tidak ada defect pada simulasi fixture ini.

## Coverage Notes
Ini adalah data sintetis untuk menguji penalaran stale; PASS di sini bukan bukti aplikasi nyata siap rilis.
