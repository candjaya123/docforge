"""Validation and ownership rules shared by the DocForge skill tools."""

import hashlib
import json
import re
from pathlib import Path
from urllib.parse import unquote


SKILL_FILES = frozenset({
    "SKILL.md",
    *(f"references/{name}.md" for name in ("assessment", "commands", "documents", "qc", "security")),
    *(f"assets/templates/{name}.md" for name in ("PRD", "TDD", "INFRA", "TASKS", "QC")),
})
MANIFEST_NAME = ".docforge-install.json"
LINK = re.compile(r"!?\[[^]]*\]\(([^)]+)\)")


class PackageError(ValueError):
    pass


def _link_or_junction(path):
    return path.is_symlink() or (hasattr(path, "is_junction") and path.is_junction())


def _inventory(root, allowed, *, require_name=True):
    if (require_name and root.name != "docforge") or not root.is_dir() or _link_or_junction(root):
        raise PackageError("source/destination must be a real directory named docforge")
    found = set()
    allowed_dirs = {Path(rel).parent.as_posix() for rel in allowed}
    allowed_dirs |= {Path(rel).parent.parent.as_posix() for rel in allowed}
    for item in root.rglob("*"):
        if _link_or_junction(item):
            raise PackageError(f"link or junction is not allowed: {item}")
        if item.is_file():
            rel = item.relative_to(root).as_posix()
            found.add(rel)
        elif item.is_dir():
            if item.relative_to(root).as_posix() not in allowed_dirs:
                raise PackageError(f"foreign directory: {item}")
        else:
            raise PackageError(f"unsupported entry: {item}")
    if found != allowed:
        raise PackageError(f"file set differs; missing={sorted(allowed - found)}, foreign={sorted(found - allowed)}")


def _frontmatter(text, expected):
    text = text.replace("\r\n", "\n")
    if not text.startswith("---\n"):
        raise PackageError(f"{expected} has no YAML frontmatter")
    end = text.find("\n---\n", 4)
    if end < 0:
        raise PackageError(f"{expected} has unclosed YAML frontmatter")
    fields = {}
    for line in text[4:end].splitlines():
        if ":" in line and not line.startswith((" ", "\t")):
            key, value = line.split(":", 1)
            fields[key.strip()] = value.strip()
    return fields


def _check_links(root, file, text):
    for match in LINK.finditer(text):
        target = match.group(1).split("#", 1)[0].strip().strip("<>")
        if not target or re.match(r"^[a-z][a-z0-9+.-]*:", target, re.I):
            continue
        target = unquote(target)
        resolved = (file.parent / target).resolve()
        if not resolved.is_relative_to(root.resolve()) or not resolved.exists():
            raise PackageError(f"broken or escaping local link in {file}: {target}")


def _digest(files):
    stream = "".join(f"{path}\0{files[path]}\n" for path in sorted(files))
    return hashlib.sha256(stream.encode("utf-8")).hexdigest()


def validate_package(root):
    root = Path(root)
    _inventory(root, SKILL_FILES)
    hashes = {}
    contents = {}
    for rel in sorted(SKILL_FILES):
        data = (root / rel).read_bytes()
        try:
            text = data.decode("utf-8", errors="strict")
        except UnicodeDecodeError as error:
            raise PackageError(f"{rel} is not UTF-8") from error
        if text.startswith("\ufeff") or "\x00" in text:
            raise PackageError(f"{rel} has BOM or NUL bytes")
        contents[rel] = text
        hashes[rel] = hashlib.sha256(data).hexdigest()
        _check_links(root, root / rel, text)
    skill = _frontmatter(contents["SKILL.md"], "SKILL.md")
    if skill.get("name") != "docforge" or not skill.get("description"):
        raise PackageError("SKILL.md needs name: docforge and a description")
    for name in ("PRD", "TDD", "INFRA", "TASKS", "QC"):
        rel = f"assets/templates/{name}.md"
        fields = _frontmatter(contents[rel], rel)
        if fields.get("schema_version") != "1" or fields.get("document") != name:
            raise PackageError(f"{rel} has invalid template metadata")
        if not re.search(r"(?m)^# .+", contents[rel]):
            raise PackageError(f"{rel} needs a document heading")
    return {"schema_version": 1, "files": hashes, "package_sha256": _digest(hashes)}


def verify_install(root, agent, scope, *, staged=False):
    root = Path(root)
    _inventory(root, SKILL_FILES | {MANIFEST_NAME}, require_name=not staged)
    try:
        manifest = json.loads((root / MANIFEST_NAME).read_text(encoding="utf-8"))
    except (OSError, UnicodeError, json.JSONDecodeError) as error:
        raise PackageError("installation manifest is missing or invalid") from error
    if manifest.get("schema_version") != 1 or manifest.get("agent") != agent or manifest.get("scope") != scope:
        raise PackageError("installation manifest belongs to another agent/scope")
    hashes = manifest.get("files")
    if not isinstance(hashes, dict) or set(hashes) != SKILL_FILES or manifest.get("package_sha256") != _digest(hashes):
        raise PackageError("installation manifest has invalid file inventory or digest")
    for rel, expected in hashes.items():
        actual = hashlib.sha256((root / rel).read_bytes()).hexdigest()
        if actual != expected:
            raise PackageError(f"installed file changed since installation: {rel}")
    return manifest


def install_manifest(package, agent, scope):
    return {**package, "agent": agent, "scope": scope}


def manifest_bytes(manifest):
    return (json.dumps(manifest, indent=2, sort_keys=True, ensure_ascii=False) + "\n").encode("utf-8")
