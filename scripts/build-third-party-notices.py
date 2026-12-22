"""Collect the licenses for code linked into the DocForge product binary."""

from __future__ import annotations

import argparse
import json
import subprocess
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]


def read_license(path: Path, label: str) -> str:
    try:
        text = path.read_text(encoding="utf-8")
        return "\n".join(line.rstrip() for line in text.splitlines()).strip()
    except OSError as error:
        raise RuntimeError(f"license for {label} is missing at {path}: {error}") from error


def module_license(module: str) -> tuple[str, str]:
    result = subprocess.run(
        ["go", "list", "-m", f"-f={{{{.Dir}}}}", module],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=False,
    )
    if result.returncode:
        raise RuntimeError(result.stderr.strip() or f"cannot locate Go module {module}")
    directory = Path(result.stdout.strip())
    return module, read_license(directory / "LICENSE", module)


def collect_notices() -> str:
    go_root = subprocess.run(
        ["go", "env", "GOROOT"], cwd=ROOT, capture_output=True, text=True, check=True
    ).stdout.strip()
    sections = [
        (
            "Go toolchain",
            read_license(Path(go_root) / "LICENSE", "Go toolchain"),
        ),
    ]
    for module in ("github.com/yuin/goldmark", "gopkg.in/yaml.v3"):
        sections.append(module_license(module))

    sections.append(
        (
            "Apache License 2.0 (license text referenced by gopkg.in/yaml.v3)",
            read_license(ROOT / "web" / "node_modules" / "typescript" / "LICENSE", "Apache License 2.0"),
        )
    )
    package_data = json.loads((ROOT / "web" / "package.json").read_text(encoding="utf-8"))
    for package in ("react", "react-dom", "scheduler"):
        version = package_data["dependencies"].get(package)
        if package == "scheduler":
            lock = json.loads((ROOT / "web" / "package-lock.json").read_text(encoding="utf-8"))
            version = lock["packages"][f"node_modules/{package}"]["version"]
        if not version:
            raise RuntimeError(f"runtime package {package} is not declared")
        license_text = read_license(ROOT / "web" / "node_modules" / package / "LICENSE", package)
        sections.append((f"{package} {version}", license_text))

    output = [
        "DocForge third-party notices",
        "",
        "The following license texts apply to code linked into the Windows product binary or its embedded dashboard.",
    ]
    for label, text in sections:
        output.extend(("", f"## {label}", "", "```text", text, "```"))
    return "\n".join(output) + "\n"


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--output",
        type=Path,
        default=ROOT / "docs" / "THIRD-PARTY-NOTICES.txt",
    )
    args = parser.parse_args()
    try:
        content = collect_notices()
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(content, encoding="utf-8", newline="\n")
    except (OSError, RuntimeError, subprocess.CalledProcessError, KeyError) as error:
        parser.exit(1, f"license notice build failed: {error}\n")
    print(args.output)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
