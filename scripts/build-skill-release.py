"""Build a byte-verified, reproducible DocForge skill archive."""

import argparse
import hashlib
import json
import re
import sys
import zipfile
from pathlib import Path

from skill_package import PackageError, validate_package


SECRET_PATTERN = re.compile(
    rb"AKIA[0-9A-Z]{16}|-----BEGIN [A-Z ]*PRIVATE KEY-----|"
    rb"gh[pousr]_[A-Za-z0-9_]{30,}|sk-[A-Za-z0-9_-]{20,}"
)


def build(source, output):
    source, output = Path(source), Path(output)
    manifest = validate_package(source)
    if output.resolve().is_relative_to(source.resolve()):
        raise PackageError("release output must be outside the skill package")
    if output.exists() and any(output.iterdir()):
        raise PackageError(f"release output must be empty: {output}")
    content = {}
    for rel in sorted(manifest["files"]):
        data = (source / rel).read_bytes()
        if SECRET_PATTERN.search(data):
            raise PackageError(f"possible credential in {rel}; review before release")
        if hashlib.sha256(data).hexdigest() != manifest["files"][rel]:
            raise PackageError(f"source changed during build: {rel}")
        content[rel] = data
    output.mkdir(parents=True, exist_ok=True)
    archive = output / "docforge-skill.zip"
    with zipfile.ZipFile(archive, "w") as zipped:
        for rel, data in content.items():
            info = zipfile.ZipInfo(f"docforge/{rel}", date_time=(1980, 1, 1, 0, 0, 0))
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = 0o100644 << 16
            zipped.writestr(info, data)
    with zipfile.ZipFile(archive) as zipped:
        if set(zipped.namelist()) != {f"docforge/{rel}" for rel in content}:
            raise PackageError("archive contains unexpected entries")
        for rel, data in content.items():
            if zipped.read(f"docforge/{rel}") != data:
                raise PackageError(f"archive differs from source: {rel}")
    (output / "skill-manifest.json").write_text(
        json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )
    archive_hash = hashlib.sha256(archive.read_bytes()).hexdigest()
    (output / "SHA256SUMS.txt").write_text(
        f"{archive_hash}  docforge-skill.zip\n", encoding="ascii"
    )
    return archive_hash


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=Path(__file__).resolve().parents[1] / "skills" / "docforge")
    parser.add_argument("--output", type=Path, default=Path(__file__).resolve().parents[1] / "build" / "release")
    args = parser.parse_args()
    try:
        digest = build(args.source, args.output)
    except (PackageError, OSError, zipfile.BadZipFile) as error:
        print(f"release build failed: {error}", file=sys.stderr)
        return 1
    print(f"{digest}  {args.output / 'docforge-skill.zip'}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
