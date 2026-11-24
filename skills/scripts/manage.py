#!/usr/bin/env python3
"""Install/remove checkout links only. Never activate factories or modify skill content."""
import argparse
import os
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=["install", "uninstall"])
    parser.add_argument("--skills-dir", type=Path, default=Path.home() / ".agents/skills",
                        help="user-level skill directory (default: ~/.agents/skills)")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    sources = sorted(path for path in root.iterdir()
                     if path.is_dir() and not path.is_symlink() and (path / "SKILL.md").is_file())
    destination = args.skills_dir.expanduser().absolute()
    if not sources:
        parser.error("No bundled skills found")

    # Preflight the whole pack before making changes. Refuse unknown directories,
    # files and links, including dangling links; there is deliberately no --force.
    for source in sources:
        target = destination / source.name
        if os.path.lexists(target) and not owned(target, source):
            parser.error(f"Refusing to {args.action}: {target} exists and is not a link to {source}")
        if args.action == "install" and target == source:
            parser.error("Cannot install over the source skill directory")

    if args.action == "install":
        destination.mkdir(parents=True, exist_ok=True)
    for source in sources:
        target = destination / source.name
        if args.action == "install":
            if owned(target, source):
                print(f"Already installed: {target}")
            else:
                # symlink creation fails if anything appeared after preflight;
                # unlike ln's directory mode, it never creates a nested link.
                target.symlink_to(source, target_is_directory=True)
                print(f"Installed: {target} -> {source}")
        elif owned(target, source):
            target.unlink()
            print(f"Uninstalled: {target}")
        else:
            print(f"Not installed: {target}")


def owned(target, source):
    return target.is_symlink() and os.readlink(target) == str(source)


if __name__ == "__main__":
    try:
        main()
    except OSError as error:
        print(f"Skill operation failed (earlier links may have changed): {error}", file=sys.stderr)
        sys.exit(1)
