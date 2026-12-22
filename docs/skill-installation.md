# Memasang skill DocForge

Status: perilaku **skill mandiri** memiliki bukti uji historis pada Codex CLI 0.153.4 dan Claude Code 2.1.332 di Windows x64, termasuk user/project scope. Untuk CLI baru, Codex fresh-context berhasil membaca PRD dari project di dalam workspace; pembacaan project di luar workspace ditolak sandbox. Percobaan Claude Code memberi peringatan model provider tidak dikenal lalu tidak selesai. Alur write/QC agent belum diverifikasi penuh. CLI/dashboard tersedia sebagai preview Windows x64; lihat [bukti dan batas runtime](../tests/evals/skill-results.md) serta [panduan preview](product-preview.md). Tes installer lulus pada Linux x64, tetapi discovery agent Linux dan Hermes belum diuji.

## Pasang dari folder proyek yang dibuka

Masuk ke folder proyek baru atau repo yang sudah berjalan. Gunakan path absolut ke checkout DocForge:

```powershell
python "E:\WORK\docforge\scripts\install-skill.py"
```

Pada mesin lain, ganti path dengan lokasi checkout DocForge setempat. Default-nya `--agent shared --scope project`: skill masuk ke `<root>/.agents/skills/docforge/`. Installer memilih `.docforge/project.yaml` atau `.git` terdekat dari folder aktif; bila keduanya tidak ada, folder aktif menjadi root. Marker `.git` berupa file pada worktree juga dikenali. Untuk proyek di subfolder yang memang terpisah, atau root yang belum jelas, gunakan `--target "PATH_ROOT_PROYEK"`. Pemasangan skill sendiri tidak membuat `.docforge/` atau mengubah dokumen proyek.

Untuk Claude Code jalankan `python "E:\WORK\docforge\scripts\install-skill.py" --agent claude-code` dari folder yang sama. Dua lokasi itu dapat dipasang berdampingan bila tim memakai keduanya. Untuk Hermes gunakan `--agent hermes` pada root Git dan ikuti langkah trust runtime. Sesudah memasang, buka proyek dalam agent, lalu minta **“DOCFORGE buat dokumen untuk proyek ini”** (atau `/docforge ...` bila runtime mendukung slash command). Folder baru tanpa tujuan yang jelas memperoleh metadata minimum dan pertanyaan; repo berjalan dibaca dari README, dokumen, manifest, dan kode yang relevan. PRD DRAFT hanya dibuat dari tujuan atau sumber yang tersedia, tanpa menganggap kode sebagai keputusan produk yang disetujui. TDD, INFRA, TASKS, dan QC menunggu input masing-masing; file sumber proyek tidak diubah.

## Lokasi tujuan

`--target` menunjuk **direktori home** untuk `--scope user`, atau **root proyek** untuk `--scope project`. Tanpa `--target`, installer memakai home pengguna atau root proyek terdekat dari direktori kerja saat ini. Lokasi berikut mengikuti dokumentasi [Agent Skills](https://agentskills.io/specification), [Codex](https://developers.openai.com/api/reference/cli), [Claude Code](https://code.claude.com/docs/en/skills), dan [Hermes](https://hermes-agent.nousresearch.com/docs/user-guide/features/skills). Bukti discovery/pemanggilan Codex dan Claude yang ada berlaku untuk alur skill mandiri yang dievaluasi saat itu; akses CLI dan hasil runtime terbaru tercatat terpisah di hasil evaluasi.

| Agent | User scope | Project scope | Catatan |
|---|---|---|---|
| Shared (`--agent shared`, termasuk Codex) | `<home>/.agents/skills/docforge/` | `<project>/.agents/skills/docforge/` | Discovery skill mandiri pada kedua scope pernah diuji di Windows x64. Fresh-context Codex berhasil menjalankan satu read CLI pada project scope di workspace; project di luar workspace diblokir sandbox. Beberapa agent lain mengenali lokasi ini menurut dokumentasi `gh skill`, tetapi belum diuji satu per satu. `--agent codex` adalah alias lokasi dan kepemilikan installer yang sama. |
| Claude Code | `<home>/.claude/skills/docforge/` | `<project>/.claude/skills/docforge/` | Kedua scope discovery skill mandiri pernah diuji pada Windows x64; fresh-context CLI terbaru tidak selesai setelah peringatan model provider. User scope ditemukan dari dua proyek. |
| Hermes | `<home>/.hermes/skills/docforge/` | `<git-root>/.hermes/skills/docforge/` | Installer/path terdokumentasi, tetapi discovery/invocation belum diuji. Project scope memerlukan root Git dan `hermes skills trust`; pengaturan Hermes dapat menonaktifkannya. |

User scope membuat satu salinan lokal yang dapat ditemukan dari proyek berbeda **jika runtime mendukung lokasi itu dan melakukan discovery**. Scope ini tidak menyalin skill ke cloud atau mesin lain. Project scope hanya berlaku saat proyek tersebut dibuka dan runtime mendukung discovery pada lokasi proyek.

Format `SKILL.md` mengikuti spesifikasi Agent Skills, tetapi spesifikasi itu tidak menetapkan satu lokasi discovery untuk semua agent. [GitHub CLI `gh skill install`](https://cli.github.com/manual/gh_skill_install) mendokumentasikan `.agents/skills` sebagai lokasi bersama untuk beberapa agent. Agent lain dapat memerlukan lokasi khusus, pengaturan discovery/trust, atau instalasi manual. Jika runtime tidak mengenali skill dari lokasi proyek, arahkan agent secara eksplisit ke `<root>/.agents/skills/docforge/SKILL.md` atau salinan `docforge/SKILL.md` yang diekstrak, lalu minta ia membaca referensi yang dirutekan. Cara ini memerlukan akses baca/tulis filesystem pada runtime; agent tanpa akses file tidak dapat membuat dokumen proyek otomatis. Klaim kompatibilitas aktual hanya berlaku pada runtime yang tercantum di bagian bukti uji.

## Paket rilis

[Arsip `docforge-skill.zip`](../build/release-current/docforge-skill.zip) memuat hanya folder `docforge/`; setelah ekstraksi, salin folder itu ke lokasi pada tabel. [Manifest](../build/release-current/skill-manifest.json) berisi SHA-256 tiap file dan digest paket. [SHA256SUMS](../build/release-current/SHA256SUMS.txt) berisi SHA-256 arsip. Pemeriksaan sebelum rilis membandingkan byte setiap entri arsip dengan sumber `skills/docforge/`, memverifikasi jumlah 11 file, serta memindai beberapa pola credential berkeyakinan tinggi. Pemindaian pola bukan audit keamanan menyeluruh.

Bangun ulang dari checkout ini dengan `python scripts/build-skill-release.py --output PATH_KOSONG`. Direktori output harus kosong agar artefak lama tidak bercampur. Skrip rilis tidak memasukkan installer; Python hanya diperlukan bila memakai installer atau membangun ulang paket, bukan saat skill bekerja.

Untuk menyiapkan implementasi bagi agent coding, minta `DOCFORGE PLAN TASKS` atau `DOCFORGE RESUME TASKS`. Handoff ringkas disimpan pada tiap work item yang relevan di `.docforge/TASKS.md`, dengan rujukan ke PRD/TDD/INFRA/QC yang ada. Skill tidak membuat `AGENTS.md` atau berkas handoff lain secara otomatis. Perintah tes dan path kode ditulis hanya setelah diperiksa di repo target.

## Installer (Python 3, hanya untuk pemasangan)

Pemeriksa paket dijalankan dari root repositori yang berisi `skills/docforge/` dan `scripts/`; installer dapat dipanggil lewat path absolut dari folder proyek mana pun. Pemeriksa menolak file asing, symlink/junction, link lokal yang rusak atau keluar paket, metadata tidak cocok, dan file non-UTF-8. JSON keluarannya memuat SHA-256 per file serta digest paket; `--output` dapat menyimpan manifest distribusi di luar folder skill.

```text
python scripts/check-skill-package.py
python scripts/check-skill-package.py --output skill-manifest.json
python scripts/install-skill.py --agent shared --scope user --dry-run
python scripts/install-skill.py --agent shared --scope user
```

Ganti `--agent` dengan `claude-code` atau `hermes`; gunakan `--scope project --target "PATH_ROOT_PROYEK"` untuk satu proyek. `--source PATH` memilih folder paket bernama `docforge` di luar checkout ini. Installer tidak mengubah konfigurasi agent, file `.docforge/` proyek, atau skill lain. `--agent shared` dan `--agent codex` menunjuk instalasi yang sama; keduanya dapat dipakai untuk update/uninstall instalasi tersebut.

Perbarui hanya instalasi yang dulu dibuat installer dan belum diubah secara lokal:

```text
python scripts/install-skill.py --agent codex --scope user --update --dry-run
python scripts/install-skill.py --agent codex --scope user --update
python scripts/install-skill.py --agent codex --scope user --uninstall --dry-run
python scripts/install-skill.py --agent codex --scope user --uninstall
```

Dry run menampilkan lokasi, berkas yang bertambah/berubah/hilang, dan digest tanpa menulis. Instalasi pertama menyalin ke direktori sementara lalu mengganti target. Update memakai cadangan dan rollback jika penggantian gagal. `.docforge-install.json` di dalam skill mencatat agent, scope, dan hash file milik installer. File tambahan, perubahan lokal, atau folder `docforge` tanpa manifest menghentikan update/uninstall; selesaikan konflik itu secara manual setelah memeriksa isinya. Manifest adalah pelindung terhadap perubahan tidak sengaja, bukan tanda tangan keamanan.

## Pemasangan tanpa Python

Pada GitHub CLI versi yang menyediakan `gh skill`, periksa `gh skill --help`, lalu gunakan [`gh skill install`](https://cli.github.com/manual/gh_skill_install) dengan `--from-local`, `--agent`, dan `--scope project` untuk agent yang didukung CLI tersebut. Ini jalur alternatif dengan metadata instalasi milik `gh`, bukan milik installer Python DocForge; jangan mencampur perintah update/uninstall keduanya pada direktori tujuan yang sama. `gh` lokal saat penyusunan panduan ini belum memiliki subcommand `skill`, sehingga jalur ini belum diuji di workspace ini.

Salin **seluruh** folder `skills/docforge/` dengan struktur internalnya ke salah satu lokasi tabel. Contoh PowerShell untuk user scope Codex:

```powershell
$source = (Resolve-Path '.\skills\docforge').Path
$skills = Join-Path $HOME '.agents\skills'
New-Item -ItemType Directory -Force -Path $skills | Out-Null
Copy-Item -LiteralPath $source -Destination $skills -Recurse
```

Contoh Bash untuk user scope Codex pada Linux:

```bash
mkdir -p "$HOME/.agents/skills"
cp -R ./skills/docforge "$HOME/.agents/skills/"
```

Periksa dahulu jika `docforge/` sudah ada; salinan manual tidak memiliki manifest kepemilikan, sehingga installer akan menolak update/uninstall otomatis. Untuk Claude Code/Hermes, ganti parent sesuai tabel. Pada project scope, gunakan root proyek sebagai parent. Salin ulang atau hapus folder manual hanya setelah memastikan isinya milik salinan tersebut.

Setelah pemasangan, buka proyek di runtime yang dipilih dan panggil skill secara eksplisit dengan instruksi DocForge. Bila tidak terdeteksi, periksa lokasi, pengaturan discovery/trust runtime, serta isi `SKILL.md`. Paket ini menyediakan alur assessment dan draft dokumen; hash approval, registry, coverage deterministik, dan release gate resmi menunggu CLI/dashboard DocForge.

## Bukti uji (7–8 Desember 2026)

- Windows x64: Python 3.14.2; tes installer dan pembangun rilis mencakup path ber-spasi/Unicode, konflik kepemilikan, rollback, byte arsip, dan build deterministik.
- Linux x64: Python 3.11.2 pada container lokal `golang:1.26-bookworm` tanpa jaringan; tes installer yang sama lulus. Ini menguji skrip pemasangan, bukan discovery agent Linux.
- Codex CLI 0.153.4 dan Claude Code 2.1.332: project scope memuat skill dan menghentikan QC saat PRD tidak ada. Satu user-scope install per runtime ditemukan dari dua proyek terpisah; percobaan read-only tidak membuat `.docforge/`.
- Codex lalu Claude Code membaca PRD DRAFT yang sama dalam sesi baru dan menemukan ide inventori serta `Q-WAREHOUSE-001`, `Q-ACCESS-001`, `Q-STOCK-001`. Hash PRD tidak berubah. Detail dan batas setiap AT ada di [hasil evaluasi](../tests/evals/skill-results.md).
- Bootstrap terbaru pada folder kosong dan repo berjalan diuji dengan agent Codex desktop fresh-context. Suite installer/rilis 18/18 lulus pada Windows dan Linux x64; discovery/invocation bootstrap ini pada runtime agent lain belum diuji. Temuan metadata `classification` pada run awal repo berjalan diperbaiki dan diuji ulang; lihat [hasil evaluasi](../tests/evals/skill-results.md).
