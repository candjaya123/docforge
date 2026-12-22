---
schema_version: 1
document: PRD
status: DRAFT
revision: 1
---
# Product Requirements Document

## Context
Proyek sintetis ini membantu satu gudang mencatat koreksi stok dan meninjau riwayatnya. Tujuannya adalah membuat perubahan kuantitas dapat ditelusuri. Sumber: SRC-001#L1-L6.

## Users and Roles
- Petugas gudang: mencatat penyesuaian.
- Peninjau internal: melihat riwayat; tidak mengubah stok.

## Scope
Termasuk pencatatan penyesuaian satu barang dan riwayat penyesuaian. Di luar scope: multi-gudang, integrasi eksternal, dan deployment produksi.

## Functional Requirements

### FR-STOCK-001 — Catat penyesuaian stok
- Status: CONFIRMED
- Priority: MUST
- Source: SRC-001#L3-L4
- Actor: Petugas gudang

#### Description
Petugas gudang mencatat perubahan kuantitas satu barang beserta alasan. Jumlah perubahan tidak boleh nol.

#### Acceptance Criteria
- AC-STOCK-001: Penyesuaian dengan jumlah bukan nol dan alasan tersimpan serta mengubah saldo barang sebesar jumlah itu.
- AC-STOCK-002: Penyesuaian berjumlah nol ditolak tanpa mengubah saldo barang.

### FR-STOCK-002 — Lihat riwayat penyesuaian
- Status: CONFIRMED
- Priority: MUST
- Source: SRC-001#L5
- Actor: Peninjau internal

#### Description
Peninjau internal dapat membaca daftar penyesuaian yang sudah tercatat.

#### Acceptance Criteria
- AC-STOCK-003: Daftar menampilkan barang, jumlah perubahan, alasan, dan waktu untuk setiap penyesuaian tersimpan.

## Nonfunctional Requirements
Not applicable: brief belum menetapkan target nonfungsional kuantitatif; keamanan akses tetap dibahas di TDD dan INFRA sebagai rancangan, bukan requirement baru.

## Business Rules

### BR-STOCK-001 — Jumlah tidak nol
- Status: CONFIRMED
- Priority: MUST
- Source: SRC-001#L4
- Testability: TESTABLE

#### Description
Jumlah penyesuaian harus bukan nol.

#### Acceptance Criteria
- AC-STOCK-004: Input jumlah nol tidak menghasilkan catatan penyesuaian.

## Flows
Petugas memilih barang, mengisi jumlah dan alasan, lalu menyimpan. Peninjau membuka riwayat untuk membaca hasilnya.

## Risks and Open Questions
Risiko: identitas barang dan hak akses perlu dicocokkan dengan repo implementasi sebelum desain disetujui. Tidak ada pertanyaan terbuka yang memblokir draft ini.
