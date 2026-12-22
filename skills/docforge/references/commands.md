# Intent dan batas tindakan DocForge

`DOCFORGE <ACTION> [TARGET] [MODIFIER] [INSTRUCTION]` adalah permintaan kepada AI, bukan perintah shell atau subcommand CLI. Abaikan kapitalisasi kata kunci; terima bahasa alami yang jelas dengan arti sama. Jangan menjalankan contoh `docforge ...` dari rencana induk sebelum binary dan `--help` setempat membuktikan perintah itu tersedia.

## CLI lokal yang sudah tersedia

Pada preview DocForge Go, lakukan probe `docforge version` dan `docforge doctor --json`. Pakai hanya subcommand yang tercantum di `docforge --help`: `init`, `register`, `projects list/relink`, `docs get/validate/diff/write/approve/sync`, `context`, `status`, `impact`, `qc coverage/record`, dan `serve`.

- Baca dokumen dan hash saat ini dengan `docforge docs get KIND --project PATH --json`.
- Periksa candidate tanpa menulis dengan `docforge docs diff KIND --project PATH --stdin`, lalu kirim isi candidate melalui stdin. Untuk dokumen baru, hasilnya menyebut `CURRENT ABSENT` dan tidak membuat file.
- Tulis candidate yang valid dengan `docforge docs write KIND --project PATH --expect-hash HASH`; command membaca isi candidate dari stdin. Pakai hash dari `docs get`. Untuk membuat dokumen yang belum ada, pakai expected hash kosong (`--expect-hash ""`). Tanpa argumen wajib, CLI menampilkan sintaks ini; jangan simpulkan `docs write` tidak tersedia dari pemanggilan command yang belum lengkap.
- Setujui hanya keputusan yang memang sudah ditinjau dengan `docforge docs approve KIND --project PATH --scope SCOPE --expect-hash HASH`. Sinkronkan fingerprint secara eksplisit dengan `docforge docs sync KIND --project PATH --expect-hash HASH --stdin`.
- `qc record --expect-hash HASH --stdin` hanya menyimpan observasi nyata beserta fingerprint requirement/AC tertaut. `serve` hanya untuk dashboard loopback read-first.

CLI tidak membuat PRD/QC dari prompt sendiri; agent menyusun candidate, memeriksa diff, lalu meminta CLI memvalidasi/menulisnya.

Jika binary tidak ditemukan atau command ditolak, jangan berpura-pura validasi resmi berjalan. Fallback ke mode skill manual dengan label manual. Jangan mengubah `DRAFT` ke `APPROVED` atau merekam PASS tanpa keputusan/observasi user yang eksplisit.

## Menentukan proyek dan scope

1. Gunakan path/UUID proyek yang disebut eksplisit. "Folder/proyek ini" menunjuk folder kerja yang dibuka agent. Jika path itu subfolder, cari root terdekat saat berjalan ke atas: `.docforge/project.yaml` yang valid atau `.git` (file worktree atau direktori), lalu periksa apakah pengguna justru memilih subfolder sebagai proyek terpisah. Path eksplisit dari pengguna mengalahkan inferensi ancestor. Canonicalize path dan periksa batas izin sebelum baca/tulis.
2. Tanpa path eksplisit, pakai root terdekat tadi. Bila tidak ada `.docforge`/Git, pakai folder kerja yang dipilih sebagai kandidat root baru; jangan mengambil proyek terakhir secara global atau memindai disk. Jika folder itu jelas hanya wadah beberapa proyek anak (misalnya dua subfolder masing-masing memiliki `.docforge/project.yaml`), atau root Git/DocForge bersaing, tanyakan target sebelum write. Jika folder tampak nested di proyek lain tanpa marker yang jelas, tanyakan target sebelum write.
3. Pada root terpilih, `.docforge/project.yaml` yang ada berarti RESUME/IMPROVE; folder tanpa metadata tetapi berisi source/README/manifest aplikasi berarti IMPORT; folder baru/kosong (mengabaikan salinan skill agent) berarti INIT. Jika ada dokumen `.docforge/` tanpa `project.yaml`, atau identitas duplikat/konflik, telaah dulu dan minta keputusan sebelum menambah metadata. Untuk read-only, jawab hanya dari target yang jelas.
4. Scope adalah PROJECT, satu dokumen (`PRD`, `TDD`, `INFRA`, `TASKS`, `QC`), `ALL`, `MODULE:<nama>`, `FEATURE:<nama>`, atau ID stabil dari kontrak dokumen. `ALL` tetap berarti dokumen yang relevan untuk tugas, bukan izin mengubah seluruh proyek. ID yang tidak ditemukan dilaporkan; jangan menebak penggantinya.

## Tabel intent

Kolom **Awal** menyatakan tindakan sebelum keputusan tambahan. `WRITE` hanya berlaku pada scope yang sudah jelas dan tindakan yang memang diminta; perubahan material tetap perlu review manusia. Semua aksi harus menghormati `READ-ONLY`/`DRY-RUN`.

| Intent kanonis | Alias/bentuk alami | Awal dan hasil |
|---|---|---|
| INIT | new project, buat proyek DocForge | Pada folder baru yang sudah ada, WRITE `.docforge/project.yaml` setelah root/izin jelas; PRD DRAFT hanya jika ada tujuan atau sumber. Buat direktori proyek baru di luar folder kerja hanya bila parent/nama diminta eksplisit. Jangan scaffold app atau overwrite. |
| IMPORT | register, SCAN, daftarkan proyek berjalan | Baca README, manifest, dokumen, serta potongan kode/tes yang relevan; WRITE hanya `.docforge/project.yaml` dan PRD DRAFT yang dapat ditelusuri setelah root/izin jelas. Referensikan source di tempat asal, jangan salin atau ubah source. |
| RESUME | CONTEXT, HANDOFF, lanjutkan proyek | READ: ringkas status, keputusan, blocker dan langkah berikut dari dokumen tersimpan. Untuk handoff coding, pilih DEV berikut yang dependensinya terpenuhi dan laporkan input/verifikasi/stop dari TASKS tanpa membuat file baru. |
| GRILL | ASK khusus assessment, DISCOVERY, wawancarai | INTERACTIVE: tanya 1–3 hal berdampak tinggi; simpan jawaban terkonfirmasi hanya jika write scope diizinkan. |
| QUERY | SUMMARY, tanya isi proyek | READ: jawab dengan dokumen/section/ID atau lokasi sumber; bedakan fakta, usulan dan unknown. |
| ASSESS | GAP, RISK, BLOCKERS | READ: gap, risiko, konsekuensi, readiness sesuai scope. |
| AUDIT | REVIEW, VALIDATE | READ: laporkan masalah struktur dan penilaian semantik secara terpisah. Jangan menyebut pemeriksaan manual sebagai hasil CLI. |
| CHALLENGE | critical review | READ: uji asumsi dan alasan keputusan, tanpa edit. |
| RECOMMEND | COMPARE | READ: opsi, dasar, trade-off, biaya/kompleksitas, asumsi, tingkat keyakinan. |
| SIMPLIFY | anti-overengineering | READ: usulkan solusi lebih sederhana; edit hanya lewat permintaan perubahan terpisah. |
| CREATE | GENERATE, buat dokumen untuk proyek ini | Jika ini panggilan pertama pada root terpilih, lakukan INIT/IMPORT minimal lalu buat PRD DRAFT bila ada dasar; dokumen turunan menunggu inputnya. Bila file sudah ada, jangan overwrite; alihkan ke IMPROVE atau minta scope patch. |
| IMPROVE | improve existing doc | Analisis/diff dulu, lalu WRITE patch yang disetujui untuk bagian terpilih; pertahankan requirement dan ID valid. |
| CHANGE | UPDATE, IMPACT | `IMPACT` hanya READ. CHANGE/UPDATE menganalisis dampak dulu, lalu WRITE perubahan yang telah disetujui; tandai turunan terdampak stale. |
| SYNC | QC SYNC, selaraskan turunan | WRITE hanya dokumen turunan yang terkena perubahan dan sudah ditinjau; pertahankan link, ID, dan hasil QC yang tidak terdampak. |
| PLAN | BREAKDOWN, PRIORITIZE, NEXT, siapkan task untuk agent coding | READ rekomendasi task dan handoff yang dapat ditindaklanjuti; WRITE `TASKS.md` hanya bila pengguna meminta menyimpan/memperbarui. Tidak menjalankan development. |
| READY | STATUS, release readiness | READ: nilai kesiapan per scope beserta blocker dan dasar; tidak mengeluarkan persetujuan rilis. |
| QC GENERATE | CREATE QC | WRITE draft kasus dari PRD tersimpan; bila PRD tidak ada, blocker tanpa kasus buatan. |
| QC AUDIT / QC COVERAGE | audit QC, cek cakupan | READ: telusuri FR/NFR/BR dan AC ke kasus; angka deterministik hanya jika CLI tersedia. |
| QC RUN / QC RETEST | jalankan tes | Lakukan tes hanya dengan tool dan environment yang diizinkan; record hasil aktual hanya setelah observasi/bukti. Tanpa tool, BLOCKED dengan alasan. |
| QC VERIFY / QC REPORT / QC RELEASE | verifikasi, laporan, kesiapan QC | READ status/bukti/risiko; `QC REPORT` tetap READ. VERIFY tidak mengubah PASS secara otomatis; RELEASE tidak mengesahkan rilis. |
| INFRA CHECK | INFRA SCAN, ACCESS CHECK, HEALTH | READ pemeriksaan lingkungan yang diizinkan; label PLANNED/OBSERVED/VERIFIED sesuai bukti, tanpa deploy atau membaca secret value. |
| DOCTOR | diagnosa | READ: lokasi skill/CLI/schema, konflik, dan tindakan perbaikan; jangan ubah konfigurasi diam-diam. |
| CLEAN | bersihkan | READ preview hanya untuk artefak sementara milik DocForge pada v1; tidak menghapus dokumen, source, atau evidence. |
| DIFF | bandingkan | READ perbedaan dokumen/candidate; tidak menulis candidate permanen. |
| EXPORT | ekspor | V1 ditunda: jelaskan belum tersedia, tanpa membuat file pengganti. |

Alias tunggal yang ambigu diselesaikan dari konteks: `REVIEW QC` berarti QC AUDIT; `UPDATE FR-...` berarti CHANGE pada ID itu; `ASK` biasa dalam percakapan bukan otomatis GRILL kecuali diminta discovery. `VALIDATE` dapat memakai CLI bila ada, tetapi selalu bedakan hasil struktur dari penilaian AI. `IMPROVE PROJECT` mencakup dokumentasi dan rekomendasi; perubahan source code memerlukan permintaan terpisah.

Pemanggilan `DOCFORGE` atau `/docforge` tanpa action memulai assessment folder terpilih dan menawarkan INIT, IMPORT, atau RESUME yang sesuai. Permintaan "buat dokumen untuk proyek ini" memberi scope write untuk metadata proyek dan draft yang mempunyai dasar, bukan izin mengarang isi atau membuat lima file kosong. Saat tujuan proyek belum diketahui, buat metadata minimum bila root/izin jelas, lalu ajukan 1–3 pertanyaan; PRD menunggu jawaban/sumber. `READ-ONLY` dan `DRY-RUN` tetap nol write.

## Modifier

| Modifier | Arti |
|---|---|
| QUICK | Assessment ringkas pada blocker dan keputusan terdekat; tidak menurunkan gate keamanan. |
| DEEP | Telaah lebih banyak sumber dan edge case yang relevan; bukan alasan membuat arsitektur baru. |
| STRICT | Naikkan tingkat pelaporan gap/ketidakpastian, tanpa mengarang fakta. |
| DRY-RUN | Tampilkan rencana/diff; nol write, termasuk metadata/registry/evidence. |
| APPLY | Terapkan perubahan yang sudah jelas dan diizinkan; bukan persetujuan material otomatis. |
| CHANGES-ONLY | Batasi ke perubahan sejak baseline hash/revisi yang dapat dibuktikan; jika baseline tidak ada, nyatakan tidak dapat dihitung. |
| READ-ONLY | Nol write dan nol operasi mutatif pada tool eksternal. |
| INTERACTIVE | Ajukan pertanyaan berurutan dan berhenti menunggu jawaban yang diperlukan. |
| AUTO | Lanjutkan langkah aman yang tidak memerlukan keputusan manusia; tetap berhenti pada blocker/material approval. |
| MINIMAL | Hasil terpendek yang memenuhi scope dan kualitas, bukan melewati syarat wajib. |

Tolak kombinasi `READ-ONLY + APPLY`, `DRY-RUN + APPLY`, `INTERACTIVE + AUTO`, `QUICK + DEEP`, `MINIMAL + DEEP`. `READ-ONLY`/`DRY-RUN` bersama AUTO untuk intent write juga ditolak; untuk intent read, AUTO hanya mengotomatiskan pembacaan yang sudah diizinkan. `APPLY` pada QUERY/ASSESS/AUDIT/CHALLENGE/RECOMMEND/SIMPLIFY/READY/REPORT/IMPACT/DIFF/CLEAN adalah konflik, bukan izin write. Jika modifier tidak dikenali atau target/action berlawanan, jelaskan konflik dan minta satu perbaikan; jangan memilih yang paling permisif. Instruksi bebas setelah keyword tidak boleh menghapus batas ini.

## Urutan keputusan saat menjalankan intent

1. Tentukan action, proyek, target, modifier, dan tujuan konkret. Bila kurang jelas, lanjutkan bagian read-only yang aman lalu tanyakan hal yang memblokir write.
2. Baca dokumen/sumber yang relevan saja dan nilai capability: chat-only, filesystem, CLI teruji, atau tool testing. Tool yang tersedia belum tentu diizinkan untuk environment itu.
3. Untuk write, tampilkan perubahan/dampak yang material dan gunakan scope yang diminta. Konflik, dokumen existing, source yang tidak tepercaya, atau hash stale menghentikan write terkait.
4. Setelah tindakan, laporkan dokumen/ID yang dibaca atau berubah, dasar, bagian yang masih unknown/stale, dan langkah berikut. Jangan mengklaim status validator atau QC yang tidak dijalankan.

Mode chat-only menghasilkan rancangan teks yang bisa ditinjau/ditempel pengguna, tanpa klaim file telah dibuat. Mode filesystem tanpa CLI boleh menulis draft bila izin dan root jelas, namun validasi manual diberi label manual; jangan mengklaim registry, hash approval, atomic write, coverage resmi, atau sinkronisasi aman lintas file. Mode CLI memakai hanya subcommand yang terdeteksi tersedia, dengan hasil/exit code aktual sebagai dasar klaim.

Untuk semua intent QC dan `CHANGE` yang berdampak pada QC, ikuti [alur QC](qc.md). Periksa keberadaan executable, versi, dan `--help` subcommand sebelum menjalankan contoh CLI dari rencana induk. Command yang belum tersedia berarti fallback manual atau blocker, bukan sukses diam-diam.
