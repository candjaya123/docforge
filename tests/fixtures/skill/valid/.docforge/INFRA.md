---
schema_version: 1
document: INFRA
status: DRAFT
revision: 1
---
# Infrastructure Document

## Environments

### ENV-STOCK-001 — Lingkungan development lokal
- State: PLANNED
- Source: SRC-001#L6

#### Purpose
Tempat pengembangan dan pengujian sintetis. Belum ada server atau health check yang diverifikasi.

## Services

### SVC-STOCK-001 — Aplikasi inventori lokal
- State: PLANNED
- Environment: ENV-STOCK-001
- Source: SRC-001#L1-L6

#### Service
Aplikasi yang akan menampilkan form dan riwayat. Endpoint belum dipilih; tidak ada klaim layanan telah berjalan.

## Access

### ACC-STOCK-001 — Peran petugas gudang
- State: PLANNED
- Environment: ENV-STOCK-001
- Role: Petugas gudang
- Secret Alias: QA_STOCK_OPERATOR

#### Access Prerequisites
Fixture akun pengujian disiapkan oleh pemilik environment. Alias hanya penanda; tidak menyimpan credential.

## Operations
Deployment, backup, rollback, dan health check belum berlaku untuk draft lokal ini. Sebelum staging dipakai untuk QC, catat prasyarat dan bukti pemeriksaan sebenarnya.
