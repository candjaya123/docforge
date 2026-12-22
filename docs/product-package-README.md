# DocForge 0.2.0-preview for Windows x64

This archive contains a local CLI and embedded dashboard preview. It works offline after extraction and does not require Node.js or an LLM key at runtime.

## Quick start

In PowerShell, from the extracted folder:

```powershell
.\docforge.exe doctor --json
.\docforge.exe --help
```

To open the read-only dashboard, run:

```powershell
.\docforge.exe serve --bind 127.0.0.1 --port 8765
```

Then open `http://127.0.0.1:8765` in a browser. Stop the server with Ctrl+C.

## Install and remove

Run `Install-DocForge.ps1` to install the executable for the current Windows user and add it to that user's PATH. Run `Uninstall-DocForge.ps1` to remove the executable and PATH entry. Uninstall preserves project `.docforge/` data and the project registry.

The `docforge/` directory is the canonical agent skill. Copy it to the agent skill location for the project or user scope described in `RELEASE-NOTES.md`.

## Scope

This is a development preview for Windows x64. The acceptance matrix is incomplete. One fresh-context Codex CLI run used the packaged binary to create and validate a sourced PRD DRAFT in an isolated project after the canonical skill was supplied explicitly with `--add-dir`. The project was moved and relinked, then resumed in a read-only context. This verifies that bounded Windows x64 path only; skill auto-discovery from `.agents`, PRD approval, derived documents, QC execution, and the full AT-01–AT-24 workflow are not verified. Claude and Linux/macOS are not claimed as tested. Known limits and evidence are in `RELEASE-NOTES.md`.

Third-party license texts are in `THIRD-PARTY-NOTICES.txt`.
