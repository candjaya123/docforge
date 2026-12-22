# Kontrak dokumen DocForge v1

Dokumen ini menetapkan format yang dapat dibaca manusia dan menjadi kontrak template, parser, serta validator proyek. Parser Go menegakkan frontmatter, field wajib, field inti yang dikenal, dan enum; validator proyek memeriksa sumber, tipe link, link AC ke requirement, dan placeholder yang belum diselesaikan. Sumber produk: `DocForge_Master_Development_Plan.md` §2–3. `tests/fixtures/skill/valid/` adalah contoh proyek sintetis; fixture invalid menyatakan diagnostik yang diharapkan.

## Lokasi dan otoritas

Satu proyek mempunyai satu direktori `.docforge/` pada root proyek. `project.yaml` menyimpan identitas, pengaturan, dan daftar sumber; lima nama dokumen aktif adalah `PRD.md`, `TDD.md`, `INFRA.md`, `TASKS.md`, `QC.md`. Dokumen yang inputnya belum siap boleh ABSENT; jangan membuat file kosong. File sumber tetap di tempat asalnya kecuali pengguna meminta salinan ke `.docforge/inputs/`.

| Dokumen | Otoritas utama | Bergantung pada |
|---|---|---|
| PRD | Keputusan pengguna dan requirement resmi; kode hanya OBSERVED | `project.yaml` dan sumber yang dinyatakan |
| TDD | PRD saat ini dan batas teknis yang diamati | PRD, repo/constraint yang relevan |
| INFRA | Fakta environment dari pengguna atau pemeriksaan aktual | TDD untuk rancangan; fakta aktual menang atas rancangan |
| TASKS | PRD, TDD, INFRA yang relevan | Requirement, desain, prasyarat environment |
| QC | PRD yang tersimpan saat ini untuk expected result | TDD/INFRA/kode hanya pendukung; hasil nyata dari pelaksanaan |

TDD, TASKS, dan QC tidak menaikkan asumsi menjadi requirement PRD. Jika PRD berubah, telaah link terdampak. Jika requirement sudah retired, jangan pakai ID-nya lagi. Arsip/riwayat penuh memerlukan Git atau mekanisme lain yang dipilih pengguna; satu file aktif per jenis tetap menjadi sumber kini.

## Registrasi pertama di folder proyek

Saat INIT/IMPORT pada root yang sudah dipilih, buat `.docforge/project.yaml` hanya jika belum ada. Gunakan UUID v4 baru, nama proyek dari nama/tujuan yang diketahui, slug stabil, bahasa dokumen dari preferensi pengguna, dan waktu UTC aktual. Jika belum ada sumber file, pakai `sources: []`; jangan membuat file `inputs/` atau mendaftarkan file yang belum dibaca. Contoh minimum (nilai dalam kurung sudut diganti sebelum menulis):

```yaml
schema_version: 1
project:
  id: "<UUID-v4>"
  name: "<nama proyek>"
  slug: <slug>
  language: id
  created_at: "<YYYY-MM-DDTHH:MM:SSZ>"
settings:
  require_material_approval: true
  allow_external_sources: false
  qc_target: staging
  qc_target_build: ""
sources: []
security:
  secret_provider: os-keyring
  production_access: denied
  allowed_environments: [local, development, staging]
```

Nilai settings/security di atas adalah default kebijakan konservatif, bukan bukti bahwa staging, akun, atau keyring sudah tersedia. Jangan menaruh secret value. Untuk source yang benar-benar digunakan, tambah `SRC-NNN` dengan `path` relatif terhadap `.docforge/`, `kind`, dan `classification` (misalnya `../README.md` yang masih berada di root proyek); periksa hasil resolusi path dan jangan menyalin file kecuali diminta. `classification` adalah sensitivitas sumber (`public`, `internal`, `confidential`, atau `restricted`), bukan tingkat kepastian klaim. Bila sensitivitas belum jelas, pilih `internal` secara konservatif dan tandai untuk ditinjau. Pada repo berjalan, mulai dari README/dokumen kebutuhan dan observasi kode yang relevan: bedakan klaim DOCUMENTED/OBSERVED dalam PRD, bukan di `classification`, dan jangan naikkan menjadi requirement CONFIRMED tanpa keputusan pemilik. PRD DRAFT dibuat bila tujuan/sumber cukup untuk Context dan Scope; jika belum, simpan hanya metadata dan 1–3 pertanyaan utama. Dokumen turunan yang belum punya input tetap ABSENT.

## Format umum

- Encoding UTF-8; newline LF atau CRLF diterima. Satu YAML frontmatter di awal, lalu satu H1 dengan judul baku. Jangan gunakan HTML untuk menyembunyikan metadata.
- Frontmatter wajib: `schema_version: 1` (integer), `document` salah satu `PRD|TDD|INFRA|TASKS|QC`, `status` salah satu `DRAFT|IN_REVIEW|APPROVED`, `revision` integer positif. Nama file dan nilai `document` harus cocok.
- `ABSENT` dihitung dari ketiadaan file; `NEEDS_REVIEW` dihitung dari perubahan/stale. Keduanya bukan nilai frontmatter yang ditulis. `DRAFT` boleh memuat gap yang jelas; gap readiness tidak otomatis menjadikan sintaks invalid.
- H2 memakai judul baku pada tabel di bawah, urutan boleh seperti tabel. H3 entity selalu `### <ID> — <judul>` dengan em dash; metadata entity berupa bullet `- <Field>: <value>` tepat setelah heading. H4 dipakai untuk isi panjang. Prosa biasa di luar entity boleh sepanjang tidak menyamar sebagai metadata.
- List referensi berisi ID dipisah koma; `—` berarti tidak ada dan hanya boleh untuk field yang opsional. Jangan tulis ID yang tidak ditemukan dalam file/dokumen yang ditunjuk. `Source` menunjuk `SRC-NNN` di `project.yaml`, boleh diberi lokasi `#...` (contoh `SRC-001#L4`); lokasi harus benar bila disebut.
- `Not applicable: <alasan>` adalah isi section yang memang tidak relevan. Placeholder `TBD`/`—` pada field wajib hanya boleh dalam draft dan harus menghasilkan gap readiness; bukan data yang terkonfirmasi.
- Field tambahan boleh berupa prosa atau metadata berawalan `X-`, tetapi field inti, ID, status, dan link tetap mengikuti kontrak. Parser v1 harus melaporkan field inti yang salah eja; jangan diam-diam membetulkannya.
- Token `{{...}}` hanya penanda pada aset template skill. Ganti dengan fakta bersumber, pertanyaan terbuka yang jujur, atau `Not applicable: <alasan>` sebelum dokumen aktif disimpan; token itu bukan nilai yang sah dalam file proyek.

| Jenis | H1 baku | H2 baku dan ketentuan |
|---|---|---|
| PRD | `# Product Requirements Document` | `Context`, `Users and Roles`, `Scope`, `Functional Requirements`, `Nonfunctional Requirements`, `Business Rules`, `Flows`, `Risks and Open Questions`. `Context` dan `Scope` wajib ada; bagian lainnya ada bila relevan atau dijelaskan tidak berlaku saat review. |
| TDD | `# Technical Design Document` | `Technical Context`, `Design Decisions`, `Components and Interfaces`, `Data and Integrations`, `Security and Operations`. `Technical Context` dan `Design Decisions` wajib. |
| INFRA | `# Infrastructure Document` | `Environments`, `Services`, `Access`, `Operations`. `Environments` wajib jika INFRA dibuat; area lain boleh menyatakan tidak berlaku. |
| TASKS | `# Development Tasks` | `Work Items`, `Delivery Notes`. `Work Items` wajib jika TASKS dibuat. |
| QC | `# Quality Control Plan` | `Test Cases`, `Findings`, `Coverage Notes`. `Test Cases` wajib; `Findings` boleh kosong dengan alasan. |

Bagian wajib secara struktural berbeda dari gate readiness. Parser menolak field inti yang hilang atau kosong. `validate` juga memeriksa section konten entity sesuai status dan melaporkan section hilang, placeholder, AC tanpa ID/hasil, serta referensi salah sebagai gap readiness. `—`, `TBD`, dan token `{{...}}` pada field wajib dapat dibaca pada dokumen DRAFT, tetapi validator proyek melaporkannya sebagai gap readiness. Misalnya PRD draft boleh memiliki pertanyaan terbuka; PRD siap desain memerlukan AC ber-ID yang dapat diuji dan keputusan material yang sudah dikonfirmasi. INFRA dapat dibuat singkat dengan alasan bila proyek tidak memiliki infrastruktur yang perlu dikelola.

## ID dan masa hidup

ID entity berbentuk `<PREFIX>-<DOMAIN>-<NNN>`: PREFIX salah satu `FR`, `NFR`, `BR`, `AC`, `DES`, `ENV`, `SVC`, `ACC`, `DEV`, `TC`, `DEF`, `Q`; DOMAIN memakai 2–20 karakter `A–Z`/`0–9`, diawali huruf; NNN tiga digit `001`–`999`. Contoh: `FR-STOCK-001`, `AC-STOCK-001`, `TC-STOCK-001`. Sumber di `project.yaml` memakai `SRC-NNN`. ID unik di seluruh lima dokumen aktif dan tidak pernah dipakai ulang atau dinomori ulang setelah diterbitkan. Domain adalah label stabil, bukan lokasi file; pindah modul tidak mengganti ID. Nomor baru diambil dari angka tertinggi yang pernah digunakan pada domain/prefix itu, termasuk yang retired.

Entity `RETIRED` tetap tersimpan jika masih direferensikan atau perlu menjelaskan keputusan lama. Tandai alasan dan pengganti (bila ada); link baru tidak boleh mengarah ke entity retired. `AC` adalah bullet ber-ID di bawah `#### Acceptance Criteria` milik tepat satu requirement `FR`/`NFR`/`BR`; AC aktif harus memiliki kalimat hasil yang dapat diuji. `Q` adalah pertanyaan terbuka di PRD; jawaban yang sudah menjadi keputusan pindah ke bagian terkait, lalu Q ditandai RESOLVED tanpa menghapus ID. `DEF` adalah temuan di QC, bukan tracker terpisah.

## Field entity

Semua nilai enum case-sensitive agar parser dan fixture memberi hasil sama. Metadata `Source` bisa memuat beberapa `SRC-NNN` dipisah koma. Referensi silang diverifikasi terhadap ID yang aktif; satu sumber boleh dipakai banyak entity.

| Entity dan lokasi | Field inti | Field/isi tambahan dan aturan |
|---|---|---|
| `FR` di PRD/Functional Requirements | `Status: PROPOSED|CONFIRMED|RETIRED`; `Priority: MUST|SHOULD|COULD`; `Source`; `Actor` | `#### Description`; `#### Acceptance Criteria` berisi ≥1 AC untuk FR CONFIRMED/testable. FR retired punya `Retired Reason`. |
| `NFR` di PRD/Nonfunctional Requirements | `Status: PROPOSED|CONFIRMED|RETIRED`; `Priority: MUST|SHOULD|COULD`; `Source`; `Testability: TESTABLE|EXEMPT` | `#### Description`; NFR CONFIRMED dan TESTABLE wajib punya AC terukur; EXEMPT wajib `Exemption Reason`; retired wajib `Retired Reason`. |
| `BR` di PRD/Business Rules | `Status: PROPOSED|CONFIRMED|RETIRED`; `Priority: MUST|SHOULD|COULD`; `Source`; `Testability: TESTABLE|EXEMPT` | `#### Description`; BR CONFIRMED dan TESTABLE wajib punya AC; EXEMPT wajib `Exemption Reason`; retired wajib `Retired Reason`. |
| `Q` di PRD/Risks and Open Questions | `Status: OPEN|RESOLVED`; `Owner` | `#### Question`; bila RESOLVED, `#### Resolution` dengan sumber keputusan. |
| `DES` di TDD/Design Decisions | `Status: PROPOSED|CONFIRMED|RETIRED`; `Requirements` | `#### Decision`, `#### Rationale`, `#### Trade-offs`; `Source` bila memakai constraint luar PRD. |
| `ENV` di INFRA/Environments | `State: PLANNED|OBSERVED|VERIFIED`; `Source` | `#### Purpose`; alamat/akses hanya metadata non-rahasia; VERIFIED memerlukan dasar pemeriksaan. |
| `SVC` di INFRA/Services | State; `Environment` (ENV ID); Source | `#### Service`; endpoint boleh dicatat jika aman; tidak berarti health VERIFIED. |
| `ACC` di INFRA/Access | State; `Environment` (ENV ID); `Role`; `Secret Alias` | `#### Access Prerequisites`; alias adalah nama referensi, bukan nilai secret. |
| `DEV` di TASKS/Work Items | `Status: TODO|IN_PROGRESS|BLOCKED|DONE|CANCELLED`; `Priority: CRITICAL|HIGH|MEDIUM|LOW`; `Requirements`; `Design`; `Environment`; `Depends On` | `#### Scope`, `#### Definition of Done`; `Blocker` jika BLOCKED. Handoff agent pada task baru memakai `#### Agent Handoff` seperti di bawah. Salah satu Requirements/Design/Environment harus berupa ID aktif. `Depends On` berisi DEV ID atau `—`. |
| `TC` di QC/Test Cases | `Requirements`; `Acceptance Criteria`; `Type`; `Priority`; `Execution`; `Status` | H4 `Preconditions`, `Test Data`, `Test Steps`, `Expected Result`, `Actual Result`, `Execution Record`. Link AC harus milik requirement yang dicantumkan. |
| `DEF` di QC/Findings | `Status: OPEN|RESOLVED`; `Cases`; `Requirements` | `#### Observation`, `#### Resolution` saat resolved. Link kasus dan requirement harus ada. |

`TC.Type` adalah satu atau lebih dari `FUNCTIONAL`, `NONFUNCTIONAL`, `POSITIVE`, `NEGATIVE`, `SECURITY`, `INTEGRATION`, `REGRESSION`. `TC.Priority` memakai enum yang sama dengan DEV. `TC.Execution` adalah `MANUAL`, `AUTOMATED`, atau `MANUAL_OR_AUTOMATED`. `TC.Status` salah satu `NOT_TESTED`, `IN_PROGRESS`, `PASS`, `FAIL`, `BLOCKED`, `SKIPPED`, `NEEDS_REVIEW`, `NOT_APPLICABLE`. `BLOCKED`, `SKIPPED`, dan `NOT_APPLICABLE` memerlukan alasan di Actual Result. PASS/FAIL memerlukan hasil aktual, actor, waktu UTC, environment/build atau alasan ekuivalen untuk tes non-kode, dan bukti/attestation. `NOT_TESTED` memakai `Actual Result: Not executed.` dan nilai `—` di Execution Record. `NEEDS_REVIEW` pada case boleh disimpan saat hasil lama stale; ia berbeda dari status dokumen yang dihitung.

## TASKS sebagai handoff agent coding

Gunakan `TASKS.md` yang sudah ada sebagai entry point implementasi; satu `DEV` adalah satu unit kerja. Untuk task baru atau saat pengguna meminta handoff agent-ready, isi `#### Agent Handoff` secara ringkas:

- **Start from:** file, modul, antarmuka, atau test yang benar-benar diamati di repo, beserta ID PRD/TDD/INFRA yang perlu dibaca. Jika repo belum diamati, nyatakan pencarian awal yang perlu dilakukan; jangan menebak path atau stack.
- **Verify with:** perintah atau langkah verifikasi yang sudah ditemukan di proyek, hasil yang diharapkan menurut AC/DoD, dan bukti yang perlu dicatat. Jika perintah/build/environment belum diketahui, tulis gap itu dan langkah menemukan atau menyiapkannya; jangan mengklaim tes telah dijalankan.
- **Stop if:** keputusan bisnis/desain/akses yang material masih terbuka, `Depends On` belum selesai, sumber saling bertentangan, atau scope write tidak diizinkan. Sebut ID/owner atau keputusan yang diperlukan. Jika tidak ada blocker yang diketahui, nyatakan itu setelah memeriksa sumber terkini.

Handoff menunjuk ke dokumen/ID sumber, bukan menyalin isinya. `TODO` tidak otomatis berarti siap dikode; saat `RESUME` atau `PLAN` untuk agent coding, sebut task berikut yang dependensinya terpenuhi, apa yang masih provisional, dan apakah dapat mulai sesuai izin pengguna. Handoff ini dapat dipakai workflow coding apa pun, termasuk Superpowers bila tersedia. DocForge `PLAN`/`RESUME` hanya menyiapkan konteks; menjalankan implementasi tetap memerlukan permintaan coding yang jelas. Absennya `Agent Handoff` pada TASKS lama adalah gap kegunaan saat diminta handoff, bukan error format v1.

Jika hasil terakhir suatu TC menjadi stale, pertahankan catatan terakhir di `#### Previous Result` dalam kasus yang sama ketika Git/history lain tidak menjaminnya. Field blok ini: `Status`, `Expected Result`, `Actual Result`, `Executed By`, `Executed At`, `Environment`, `Build`, `Evidence`, `Stale Reason`. Status TC kini adalah `NEEDS_REVIEW`, Actual Result kini menjelaskan bahwa AC baru belum diuji, dan Execution Record kini kembali `—`. Previous Result adalah riwayat, bukan PASS current. Lihat [qc.md](qc.md) untuk alur perubahan dan retest.

## Frontmatter turunan dan persetujuan

`revision` bertambah pada write yang disengaja; perubahan manual mungkin tidak memperbaruinya. Karena itu hash konten, bukan revision, menjadi sumber deteksi stale. `APPROVED` wajib memiliki metadata `algorithm: sha256-v1`, actor, waktu UTC, scope, dan content hash. PRD dan dokumen lain di-hash persis; QC memakai scope `QC_PLAN`, yang mencakup links, langkah, dan expected result namun mengecualikan Status, Actual Result, Execution Record, dan Previous Result agar pencatatan eksekusi tidak membatalkan review rencana. Perubahan pada link atau Expected Result tetap membatalkan approval. Dokumen turunan yang memiliki `dependency_fingerprints` wajib memakai `dependency_fingerprint_version: 1`. Key `PRD` menyimpan SHA-256 atas byte file PRD; key entity menyimpan SHA-256 atas blok entity dari heading H3 sampai heading H1–H3 berikutnya, dengan CRLF dinormalisasi dan isi fenced code tetap dihitung. `impact` membandingkan link DES, DEV, SVC, dan ACC per entity; link hilang atau fingerprint belum ada tampil sebagai `UNKNOWN_LINK`. INFRA dan QC juga mempertahankan fingerprint dokumen PRD. Record eksekusi QC menyimpan fingerprint requirement/AC per kasus agar perubahan satu AC hanya membuat hasil kasus terkait stale. Perbarui fingerprint lama dengan `docs sync` setelah meninjau dampak.

`settings.qc_target` memilih salah satu `security.allowed_environments`. `settings.qc_target_build` berisi build yang benar-benar diuji untuk keputusan rilis; string kosong berarti target belum ditetapkan dan readiness tetap BLOCKED. Semua hasil PASS current harus cocok dengan environment dan build tersebut. Jangan mengisi build sebelum menjalankan tes pada target yang dimaksud.

## Contoh minimal

```markdown
---
schema_version: 1
document: PRD
status: DRAFT
revision: 1
---
# Product Requirements Document

## Context
Alat stok internal untuk gudang tunggal.

## Scope
Mencatat penyesuaian stok oleh petugas gudang.

## Functional Requirements

### FR-STOCK-001 — Catat penyesuaian stok
- Status: CONFIRMED
- Priority: MUST
- Source: SRC-001#L3
- Actor: Petugas gudang

#### Description
Petugas gudang dapat mencatat perubahan kuantitas untuk satu barang.

#### Acceptance Criteria
- AC-STOCK-001: Penyesuaian valid mengubah saldo barang sesuai jumlah yang dicatat.
```

## Diagnostik fixture invalid

| Fixture | Diagnostik yang diharapkan | Makna |
|---|---|---|
| `invalid/PRD-malformed.md` | `FRONTMATTER_MALFORMED` | YAML frontmatter tidak tertutup; parser menolak file tanpa memperbaiki otomatis. |
| `invalid/PRD-duplicate-id.md` | `ID_DUPLICATE` | Dua requirement memakai ID yang sama; kandidat ditolak. |
| `invalid/QC-dangling-reference.md` | `REFERENCE_MISSING` | TC menunjuk requirement/AC yang tidak ada pada fixture valid; kandidat ditolak. |

Kode diagnostik di atas adalah nama kontrak untuk fixture, bukan klaim implementasi CLI. Validasi struktural tidak menyatakan requirement benar secara bisnis atau bukti QC dapat dipercaya.
