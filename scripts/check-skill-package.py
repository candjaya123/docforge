"""Validate the canonical DocForge skill and print its SHA-256 manifest."""

import argparse
import json
import sys
from pathlib import Path

from skill_package import PackageError, validate_package


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=Path(__file__).resolve().parents[1] / "skills" / "docforge")
    parser.add_argument("--output", type=Path, help="write the distribution manifest outside the skill folder")
    args = parser.parse_args()
    try:
        manifest = validate_package(args.source)
        body = json.dumps(manifest, indent=2, sort_keys=True) + "\n"
        if args.output:
            if args.output.resolve().is_relative_to(args.source.resolve()):
                raise PackageError("--output must be outside the skill package")
            args.output.write_text(body, encoding="utf-8")
        else:
            print(body, end="")
    except (PackageError, OSError) as error:
        print(f"package check failed: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
