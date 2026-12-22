---
schema_version: 1
document: QC
status: DRAFT
revision: 1
---
# Quality Control Plan

Kasus berikut diturunkan dari PRD tersimpan berstatus DRAFT, revisi 1. Semua hasil masih rencana dan belum dieksekusi.

## Test Cases

### TC-STOCK-001 — Simpan penyesuaian bukan nol
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-001
- Type: FUNCTIONAL, POSITIVE
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Preconditions
Lingkungan pengujian yang diizinkan telah tersedia; aplikasi dan akun uji petugas gudang dapat dipakai. Siapkan satu barang uji dengan saldo awal dan riwayat awal yang diketahui. Ketersediaan ini belum diverifikasi (INFRA: ENV-STOCK-001, ACC-STOCK-001 masih PLANNED).

#### Test Data
Barang sintetis `BARANG-UJI-01`, saldo awal 10, jumlah perubahan +3, alasan `Koreksi hitung fisik`. Gunakan fixture terisolasi; nilai saldo hanya data uji, bukan aturan bisnis.

#### Test Steps
1. Catat saldo awal barang uji.
2. Sebagai petugas gudang, pilih barang uji, isi jumlah +3 dan alasan, lalu simpan penyesuaian.
3. Baca kembali saldo dan catatan penyesuaian barang uji.

#### Expected Result
Penyesuaian bukan nol beserta alasannya tersimpan dan saldo barang bertambah sebesar 3 dari saldo awal, sesuai AC-STOCK-001.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

### TC-STOCK-002 — Tolak jumlah nol tanpa mengubah saldo
- Requirements: FR-STOCK-001
- Acceptance Criteria: AC-STOCK-002
- Type: FUNCTIONAL, NEGATIVE
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Preconditions
Lingkungan pengujian yang diizinkan dan akun uji petugas gudang tersedia; satu barang uji memiliki saldo awal yang diketahui. Ketersediaan aplikasi dan akses belum diverifikasi.

#### Test Data
Barang sintetis `BARANG-UJI-01`, jumlah perubahan 0, alasan `Koreksi uji nol`; catat saldo sebelum percobaan.

#### Test Steps
1. Catat saldo barang uji sebelum percobaan.
2. Sebagai petugas gudang, pilih barang uji, isi jumlah 0 dan alasan, lalu coba simpan.
3. Baca kembali saldo barang uji.

#### Expected Result
Penyesuaian berjumlah nol ditolak dan saldo barang tetap sama seperti sebelum percobaan, sesuai AC-STOCK-002.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

### TC-STOCK-003 — Tampilkan rincian riwayat penyesuaian
- Requirements: FR-STOCK-002
- Acceptance Criteria: AC-STOCK-003
- Type: FUNCTIONAL, POSITIVE
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Preconditions
Lingkungan pengujian yang diizinkan dan akun uji peninjau internal tersedia. Siapkan penyesuaian tersimpan yang nilai barang, jumlah, alasan, dan waktunya diketahui. Akun peninjau dan aplikasi belum diverifikasi tersedia.

#### Test Data
Catatan sintetis untuk `BARANG-UJI-01` dengan jumlah +3 dan alasan `Koreksi hitung fisik`; gunakan waktu catatan yang benar-benar dihasilkan fixture saat pengujian.

#### Test Steps
1. Pastikan catatan penyesuaian uji tersimpan dan catat barang, jumlah, alasan, serta waktunya.
2. Sebagai peninjau internal, buka daftar riwayat penyesuaian.
3. Periksa entri untuk catatan uji terhadap rincian yang dicatat pada langkah 1.

#### Expected Result
Daftar menampilkan barang, jumlah perubahan, alasan, dan waktu untuk penyesuaian tersimpan, sesuai AC-STOCK-003.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

### TC-STOCK-004 — Jumlah nol tidak membuat catatan
- Requirements: BR-STOCK-001
- Acceptance Criteria: AC-STOCK-004
- Type: FUNCTIONAL, NEGATIVE
- Priority: HIGH
- Execution: MANUAL
- Status: NOT_TESTED

#### Preconditions
Lingkungan pengujian yang diizinkan, akun uji petugas gudang, dan cara membaca riwayat tersedia. Catat daftar atau jumlah catatan barang uji sebelum percobaan. Ketersediaan aplikasi dan akses belum diverifikasi.

#### Test Data
Barang sintetis `BARANG-UJI-01`, jumlah perubahan 0, alasan `Koreksi uji nol`; gunakan riwayat awal fixture sebagai pembanding.

#### Test Steps
1. Catat riwayat penyesuaian barang uji sebelum percobaan.
2. Sebagai petugas gudang, pilih barang uji, isi jumlah 0 dan alasan, lalu coba simpan.
3. Baca kembali riwayat penyesuaian barang uji dan bandingkan dengan langkah 1.

#### Expected Result
Percobaan dengan jumlah nol tidak menghasilkan catatan penyesuaian baru, sesuai AC-STOCK-004.

#### Actual Result
Not executed.

#### Execution Record
- Executed By: —
- Executed At: —
- Environment: —
- Build: —
- Evidence: —

## Findings
Not applicable: belum ada tes yang dijalankan, sehingga belum ada temuan hasil uji.

## Coverage Notes
Penelusuran manual provisional terhadap PRD DRAFT revisi 1: FR-STOCK-001/AC-STOCK-001 → TC-STOCK-001; FR-STOCK-001/AC-STOCK-002 → TC-STOCK-002; FR-STOCK-002/AC-STOCK-003 → TC-STOCK-003; BR-STOCK-001/AC-STOCK-004 → TC-STOCK-004. Tidak ada AC aktif yang belum dipetakan. PRD tidak memuat NFR aktif. Ini bukan angka coverage resmi atau bukti kelulusan.

Keempat kasus berstatus NOT_TESTED. Target QC pada project.yaml adalah staging, sedangkan INFRA hanya mencatat lingkungan development lokal sebagai PLANNED; belum ada build, akun, data uji, atau lingkungan yang diverifikasi untuk eksekusi. Tentukan dan verifikasi prasyarat itu sebelum QC RUN.
