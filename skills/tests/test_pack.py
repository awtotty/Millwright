"""Offline packaging checks; do not execute factory scripts or touch user state."""
import re
import shutil
import tempfile
import unittest
from pathlib import Path

PACK = Path(__file__).resolve().parents[1] / "millwright"


class SkillPackTests(unittest.TestCase):
    def test_frontmatter_and_required_material(self):
        text = (PACK / "SKILL.md").read_text()
        self.assertTrue(text.startswith("---\nname: millwright\n"))
        self.assertIn("\ndescription: ", text)
        for path in ["references/local-factory.md", "references/operations.md",
                     "references/export-import.md",
                     "templates/FACTORY.md", "examples/engineering/README.md"]:
            self.assertTrue((PACK / path).is_file(), path)

    def test_copied_pack_links_are_self_contained(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory) / "millwright"
            shutil.copytree(PACK, root)
            for document in root.rglob("*.md"):
                for target in re.findall(r"\]\(([^)]+)\)", document.read_text()):
                    if "://" in target or target.startswith("#"):
                        continue
                    resolved = (document.parent / target.split("#")[0]).resolve()
                    self.assertTrue(resolved.is_relative_to(root), (document, target))
                    self.assertTrue(resolved.exists(), (document, target))

    def test_no_application_or_runtime_dependencies(self):
        for path in PACK.rglob("*"):
            self.assertFalse(path.is_symlink(), str(path))
            self.assertNotIn(path.name, {"node_modules", "package.json", ".env", "auth.json"})
        text = (PACK / "SKILL.md").read_text()
        self.assertIn("Installation alone does not activate automation", text)
        self.assertIn("No Millwright CLI", text)


if __name__ == "__main__":
    unittest.main()
