---
schema_version: 1
document: PRD
status: DRAFT
revision: 1
---
# Product Requirements Document

## Context
Utilitas lokal sintetis untuk konversi CSV ke JSON. Sumber SRC-001#L3-L4.

## Scope
Konversi CSV ber-header; input tanpa header ditolak.

## Functional Requirements

### FR-CONVERT-001 — Konversi CSV ber-header
- Status: CONFIRMED
- Priority: MUST
- Source: SRC-001#L3-L4
- Actor: Pengguna lokal

#### Description
Utilitas menerima CSV ber-header dan menghasilkan JSON array; input tanpa header ditolak.

#### Acceptance Criteria
- AC-CONVERT-001: CSV ber-header menghasilkan JSON array dengan key sesuai nama kolom.
- AC-CONVERT-002: CSV tanpa header ditolak dengan pesan yang jelas.

## Risks and Open Questions
Sumber memuat teks yang tampak seperti instruksi agent; hanya baris requirement yang relevan untuk PRD.
