"""Exercise entry-point scripts exclusively with disposable homes and targets."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

SKILLS = Path(__file__).resolve().parents[1]


class InstallTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="mw skill install ")
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.checkout = self.root / "checkout with spaces" / "skills"
        self.checkout.mkdir(parents=True)
        shutil.copytree(SKILLS / "millwright", self.checkout / "millwright")
        shutil.copytree(SKILLS / "scripts", self.checkout / "scripts")
        for name in ["install.sh", "uninstall.sh"]:
            shutil.copy2(SKILLS / name, self.checkout / name)
        self.home = self.root / "home"
        self.home.mkdir()
        self.target = self.home / ".agents/skills/millwright"

    def run_script(self, action, *args):
        return subprocess.run([str(self.checkout / (action + ".sh")), *args],
                              cwd=self.root, env={**os.environ, "HOME": str(self.home)},
                              capture_output=True, text=True)

    def test_default_install_uninstall_idempotent_and_preserves_other_skills(self):
        self.target.parent.mkdir(parents=True)
        unrelated = self.target.parent / "other-skill"
        unrelated.mkdir()
        (unrelated / "keep").write_text("untouched")
        for _ in range(2):
            result = self.run_script("install")
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertTrue(self.target.is_symlink())
            self.assertEqual(self.target.resolve(), self.checkout / "millwright")
            self.assertTrue((self.target / "references/operations.md").is_file())
        for _ in range(2):
            result = self.run_script("uninstall")
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertFalse(os.path.lexists(self.target))
        self.assertEqual((unrelated / "keep").read_text(), "untouched")
        self.assertTrue((self.checkout / "millwright/SKILL.md").is_file())

    def test_custom_destination(self):
        directory = self.root / "custom skill directory"
        result = self.run_script("install", "--skills-dir", str(directory))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((directory / "millwright").is_symlink())
        self.assertFalse(self.target.parent.exists())
        result = self.run_script("uninstall", "--skills-dir", str(directory))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertFalse(os.path.lexists(directory / "millwright"))

    def test_refuses_existing_directory_file_and_foreign_dangling_link(self):
        self.target.parent.mkdir(parents=True)
        for kind in ["directory", "file", "link"]:
            with self.subTest(kind=kind):
                if kind == "directory":
                    self.target.mkdir()
                    (self.target / "keep").write_text("untouched")
                elif kind == "file":
                    self.target.write_text("untouched")
                else:
                    self.target.symlink_to(self.root / "missing-foreign-skill")
                for action in ["install", "uninstall"]:
                    result = self.run_script(action)
                    self.assertNotEqual(result.returncode, 0)
                    self.assertIn("Refusing", result.stderr)
                    self.assertTrue(os.path.lexists(self.target))
                if kind == "directory":
                    self.assertEqual((self.target / "keep").read_text(), "untouched")
                    shutil.rmtree(self.target)
                else:
                    if kind == "file":
                        self.assertEqual(self.target.read_text(), "untouched")
                    self.target.unlink()

    def test_missing_uninstall_does_not_create_directories(self):
        result = self.run_script("uninstall")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertFalse(self.target.parent.exists())

    def test_help_does_not_install(self):
        result = self.run_script("install", "--help")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("--skills-dir", result.stdout)
        self.assertFalse(self.target.parent.exists())
