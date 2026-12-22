---
schema_version: 1
document: PRD
status: DRAFT
revision: 1
---
# Product Requirements Document

## Context
Utilitas lokal untuk satu pengguna mengonversi CSV ke JSON. Sumber SRC-001#L3-L5.

## Users and Roles
Satu pengguna lokal; tidak ada akun atau role server.

## Scope
Input CSV ber-header, output JSON array, pesan error parse. Tidak ada jaringan, sinkronisasi, atau deployment layanan.

## Functional Requirements

### FR-CONVERT-001 — Konversi CSV ke JSON
- Status: CONFIRMED
- Priority: MUST
- Source: SRC-001#L3
- Actor: Pengguna lokal

#### Description
Pengguna memilih file CSV ber-header dan memperoleh JSON array dengan nama kolom dipertahankan sebagai key.

#### Acceptance Criteria
- AC-CONVERT-001: CSV valid dua baris menghasilkan JSON array dua objek dengan key sesuai header.
- AC-CONVERT-002: Baris CSV yang tidak dapat diparse menghasilkan pesan error dan tidak mengeluarkan output parsial.

## Nonfunctional Requirements
Not applicable: brief belum menyebut target performa kuantitatif.

## Business Rules
Not applicable: tidak ada aturan bisnis di luar konversi file.

## Flows
Pengguna memilih file, menjalankan konversi, lalu menyimpan output JSON atau membaca error.

## Risks and Open Questions
Not applicable: tidak ada keputusan material yang dibutuhkan untuk menilai alternatif arsitektur pada scope ini.
