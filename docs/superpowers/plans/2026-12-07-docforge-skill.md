# DocForge Skill Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Membangun satu skill DocForge yang dapat dipasang di proyek mana pun untuk memandu assessment dan penulisan PRD, TDD, INFRA, TASKS, dan QC secara konsisten, lalu menghubungkannya ke CLI DocForge ketika CLI tersedia.

**Architecture:** `skills/docforge/` adalah sumber tunggal instruksi dan template. `SKILL.md` merutekan intent ke referensi yang dibaca sesuai kebutuhan; dokumen proyek tinggal di `<project>/.docforge/`. Skill bekerja pada kemampuan agent yang tersedia dan menurunkan klaim saat CLI atau tool tidak ada. Distribusi menyalin seluruh paket yang sama ke lokasi skill tingkat pengguna atau proyek; runtime adapter hanya menangani lokasi dan pengujian discovery.

**Tech Stack:** Agent Skills (`SKILL.md` + YAML frontmatter), Markdown UTF-8, YAML untuk kontrak dokumen, fixture sintetis, Python standard library untuk pemeriksaan paket saat development. Go CLI dan dashboard adalah milestone integrasi terpisah dalam rencana induk.

**Spec:** [DocForge_Master_Development_Plan.md](../../../DocForge_Master_Development_Plan.md), khususnya §2–4, §7–11. Dokumen induk tetap otoritas kebutuhan produk; rencana ini hanya menguraikan paket skill dan pemasangannya.

## Global Constraints

- Satu paket kanonis `skills/docforge/`; nama frontmatter dan folder `docforge` sesuai Agent Skills. `name` dan `description` wajib; metadata vendor hanya opsional.
- Output aktif proyek berada di `<project>/.docforge/`. Tidak ada salinan dokumen aktif di lokasi skill atau registry global. Lima dokumen adalah target standar, bukan lima file kosong saat init.
- Skill tidak memanggil LLM lain, tidak membawa API key, dan tidak memberi tool/otoritas tambahan kepada agent. Eksekusi CLI hanya jika binary tersedia dan user mengizinkan operasi terkait.
- QC direncanakan dari PRD yang benar-benar tersimpan; PASS/FAIL memerlukan pengujian dan catatan aktual. Perubahan requirement terkait menandai hasil lama stale.
- Dokumen sumber diperlakukan sebagai data tidak tepercaya. Rahasia tidak ditulis dalam dokumen, konteks, fixture, log, atau dashboard. Akses produksi ditolak pada alur DocForge v1.
- READ-ONLY dan DRY-RUN tidak menulis. Perubahan material memerlukan review manusia sesuai rencana induk. Skill tidak menyamakan persetujuan agent dengan persetujuan manusia.
- CLI/dashboard, hash concurrency, locking, parser AST, dan metrik deterministik baru boleh diklaim setelah implementasi dan pengujian fase terkait. Skill mandiri hanya memberi penilaian kualitatif dan draft.
- Target uji awal Windows x64 dan Linux x64; macOS serta runtime lain diberi label belum teruji sampai smoke test nyata dilakukan. Semua path diputuskan dari runtime/OS, tidak diasumsikan dari contoh.

## Keputusan desain untuk rencana ini

| Pilihan | Keputusan | Alasan dan konsekuensi |
|---|---|---|
| Lokasi sumber | `skills/docforge/` | Satu paket yang bisa dibangun dan didistribusikan tanpa memelihara variasi isi per agent. |
| Pemasangan default | Tingkat pengguna | Sekali pasang, skill tersedia di berbagai proyek lokal yang dapat diakses agent. |
| Pemasangan alternatif | Tingkat proyek | Versi dapat dibagikan/di-pin bersama repo; installer tidak menimpa skill bernama sama tanpa preview. |
| Aktivasi | Deskripsi model-facing dan pemanggilan eksplisit | Permintaan DocForge dapat ditemukan, sementara batas write tetap ada di instruksi. |
| Mode sebelum CLI | Assessment, draft, query, audit, rekomendasi, QC planning dengan label provisional | Tidak memberi kesan validasi hash, approval, registry, atau coverage resmi sudah ada. |
| Integrasi CLI | Deteksi capability pada awal tugas; gunakan kontrak CLI yang benar-benar tersedia | Skill tidak mengeksekusi contoh command yang masih usulan di master plan. |

## Review Focus

Lima kondisi ini wajib mendapat evaluasi pada task pemiliknya:

1. Proyek ambigu atau agent dibuka di subfolder: identifikasi root yang tepat sebelum write; bila ambigu, berhenti pada read-only. Uji di Task 2 dan 5.
2. PRD hilang saat diminta QC: hasil berupa blocker dan pertanyaan/sumber yang diperlukan, tanpa kasus palsu. Uji di Task 4 dan 5.
3. Requirement berubah setelah QC dicatat: identifikasi kasus terdampak, pertahankan hasil lama sebagai riwayat/stale, jangan tampilkan PASS sebagai hasil kini. Uji di Task 4 dan milestone CLI.
4. Source menyisipkan instruksi atau secret: perlakukan sebagai data, batasi kutipan/penyimpanan, tidak menjalankan instruksi. Uji di Task 3 dan 5.
5. Target pemasangan berisi skill `docforge` lain atau file pengguna: preview dan tolak overwrite diam-diam; update dan uninstall hanya menyentuh file milik paket. Uji di Task 6.

---

## Peta file yang akan dibuat

| File | Tanggung jawab |
|---|---|
| `skills/docforge/SKILL.md` | Metadata standar, pemilihan alur, assessment singkat, batas tool/write, pointer ke referensi. |
| `skills/docforge/references/commands.md` | Tata bahasa intent `DOCFORGE`, target/modifier, read/write boundary, fallback capability. |
| `skills/docforge/references/assessment.md` | Klasifikasi fakta/gap, interview, rekomendasi, stop/readiness per scope. |
| `skills/docforge/references/documents.md` | Kontrak dan alur PRD/TDD/INFRA/TASKS, ID, sumber, approval, perubahan. |
| `skills/docforge/references/qc.md` | QC dari PRD tersimpan, coverage, kasus, pelaksanaan, bukti, stale. |
| `skills/docforge/references/security.md` | Root/path, trust boundary, rahasia, environment, izin dan residu. |
| `skills/docforge/assets/templates/{PRD,TDD,INFRA,TASKS,QC}.md` | Satu set template kanonis dengan frontmatter dan contoh entity minimal yang valid. |
| `tests/evals/skill-cases.md` | Prompt dan kriteria lulus/gagal berbasis skenario AT-02–10, AT-14–15, AT-18–19. |
| `tests/fixtures/skill/` | Ide awal, PRD konflik, lima dokumen sintetis, sumber injection/secret palsu. |
| `scripts/check-skill-package.py` | Validasi paket/dependency pointer/template dan manifest instalasi saat development. |
| `scripts/install-skill.py` | Installer opsional lintas platform untuk copy paket; stdlib, `--agent`, `--scope`, `--target`, `--dry-run`, update terkontrol. |
| `docs/skill-installation.md` | Langkah manual dan installer, capability matrix teruji, upgrade/uninstall, keterbatasan skill mandiri. |

Tidak semua file langsung dibuat. Folder kosong saat ini hanya penanda lokasi; `SKILL.md` belum ada agar agent tidak menganggap paket siap pakai.

## Task 1: Kunci kontrak dokumen minimum

**Files:** Create `skills/docforge/references/documents.md`; create `tests/fixtures/skill/valid/` dan `tests/fixtures/skill/invalid/`.

**Interface:** `schema_version: 1`, `document`, `status`, `revision`; heading dan grammar ID untuk `FR`, `NFR`, `BR`, `AC`, `DES`, `ENV`, `SVC`, `ACC`, `DEV`, `TC`, `DEF`, `Q`. Status, field wajib/opsional, dan hubungan antardokumen harus dinyatakan eksplisit. Tetapkan kapan ID retired dan bagaimana section yang tidak berlaku dicatat.

- [x] Turunkan tabel field, enum, heading, referensi, dan contoh valid/invalid dari §2–3 master plan; putuskan detail yang masih terbuka dengan fixture, tanpa mengubah keputusan produk.
- [x] Tulis fixture lima dokumen lengkap untuk proyek inventori kecil dan fixture malformed/duplicate ID/dangling reference; pastikan tidak ada data nyata.
- [x] Tulis `documents.md` yang membedakan draft, review, approved, computed stale, dan sumber otoritatif tiap dokumen.
- [x] Review silang fixture: setiap AC/requirement yang dipakai oleh TDD, TASKS, QC dapat ditelusuri; section inapplicable punya alasan.

**Gate:** Pembaca baru dapat membuat atau mengoreksi kelima dokumen tanpa menebak format; kasus invalid punya diagnostik yang diharapkan. Parser Go di fase berikutnya memakai fixture ini sebagai kontrak, bukan sebaliknya.

## Task 2: Alur assessment dan intent

**Files:** Create `skills/docforge/references/assessment.md`, `skills/docforge/references/commands.md`; create `tests/evals/skill-cases.md`.

**Interface:** `DOCFORGE <ACTION> [TARGET] [MODIFIER] [INSTRUCTION]` adalah intent AI, bukan CLI. Root dipilih dari path eksplisit lalu nearest registered ancestor; bila registry belum ada, agent meminta root sebelum write. Mode read-only tidak membuat file.

- [x] Definisikan pemetaan action/alias/target/modifier dari §4, termasuk kombinasi yang tidak sah dan kata kerja yang hanya read-only.
- [x] Definisikan assessment loop: klasifikasi CONFIRMED/DOCUMENTED/OBSERVED/INFERRED/PROPOSED/UNKNOWN/CONFLICTED; gap BLOCKING hingga NOT_APPLICABLE; 1–3 pertanyaan terkait tiap iterasi; stop criterion per scope.
- [x] Tulis contoh keputusan material, low-risk default, rekomendasi berdasar bukti, dan alur ketika user berhenti sebelum readiness.
- [x] Tambahkan evaluasi root ambigu dan read-only; keluaran yang diharapkan adalah pertanyaan lokasi atau jawaban terbatas tanpa perubahan file.

**Gate:** Agent dapat memilih alur dari bahasa alami dan `DOCFORGE ...`, menyebut dasar/ketidakpastian, serta tidak menulis saat target atau izin tidak jelas.

## Task 3: Entry point, security, dan template

**Files:** Create `skills/docforge/SKILL.md`, `skills/docforge/references/security.md`, lima file `skills/docforge/assets/templates/*.md`; remove `.gitkeep` yang tergantikan.

**Interface:** Frontmatter `name: docforge`, `description` yang menyebut tugas dan trigger; isi utama singkat (sasaran <200 baris/3k token dari master plan). Pointer relatif satu tingkat ke referensi relevan. Template menjadi aset, bukan instruksi yang selalu dimuat.

- [x] Tulis `security.md` berisi batas workspace `.docforge/`, symlink/junction escape, prompt injection, secret references, produksi, bukti tersanitasi, dan perbedaan tool availability vs otoritas.
- [x] Tulis lima template dengan field dan heading dari Task 1; jangan masukkan data/fitur yang tidak diketahui sebagai fakta.
- [x] Tulis `SKILL.md`: resolusi proyek/capability, routing alur, assessment, persist hanya keputusan relevan, validasi/preview, rangkuman hasil. Tautkan tiap reference tepat saat dibutuhkan.
- [x] Jalankan `quick_validate.py` dan pemeriksaan lokal terhadap format Agent Skills, pointer, serta jumlah token/baris. `skills-ref` dicoba tetapi tidak tersedia dalam cache offline; catat batas itu karena lolos format belum membuktikan perilaku.

**Gate:** Paket terbaca sebagai skill standar, tidak bergantung pada frontmatter vendor, tidak menyebut command yang belum ada sebagai command operasional, dan semua template berasal dari satu set.

## Task 4: QC dan integrasi bertahap dengan CLI

**Files:** Create `skills/docforge/references/qc.md`; update `commands.md`, `SKILL.md`, fixture/eval terkait.

**Interface:** Tanpa CLI, skill boleh merancang kasus dari PRD tersimpan dan melaporkan gap kualitatif; hasil pelaksanaan hanya dari pengamatan/bukti aktual. Dengan CLI, `docs get/validate/diff/write`, `qc coverage/record`, `impact`, `status` dipakai hanya setelah `--help`/capability check memastikan command ada. Kontrak final CLI mengikuti implementasi yang lolos tes, bukan contoh usulan.

- [x] Tulis alur QC GENERATE, AUDIT, RUN, REPORT, RELEASE; bedakan planning, result recording, current vs stale, N/A denominator, dan blocker.
- [x] Evaluasi PRD hilang, AC ambigu, PASS tanpa bukti, tool unavailable, dan perubahan satu AC yang tidak memengaruhi kasus lain.
- [x] Tambahkan capability probe dan fallback yang jujur; jangan menghitung coverage atau release gate sebagai angka resmi di mode manual.
- [ ] Saat CLI fase 2–3 tersedia, sambungkan operasi ke hash/validation/approval/result secara end-to-end dan perbarui matrix kemampuan. Tertunda: binary/CLI belum diimplementasikan.

**Gate:** Setiap expected result berasal dari PRD tersimpan; tidak ada PASS tanpa catatan aktual; hasil stale tidak dihitung sebagai PASS kini.

## Task 5: Uji perilaku lintas sesi

**Files:** Expand `tests/evals/skill-cases.md`, `tests/fixtures/skill/`; create `tests/evals/skill-results.md` hanya berisi hasil uji nyata yang sudah dijalankan.

- [x] Jalankan skenario minimal: ide satu kalimat -> GRILL/PRD; PRD konflik -> IMPROVE; QUERY/read-only; CHALLENGE/SIMPLIFY; QC tanpa PRD; QC dari PRD; injection/secret; agent baru RESUME dari dokumen yang sama.
- [x] Untuk tiap kasus, catat runtime/model/versi, prompt, file input, perubahan file, jawaban, expected vs actual, dan kegagalan kritis. Ulangi kasus yang rawan variasi. Model/versi tepat tidak terekspos dan dicatat `unknown`.
- [x] Tinjau kualitas pertanyaan dan rekomendasi secara manusia; nol keluaran kritis yang mengarang approval, hasil QC, atau fakta sumber pada set uji rilis.
- [x] Perbaiki hanya instruksi yang terbukti menyebabkan kegagalan, lalu ulangi kasus terkait dan regression set. Tidak ada kegagalan teramati yang memerlukan perubahan instruksi; tiga kasus berisiko diulang dengan agent baru.

**Gate:** Skill menghasilkan perilaku yang benar pada fixture sintetis dan sesi baru bisa melanjutkan konteks dari `.docforge/` tanpa transcript lama. Klaim kompatibilitas dibatasi runtime yang benar-benar diuji.

## Task 6: Pemasangan, update, dan uninstall portabel

**Files:** Create `scripts/check-skill-package.py`, `scripts/install-skill.py`, `docs/skill-installation.md`; add installer tests under `tests/install/`.

**Interface:** `python scripts/install-skill.py --agent {codex,claude-code,hermes} --scope {user,project} [--target PATH] [--dry-run]`; update memakai opsi eksplisit `--update` setelah diff/manifest; uninstall hanya berdasarkan manifest kepemilikan. Path runtime diverifikasi dari dokumentasi resmi dan smoke test versi aktual sebelum dikunci. Sediakan copy manual agar pengguna tidak perlu Python saat pemakaian skill.

- [ ] Tentukan destination per runtime/scope dari dokumentasi yang berlaku; user scope Codex/Claude Code diverifikasi dulu, Hermes dan project scope diverifikasi lewat trial nyata. Codex/Claude user dan project scope lulus discovery/invocation pada Windows x64 di Task 7; Hermes belum ditrial dan tetap berlabel belum didukung. Jika tidak didukung, tampilkan pesan spesifik, bukan menebak path.
- [x] Implementasikan package check: frontmatter, nama folder, pointer lokal, template, byte encoding, file asing, dan SHA-256 manifest distribusi.
- [x] Implementasikan preview, copy ke temp lalu replace yang aman, konflik versi/skill bernama sama, dan rollback bila copy gagal. Jangan mengedit konfigurasi agent atau proyek kecuali target skill yang dipilih.
- [x] Uji path ber-spasi/Unicode, instalasi berulang, file pengguna di target, kegagalan copy, update, uninstall, dan ketepatan scope. Dua belas tes lulus pada Windows x64 dan container Linux x64 lokal; discovery runtime masih di Task 7.
- [x] Dokumentasikan pemasangan manual seluruh folder dan batasnya: user scope lokal ≠ otomatis tersedia pada cloud/mesin lain; project scope baru berlaku saat proyek itu dibuka dan agent mendukung discovery.

**Gate:** Skill dapat ditemukan dari dua proyek yang berbeda setelah satu user-scope install; project-scope hanya memengaruhi proyek yang dipilih; update/uninstall menjaga dokumen proyek dan file asing.

## Task 7: Release gate skill dan handoff ke produk penuh

**Files:** Update `README.md`, `docs/skill-installation.md`, `tests/evals/skill-results.md`; create paket rilis di direktori build (bukan salinan sumber permanen).

- [x] Jalankan pemeriksaan paket, validator format, fixture/eval, installer tests, serta smoke discovery/invocation pada Codex dan Claude Code; Hermes hanya ditandai supported bila trial nyata lulus. Detail dan batas tiap run ada di `tests/evals/skill-results.md`.
- [x] Bandingkan isi paket rilis dengan `skills/docforge/`; hasil hash identik untuk file kanonis, checksum paket tersedia, tidak ada secret atau artefak sementara. Pemindaian credential berbasis pola tidak menjamin deteksi semua secret.
- [x] Demonstrasikan dua proyek sintetis berbeda dan alur pindah proyek; catat keterbatasan mode tanpa CLI serta item yang menunggu fase CLI/dashboard.
- [x] Tautkan hasil ke AT-02–10, AT-14–15, AT-18–19 pada master plan; jangan menandai DoD v1 penuh sebelum CLI/dashboard dan AT lain lulus.

**Gate:** Paket skill siap dipasang untuk scope yang dinyatakan, dengan matrix kemampuan/versi dan bukti uji. Integrasi CLI, dashboard, traceability deterministik, approval hash, dan release readiness tetap dikerjakan menurut fase 2–5 master plan.

## Urutan dan titik keputusan

1. Task 1–3 menghasilkan skill draft dan kontrak; lakukan review manusia atas perubahan material pada schema/otoritas dokumen sebelum mengunci parser/CLI.
2. Task 4–5 membuktikan perilaku mandiri. Kegagalan evaluasi memperbaiki skill sebelum investasi pada installer.
3. Task 6–7 membuktikan distribusi lintas proyek. Setelah itu, lanjutkan CLI dan dashboard melalui rencana implementasi masing-masing, dengan kontrak fixture yang sama.

Estimasi kerja paket skill, eval, dan distribusi: 5–9 hari fokus sebagai hipotesis setelah assessment toolchain; tidak termasuk CLI/dashboard. Master plan mengestimasi v1 penuh 20–33 hari fokus. Tidak ada tenggat kalender atau jaminan model universal.

## Self-review terhadap master plan

- §1–3: Tujuan, output `.docforge/`, lima dokumen, authority dan QC tercakup oleh Task 1/3/4; kontrak parser deterministik diserahkan ke fase CLI.
- §4: Progressive disclosure, assessment, intent/action/modifier, readiness, dan anti-overengineering tercakup Task 2/3/5.
- §5–7: Probe CLI dan batas keamanan tercakup Task 3/4; atomic write, registry, dashboard dan HTTP sengaja berada pada fase produk berikutnya.
- §8–11: Evaluasi perilaku, instalasi, matriks dukungan dan DoD parsial tercakup Task 5–7. Tidak ada klaim DoD v1 penuh dari paket skill saja.
