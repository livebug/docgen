#!/usr/bin/env python3
"""Package docgen release assets: platform bundles + AI bundle + SHA256SUMS."""
import hashlib
import shutil
import sys
import tarfile
import tempfile
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / "dist"

AI_START = """# docgen AI 快速接入

- 版本：{version}
- 形态：单文件 CLI + 原生 Web；CLI-first，不需要 MCP。
- 完整说明：`docs/ai-integration.md`
- 技能：`skills/docgen/SKILL.md`
- 接口：`docs/api.md`

## 三步

```bash
docgen lint template.docx --json
docgen schema --template template.docx
docgen render --template template.docx --values values.json --out filled.docx --json
```

检查 `placeholdersLeft == 0`。

## 安装 Skill

```bash
mkdir -p .claude/skills
cp -r skills/docgen .claude/skills/docgen
```

## 离线

文档与截图已编译进二进制；运行 `docgen serve`，点 Web 右上角「文档」即可浏览。
"""


def copy_docs(stage: Path, version: str, include_screens=True):
    for name in ("README.md", "AGENTS.md"):
        shutil.copy2(ROOT / name, stage / name)
    docs = stage / "docs"
    docs.mkdir(parents=True, exist_ok=True)
    for src in sorted((ROOT / "docs").rglob("*.md")):
        rel = src.relative_to(ROOT / "docs")
        dst = docs / rel
        dst.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(src, dst)
    if include_screens:
        shots = ROOT / "docs" / "screenshots"
        if shots.exists():
            shutil.copytree(shots, docs / "screenshots")
    for src in sorted((ROOT / "skills").rglob("*")):
        if src.is_dir():
            continue
        rel = src.relative_to(ROOT / "skills")
        dst = stage / "skills" / rel
        dst.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(src, dst)
    (stage / "AI-START.md").write_text(AI_START.format(version=version), encoding="utf-8")


def make_tar(stage: Path, out: Path):
    with tarfile.open(out, "w:gz") as tar:
        tar.add(stage, arcname=stage.name)


def make_zip(stage: Path, out: Path):
    with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as zf:
        for path in sorted(stage.rglob("*")):
            if path.is_file():
                arc = stage.name + "/" + str(path.relative_to(stage)).replace("\\", "/")
                zf.write(path, arc)


def make_ai_bundle(version: str, out: Path, tmp: Path):
    stage = tmp / f"docgen-{version}-ai-bundle"
    stage.mkdir(parents=True, exist_ok=True)
    shutil.copy2(ROOT / "README.md", stage / "README.md")
    shutil.copy2(ROOT / "AGENTS.md", stage / "AGENTS.md")
    (stage / "AI-START.md").write_text(AI_START.format(version=version), encoding="utf-8")
    docs = stage / "docs"
    docs.mkdir(parents=True)
    for name in ("ai-integration.md", "api.md", "web-ui.md", "design-spec.md", "unit-test-spec.md"):
        shutil.copy2(ROOT / "docs" / name, docs / name)
    for src in sorted((ROOT / "skills").rglob("*")):
        if src.is_dir():
            continue
        rel = src.relative_to(ROOT / "skills")
        dst = stage / "skills" / rel
        dst.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(src, dst)
    make_zip(stage, out)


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
    for p in (linux_bin, windows_bin):
        if not p.exists():
            print(f"missing {p}; run build first", file=sys.stderr)
            return 2

    with tempfile.TemporaryDirectory(prefix="docgen-pkg-") as td:
        tmp = Path(td)
        linux = tmp / f"docgen-{version}-linux-x64"
        linux.mkdir(parents=True)
        shutil.copy2(linux_bin, linux / "docgen")
        (linux / "docgen").chmod(0o755)
        copy_docs(linux, version)
        linux_tar = DIST / f"docgen-{version}-linux-x64.tar.gz"
        make_tar(linux, linux_tar)

        win = tmp / f"docgen-{version}-windows-x64"
        win.mkdir(parents=True)
        shutil.copy2(windows_bin, win / "docgen.exe")
        copy_docs(win, version)
        win_zip = DIST / f"docgen-{version}-windows-x64.zip"
        make_zip(win, win_zip)

        ai_zip = DIST / f"docgen-{version}-ai-bundle.zip"
        make_ai_bundle(version, ai_zip, tmp)

    assets = [linux_bin, windows_bin, linux_tar, win_zip, ai_zip]
    lines = [f"{sha256(p)}  {p.name}" for p in assets]
    (DIST / "SHA256SUMS.txt").write_text("\n".join(lines) + "\n", encoding="utf-8")
    for p in assets:
        print(f"{p} ({p.stat().st_size} bytes)")
    print(DIST / "SHA256SUMS.txt")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
