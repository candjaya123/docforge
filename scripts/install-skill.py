"""Install, update, or uninstall the DocForge skill without touching project documents."""

import argparse
import os
import shutil
import sys
import tempfile
import uuid
from pathlib import Path

from skill_package import (MANIFEST_NAME, PackageError, _link_or_junction,
                           install_manifest, manifest_bytes, validate_package,
                           verify_install)


LOCATIONS = {
    "shared": Path(".agents/skills/docforge"),
    "codex": Path(".agents/skills/docforge"),
    "claude-code": Path(".claude/skills/docforge"),
    "hermes": Path(".hermes/skills/docforge"),
}


def project_root_from_cwd(cwd):
    """Use the nearest known project root; an unregistered folder is its own root."""
    cwd = Path(cwd).resolve()
    for candidate in (cwd, *cwd.parents):
        registered = candidate / ".docforge" / "project.yaml"
        git_marker = candidate / ".git"
        if (registered.is_file() and not _link_or_junction(registered)) or (
            git_marker.exists() and not _link_or_junction(git_marker)
        ):
            return candidate
    return cwd


def destination_for(agent, scope, target):
    root = Path(target).expanduser().absolute()
    if not root.is_dir() or _link_or_junction(root):
        raise PackageError(f"target root must be an existing real directory: {root}")
    if agent == "hermes" and scope == "project" and not (root / ".git").exists():
        raise PackageError("Hermes project target must be the Git repository root with .git")
    destination = root / LOCATIONS[agent]
    for parent in (destination, root, *destination.parents):
        if parent == root.parent:
            break
        if parent.exists() and _link_or_junction(parent):
            raise PackageError(f"link or junction in destination path: {parent}")
    return destination


def _diff(old, new):
    previous = old["files"] if old else {}
    current = new["files"] if new else {}
    return {
        "added": sorted(set(current) - set(previous)),
        "removed": sorted(set(previous) - set(current)),
        "changed": sorted(path for path in set(current) & set(previous) if current[path] != previous[path]),
    }


def _safe_cleanup(path, parent):
    if path.parent != parent or not path.name.startswith(".docforge-"):
        raise PackageError(f"refusing cleanup outside staging area: {path}")
    if path.exists():
        shutil.rmtree(path)


def perform(agent, scope, target, source=None, *, dry_run=False, update=False, uninstall=False):
    destination = destination_for(agent, scope, target)
    owner_agent = "codex" if agent == "shared" else agent
    if source is None:
        source = Path(__file__).resolve().parents[1] / "skills" / "docforge"
    if update and uninstall:
        raise PackageError("--update and --uninstall cannot be combined")
    old = verify_install(destination, owner_agent, scope) if destination.exists() else None
    if uninstall:
        if old is None:
            print(f"not installed: {destination}")
            return
        print(f"uninstall: {destination}")
        if not dry_run:
            verify_install(destination, owner_agent, scope)
            tombstone = destination.parent / f".docforge-uninstall-{uuid.uuid4().hex}"
            os.replace(destination, tombstone)
            _safe_cleanup(tombstone, destination.parent)
        return
    package = validate_package(source)
    new = install_manifest(package, owner_agent, scope)
    if old and old["package_sha256"] == new["package_sha256"]:
        print(f"already installed: {destination}")
        return
    if old and not update:
        raise PackageError(f"different DocForge package at {destination}; use --dry-run --update to preview, then --update")
    if update and old is None:
        raise PackageError(f"nothing to update at {destination}")
    diff = _diff(old, new)
    print(f"{'update' if old else 'install'}: {destination}")
    for action, paths in diff.items():
        if paths:
            print(f"  {action}: {', '.join(paths)}")
    print(f"  package sha256: {package['package_sha256']}")
    if dry_run:
        return
    destination.parent.mkdir(parents=True, exist_ok=True)
    destination_for(agent, scope, target)
    stage = Path(tempfile.mkdtemp(prefix=".docforge-stage-", dir=destination.parent))
    backup = None
    try:
        shutil.copytree(source, stage, dirs_exist_ok=True)
        (stage / MANIFEST_NAME).write_bytes(manifest_bytes(new))
        verify_install(stage, owner_agent, scope, staged=True)
    except Exception:
        _safe_cleanup(stage, destination.parent)
        raise
    try:
        if old:
            verify_install(destination, owner_agent, scope)
            backup = destination.parent / f".docforge-backup-{uuid.uuid4().hex}"
            os.replace(destination, backup)
        try:
            os.replace(stage, destination)
        except Exception:
            if backup is not None:
                os.replace(backup, destination)
                backup = None
            raise
        if backup is not None:
            _safe_cleanup(backup, destination.parent)
    finally:
        _safe_cleanup(stage, destination.parent)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--agent", default="shared", choices=tuple(LOCATIONS), help="default: shared .agents/skills")
    parser.add_argument("--scope", default="project", choices=("user", "project"), help="default: project")
    parser.add_argument("--target", type=Path, help="home directory for user scope or project root for project scope")
    parser.add_argument("--source", type=Path, help="DocForge skill package; defaults to this repository's skills/docforge")
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--update", action="store_true")
    parser.add_argument("--uninstall", action="store_true")
    args = parser.parse_args()
    target = args.target or (Path.home() if args.scope == "user" else project_root_from_cwd(Path.cwd()))
    try:
        perform(args.agent, args.scope, target, args.source, dry_run=args.dry_run,
                update=args.update, uninstall=args.uninstall)
    except (PackageError, OSError) as error:
        print(f"installation failed: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
