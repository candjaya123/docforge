# DocForge

Status: paket **skill mandiri** punya bukti uji pada Codex CLI dan Claude Code di Windows x64. Codex fresh-context menggunakan binary paket untuk menulis dan memvalidasi satu PRD DRAFT, lalu melanjutkan proyek read-only setelah relink. Skill diberikan eksplisit lewat `--add-dir`; auto-discovery, alur QC penuh, dan uji Claude terkini belum diverifikasi. Parser preview memeriksa kontrak dokumen, jenis link, dan dampak ke entity turunan. Preview CLI/dashboard belum memenuhi gerbang rilis DocForge v1. Lihat [bukti runtime](tests/evals/skill-results.md), [matriks acceptance](docs/acceptance-results.md), [status preview](docs/product-preview.md), dan [rencana implementasi](docs/superpowers/plans/2026-12-22-docforge-v1-implementation.md).

- [Rencana produk](DocForge_Master_Development_Plan.md) adalah sumber kebutuhan dan batasan produk.
- [Rencana pembuatan skill](docs/superpowers/plans/2026-12-07-docforge-skill.md) menjabarkan paket skill portabel, cara pemasangan, dan gerbang pengujiannya.
- [Panduan pemasangan](docs/skill-installation.md) berisi pilihan scope, installer, update/uninstall, dan salinan manual.
- [Hasil evaluasi](tests/evals/skill-results.md) memisahkan perilaku skill yang pernah diuji, pemeriksaan CLI/dashboard preview, dan gerbang rilis yang masih terbuka.
- [Preview CLI dan dashboard](docs/product-preview.md) mencatat build, penggunaan, dan batas yang belum lulus rilis.
- [Audit dependency dan lisensi](docs/dependency-review.md) mencatat versi terkunci, lisensi, dan notice di arsip produk.
- [Instruksi build paket preview Windows x64](docs/product-preview.md) menjelaskan cara membuat binary, dashboard, installer, dan checksum dari source.
- [Panduan pemasangan skill](docs/skill-installation.md) menjelaskan pemasangan dan update paket skill mandiri.

Satu instalasi tingkat pengguna telah diuji dari dua proyek sintetis berbeda pada Codex dan Claude Code. Instalasi tingkat proyek hanya muncul di proyek yang dipilih. Salinan profil untuk smoke test telah dihapus setelah uji; ikuti panduan bila ingin memasangnya kembali.

## Mulai dari folder proyek mana pun

Buka terminal di folder proyek baru atau repo yang sudah berjalan, lalu jalankan installer dari checkout DocForge:

```powershell
python "E:\WORK\docforge\scripts\install-skill.py"
```

Pada mesin lain, ganti path itu dengan lokasi checkout DocForge setempat. Tanpa opsi, installer memilih root DocForge/Git terdekat atau folder aktif jika belum ada marker, lalu memasang skill di `.agents/skills/docforge/`. Untuk Claude Code, jalankan dengan `--agent claude-code`; `--target "PATH_ROOT_PROYEK"` memilih root secara eksplisit. Setelah itu, buka proyek di agent dan minta: **“DOCFORGE buat dokumen untuk proyek ini.”** Folder baru memperoleh metadata minimum dan pertanyaan bila tujuannya belum jelas; repo berjalan dibaca lebih dulu, lalu dibuat PRD DRAFT yang bersumber. Dokumen turunan baru dibuat saat inputnya cukup. Cara pasang agent lain dan fallback manual ada di [panduan pemasangan](docs/skill-installation.md).

## Handoff ke agent coding

Minta `DOCFORGE PLAN TASKS` atau `DOCFORGE RESUME TASKS` untuk memilih satu `DEV` dan menyiapkan handoff di `.docforge/TASKS.md`. Setiap task baru mencantumkan sumber requirement/desain, titik mulai repo yang benar-benar diketahui, cara verifikasi, dan kondisi berhenti. Agent coding dapat memakai task itu bersama Superpowers atau workflow lain; jika repo/perintah tes belum diperiksa, handoff menyatakannya sebagai gap. DocForge tidak membuat `AGENTS.md` tambahan secara default.
