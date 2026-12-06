#!/usr/bin/env python3
"""Build the offline source development package."""
import shutil
import tarfile
import tempfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / "dist"

ROOT_FILES = [
    "go.mod",
    "docs_embed.go",
    "Makefile",
    "README.md",
    "AGENTS.md",
    "使用说明.md",
    "离线开发说明.md",
    "build-offline.sh",
    "build-offline.bat",
    ".gitignore",
]
DIRS = ["cmd", "internal", "web", "testdata", "docs", "skills", "scripts"]
IGNORE = shutil.ignore_patterns(
    "*.pdf", "*.code-workspace", "__pycache__", "*.pyc", ".git", "dist", ".openidea", "*.log"
)


def make_tar(stage: Path, out: Path):
    with tarfile.open(out, "w:gz") as tar:
        tar.add(stage, arcname=stage.name)


def make_zip(stage: Path, out: Path):
    with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as zf:
        for path in sorted(stage.rglob("*")):
            if path.is_file():
                arc = stage.name + "/" + str(path.relative_to(stage)).replace("\\", "/")
                zf.write(path, arc)


def build_dev_package(version: str) -> list[Path]:
    DIST.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="docgen-dev-") as td:
        stage = Path(td) / f"docgen-{version}-dev-offline"
        stage.mkdir(parents=True)
        for name in ROOT_FILES:
            src = ROOT / name
            if src.exists():
                shutil.copy2(src, stage / name)
        for name in DIRS:
            src = ROOT / name
            if src.exists():
                shutil.copytree(src, stage / name, ignore=IGNORE)
        out_tar = DIST / f"docgen-{version}-dev-offline.tar.gz"
        out_zip = DIST / f"docgen-{version}-dev-offline.zip"
        make_tar(stage, out_tar)
        make_zip(stage, out_zip)
        return [out_tar, out_zip]
