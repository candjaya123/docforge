---
schema_version: 1
document: TDD
status: DRAFT
revision: 1
---
# Technical Design Document

## Technical Context
PRD meminta konverter lokal satu pengguna tanpa jaringan. Belum ada repo implementasi yang diamati.

## Design Decisions

### DES-CONVERT-001 — Pipeline layanan terdistribusi
- Status: PROPOSED
- Requirements: FR-CONVERT-001

#### Decision
Usulan menggunakan Kafka untuk antrian konversi, PostgreSQL untuk job state, Kubernetes untuk menjalankan worker, dan dashboard web terpisah.

#### Rationale
Usulan mengklaim siap untuk skala besar, tetapi tidak menyertakan ukuran volume atau kebutuhan multi-pengguna.

#### Trade-offs
Membutuhkan operasi beberapa layanan, deployment, dan pemeliharaan yang tidak dijustifikasi oleh PRD lokal.

## Components and Interfaces
Proposed API gateway, broker, worker, database, dashboard; semuanya belum disetujui.

## Data and Integrations
PRD tidak meminta data tetap atau integrasi eksternal.

## Security and Operations
Jaringan dan akun layanan akan memperluas permukaan keamanan; kebutuhan itu tidak berasal dari brief.
