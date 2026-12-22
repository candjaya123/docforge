import importlib.util
import json
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock


ROOT = Path(__file__).resolve().parents[2]
SCRIPT = ROOT / "scripts" / "install-skill.py"
CHECK = ROOT / "scripts" / "check-skill-package.py"
SOURCE = ROOT / "skills" / "docforge"


def run_cli(*args, script=SCRIPT, cwd=ROOT):
    return subprocess.run(
        [sys.executable, str(script), *map(str, args)],
        cwd=cwd, text=True, capture_output=True, check=False,
    )


class InstallerTests(unittest.TestCase):
    def setUp(self):
        # Keep project-root discovery tests outside the checkout now that the
        # repository itself has a .git marker.
        self.temp = tempfile.TemporaryDirectory(prefix="docforge test ")
        self.addCleanup(self.temp.cleanup)
        self.base = Path(self.temp.name) / "café project"
        self.base.mkdir()

    def cli(self, *args):
        return run_cli("--agent", "codex", "--scope", "project", "--target", self.base, *args)

    def test_check_package_emits_hash_manifest(self):
        result = run_cli("--source", SOURCE, script=CHECK)
        self.assertEqual(result.returncode, 0, result.stderr)
        data = json.loads(result.stdout)
        self.assertEqual(len(data["files"]), 11)
        self.assertEqual(len(data["package_sha256"]), 64)

    def test_install_dry_run_repeat_update_and_uninstall(self):
        destination = self.base / ".agents" / "skills" / "docforge"
        preview = self.cli("--dry-run")
        self.assertEqual(preview.returncode, 0, preview.stderr)
        self.assertFalse(destination.exists())
        first = self.cli()
        self.assertEqual(first.returncode, 0, first.stderr)
        self.assertTrue((destination / "SKILL.md").is_file())
        self.assertTrue((destination / ".docforge-install.json").is_file())
        self.assertIn("already installed", self.cli().stdout)
        self.assertEqual(self.cli("--update").returncode, 0)
        self.assertEqual(self.cli("--uninstall").returncode, 0)
        self.assertFalse(destination.exists())
        self.assertTrue(self.base.exists())

    def test_all_agent_and_scope_paths(self):
        cases = [
            ("codex", "user", ".agents/skills/docforge"),
            ("claude-code", "user", ".claude/skills/docforge"),
            ("hermes", "user", ".hermes/skills/docforge"),
            ("codex", "project", ".agents/skills/docforge"),
            ("claude-code", "project", ".claude/skills/docforge"),
        ]
        for index, (agent, scope, rel) in enumerate(cases):
            root = self.base / str(index)
            root.mkdir()
            result = run_cli("--agent", agent, "--scope", scope, "--target", root)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertTrue((root / rel / "SKILL.md").exists())

    def test_default_installs_shared_skill_in_new_open_folder(self):
        result = run_cli(cwd=self.base)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((self.base / ".agents/skills/docforge/SKILL.md").exists())
        self.assertFalse((self.base / ".docforge").exists())
        self.assertIn("already installed", run_cli("--agent", "codex", "--scope", "project", cwd=self.base).stdout)
        self.assertEqual(run_cli("--uninstall", cwd=self.base).returncode, 0)
        self.assertFalse((self.base / ".agents/skills/docforge").exists())

    def test_default_uses_nearest_existing_repo_root_from_subfolder(self):
        repo = self.base / "ongoing repo"
        nested = repo / "app" / "src"
        nested.mkdir(parents=True)
        (repo / ".git").mkdir()
        readme = repo / "README.md"
        readme.write_text("existing project", encoding="utf-8")
        result = run_cli(cwd=nested)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((repo / ".agents/skills/docforge/SKILL.md").exists())
        self.assertFalse((nested / ".agents").exists())
        self.assertEqual(readme.read_text(encoding="utf-8"), "existing project")
        self.assertFalse((repo / ".docforge").exists())

    def test_git_worktree_file_marks_project_root(self):
        repo = self.base / "worktree"
        nested = repo / "src"
        nested.mkdir(parents=True)
        (repo / ".git").write_text("gitdir: ../metadata/worktrees/one\n", encoding="utf-8")
        result = run_cli(cwd=nested)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((repo / ".agents/skills/docforge/SKILL.md").exists())

    def test_registered_project_root_and_explicit_target(self):
        registered = self.base / "registered"
        nested = registered / "module"
        nested.mkdir(parents=True)
        data = registered / ".docforge"
        data.mkdir()
        (data / "project.yaml").write_text("existing project metadata", encoding="utf-8")
        result = run_cli("--agent", "claude-code", cwd=nested)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((registered / ".claude/skills/docforge/SKILL.md").exists())
        self.assertEqual((data / "project.yaml").read_text(encoding="utf-8"), "existing project metadata")
        other = self.base / "explicit target"
        other.mkdir()
        result = run_cli("--target", other, cwd=nested)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((other / ".agents/skills/docforge/SKILL.md").exists())

    def test_unknown_agent_is_rejected_without_writing(self):
        result = run_cli("--agent", "unknown-agent", cwd=self.base)
        self.assertNotEqual(result.returncode, 0)
        self.assertFalse((self.base / ".agents").exists())

    def test_hermes_project_requires_git_root(self):
        args = ("--agent", "hermes", "--scope", "project", "--target", self.base)
        self.assertNotEqual(run_cli(*args).returncode, 0)
        (self.base / ".git").mkdir()
        result = run_cli(*args)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((self.base / ".hermes/skills/docforge/SKILL.md").exists())

    def test_existing_unowned_skill_and_foreign_file_are_preserved(self):
        destination = self.base / ".agents/skills/docforge"
        destination.mkdir(parents=True)
        own_file = destination / "notes.txt"
        own_file.write_text("user content", encoding="utf-8")
        for option in ((), ("--update",), ("--uninstall",)):
            self.assertNotEqual(self.cli(*option).returncode, 0)
            self.assertEqual(own_file.read_text(encoding="utf-8"), "user content")
        shutil.rmtree(destination)
        self.assertEqual(self.cli().returncode, 0)
        own_file.write_text("user content", encoding="utf-8")
        self.assertNotEqual(self.cli("--uninstall").returncode, 0)
        self.assertNotEqual(self.cli("--update").returncode, 0)
        self.assertTrue(own_file.exists())

    def test_changed_owned_file_blocks_update_and_uninstall(self):
        self.assertEqual(self.cli().returncode, 0)
        destination = self.base / ".agents/skills/docforge"
        skill = destination / "SKILL.md"
        skill.write_text(skill.read_text(encoding="utf-8") + "\nuser edit\n", encoding="utf-8")
        self.assertNotEqual(self.cli("--update").returncode, 0)
        self.assertNotEqual(self.cli("--uninstall").returncode, 0)
        self.assertIn("user edit", skill.read_text(encoding="utf-8"))

    def test_update_replaces_owned_package_and_uninstall_keeps_project_data(self):
        source = self.base / "source" / "docforge"
        shutil.copytree(SOURCE, source)
        data = self.base / ".docforge"
        data.mkdir()
        (data / "PRD.md").write_text("project data", encoding="utf-8")
        self.assertEqual(self.cli("--source", source).returncode, 0)
        skill = source / "SKILL.md"
        skill.write_bytes(skill.read_bytes() + b"\nNew package note.\n")
        self.assertNotEqual(self.cli("--source", source).returncode, 0)
        preview = self.cli("--source", source, "--update", "--dry-run")
        self.assertEqual(preview.returncode, 0, preview.stderr)
        update = self.cli("--source", source, "--update")
        self.assertEqual(update.returncode, 0, update.stderr)
        self.assertIn("New package note.", (self.base / ".agents/skills/docforge/SKILL.md").read_text(encoding="utf-8"))
        self.assertEqual(self.cli("--uninstall").returncode, 0)
        self.assertEqual((data / "PRD.md").read_text(encoding="utf-8"), "project data")

    def test_bad_package_rejected_before_destination_changes(self):
        source = self.base / "source" / "docforge"
        shutil.copytree(SOURCE, source)
        (source / "foreign.txt").write_text("extra", encoding="utf-8")
        self.assertNotEqual(self.cli("--source", source).returncode, 0)
        self.assertFalse((self.base / ".agents").exists())
        (source / "foreign.txt").unlink()
        (source / "SKILL.md").write_bytes(b"\xff")
        self.assertNotEqual(run_cli("--source", source, script=CHECK).returncode, 0)

    def test_broken_link_and_foreign_directory_rejected(self):
        source = self.base / "source" / "docforge"
        shutil.copytree(SOURCE, source)
        skill = source / "SKILL.md"
        skill.write_bytes(skill.read_bytes() + b"\n[bad](../outside.md)\n")
        self.assertNotEqual(run_cli("--source", source, script=CHECK).returncode, 0)
        shutil.rmtree(source)
        shutil.copytree(SOURCE, source)
        (source / "foreign-empty").mkdir()
        self.assertNotEqual(run_cli("--source", source, script=CHECK).returncode, 0)

    def test_crlf_package_is_valid_and_hashes_bytes(self):
        source = self.base / "source" / "docforge"
        shutil.copytree(SOURCE, source)
        skill = source / "SKILL.md"
        skill.write_bytes(skill.read_bytes().replace(b"\n", b"\r\n"))
        result = run_cli("--source", source, script=CHECK)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertNotEqual(json.loads(result.stdout)["package_sha256"], json.loads(run_cli("--source", SOURCE, script=CHECK).stdout)["package_sha256"])

    def test_copy_failure_leaves_previous_install_intact(self):
        sys.path.insert(0, str(SCRIPT.parent))
        self.addCleanup(sys.path.remove, str(SCRIPT.parent))
        spec = importlib.util.spec_from_file_location("install_skill", SCRIPT)
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        source = self.base / "source" / "docforge"
        shutil.copytree(SOURCE, source)
        self.assertEqual(self.cli().returncode, 0)
        skill = source / "SKILL.md"
        skill.write_bytes(skill.read_bytes() + b"\nChanged.\n")
        original = (self.base / ".agents/skills/docforge/SKILL.md").read_bytes()
        with mock.patch.object(module.shutil, "copytree", side_effect=OSError("injected copy failure")):
            with self.assertRaises(OSError):
                module.perform("codex", "project", self.base, source, update=True)
        self.assertEqual((self.base / ".agents/skills/docforge/SKILL.md").read_bytes(), original)
        self.assertFalse(list((self.base / ".agents/skills").glob(".docforge-stage-*")))

    def test_failed_replace_rolls_back_previous_install(self):
        sys.path.insert(0, str(SCRIPT.parent))
        self.addCleanup(sys.path.remove, str(SCRIPT.parent))
        spec = importlib.util.spec_from_file_location("install_skill", SCRIPT)
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        source = self.base / "source" / "docforge"
        shutil.copytree(SOURCE, source)
        self.assertEqual(self.cli().returncode, 0)
        skill = source / "SKILL.md"
        skill.write_bytes(skill.read_bytes() + b"\nChanged.\n")
        original = (self.base / ".agents/skills/docforge/SKILL.md").read_bytes()
        real_replace = module.os.replace
        calls = 0

        def fail_second_replace(src, dst):
            nonlocal calls
            calls += 1
            if calls == 2:
                raise OSError("injected replace failure")
            return real_replace(src, dst)

        with mock.patch.object(module.os, "replace", side_effect=fail_second_replace):
            with self.assertRaises(OSError):
                module.perform("codex", "project", self.base, source, update=True)
        self.assertEqual((self.base / ".agents/skills/docforge/SKILL.md").read_bytes(), original)


if __name__ == "__main__":
    unittest.main()
