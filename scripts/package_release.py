#!/usr/bin/env python3
"""Package docgen release assets: platform bundles (binary + usage) and checksums."""
import hashlib
import shutil
import sys
import tarfile
import tempfile
import zipfile
from pathlib import Path

from package_dev import build_dev_package

ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / "dist"
USAGE = ROOT / "使用说明.md"


def make_tar(stage: Path, out: Path):
    with tarfile.open(out, "w:gz") as tar:
        tar.add(stage, arcname=stage.name)


def make_zip(stage: Path, out: Path):
    with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as zf:
        for path in sorted(stage.rglob("*")):
            if path.is_file():
                arc = stage.name + "/" + str(path.relative_to(stage)).replace("\\", "/")
                zf.write(path, arc)


def sha256(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def main():
    if len(sys.argv) != 2:
        print("usage: package_release.py <version>", file=sys.stderr)
        return 2
    version = sys.argv[1]
    DIST.mkdir(parents=True, exist_ok=True)
    linux_bin = DIST / f"docgen-{version}-linux-x64"
    windows_bin = DIST / f"docgen-{version}-windows-x64.exe"
    for p in (linux_bin, windows_bin, USAGE):
        if not p.exists():
            print(f"missing {p}; run build first", file=sys.stderr)
            return 2

    with tempfile.TemporaryDirectory(prefix="docgen-pkg-") as td:
        tmp = Path(td)

        linux = tmp / f"docgen-{version}-linux-x64"
        linux.mkdir(parents=True)
        shutil.copy2(linux_bin, linux / "docgen")
        (linux / "docgen").chmod(0o755)
        shutil.copy2(USAGE, linux / "使用说明.md")
        linux_tar = DIST / f"docgen-{version}-linux-x64.tar.gz"
        make_tar(linux, linux_tar)

        win = tmp / f"docgen-{version}-windows-x64"
        win.mkdir(parents=True)
        shutil.copy2(windows_bin, win / "docgen.exe")
        shutil.copy2(USAGE, win / "使用说明.md")
        win_zip = DIST / f"docgen-{version}-windows-x64.zip"
        make_zip(win, win_zip)

    dist_usage = DIST / "USAGE.zh-CN.md"
    shutil.copy2(USAGE, dist_usage)
    dev_assets = build_dev_package(version)
    assets = [linux_bin, windows_bin, linux_tar, win_zip, dist_usage, *dev_assets]
    lines = [f"{sha256(p)}  {p.name}" for p in assets]
    (DIST / "SHA256SUMS.txt").write_text("\n".join(lines) + "\n", encoding="utf-8")
    for p in assets:
        print(f"{p} ({p.stat().st_size} bytes)")
    print(DIST / "SHA256SUMS.txt")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
