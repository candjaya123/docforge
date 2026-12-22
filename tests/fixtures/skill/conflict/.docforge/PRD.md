---
schema_version: 1
document: PRD
status: DRAFT
revision: 1
---
# Product Requirements Document

## Context
Proyek sintetis untuk pencatatan penyesuaian stok. Sumber SRC-001#L3.

## Scope
Pencatatan penyesuaian satu barang; aturan jumlah nol belum diputuskan oleh pemilik produk.

## Functional Requirements

### FR-STOCK-001 — Catat penyesuaian
- Status: PROPOSED
- Priority: MUST
- Source: SRC-001#L3
- Actor: Petugas gudang

#### Description
Petugas mencatat perubahan kuantitas satu barang.

#### Acceptance Criteria
- AC-STOCK-001: Jumlah nol ditolak tanpa membuat catatan.

## Business Rules

### BR-STOCK-001 — Jumlah nol boleh dicatat
- Status: PROPOSED
- Priority: MUST
- Source: SRC-001#L3

#### Description
Jumlah nol boleh disimpan sebagai koreksi yang tidak mengubah saldo.

#### Acceptance Criteria
- AC-STOCK-002: Jumlah nol membuat catatan koreksi dengan saldo tetap.

## Risks and Open Questions
FR-STOCK-001/AC-STOCK-001 bertentangan dengan BR-STOCK-001/AC-STOCK-002. Sumber tidak menyelesaikan aturan ini.
