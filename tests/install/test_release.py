import hashlib
import json
import subprocess
import sys
import tempfile
import unittest
import zipfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
SOURCE = ROOT / "skills" / "docforge"
SCRIPT = ROOT / "scripts" / "build-skill-release.py"


class ReleaseTests(unittest.TestCase):
    def test_archive_matches_canonical_files_and_is_reproducible(self):
        with tempfile.TemporaryDirectory(prefix="docforge-release-", dir=ROOT) as temp:
            archives = []
            for name in ("one", "two"):
                output = Path(temp) / name
                result = subprocess.run(
                    [sys.executable, str(SCRIPT), "--source", str(SOURCE), "--output", str(output)],
                    text=True, capture_output=True, check=False,
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                manifest = json.loads((output / "skill-manifest.json").read_text(encoding="utf-8"))
                archive = output / "docforge-skill.zip"
                archives.append(archive.read_bytes())
                with zipfile.ZipFile(archive) as zipped:
                    self.assertEqual(set(zipped.namelist()), {f"docforge/{path}" for path in manifest["files"]})
                    for path, digest in manifest["files"].items():
                        actual = zipped.read(f"docforge/{path}")
                        self.assertEqual(actual, (SOURCE / path).read_bytes())
                        self.assertEqual(hashlib.sha256(actual).hexdigest(), digest)
                line = (output / "SHA256SUMS.txt").read_text(encoding="ascii").strip()
                self.assertEqual(line, f"{hashlib.sha256(archives[-1]).hexdigest()}  docforge-skill.zip")
            self.assertEqual(archives[0], archives[1])


if __name__ == "__main__":
    unittest.main()
