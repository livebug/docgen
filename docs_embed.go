package docgen

import "embed"

// Docs 是编译进二进制的项目文档与截图；保证完全离线可浏览。
//
//go:embed README.md AGENTS.md 使用说明.md 离线开发说明.md docs/*.md docs/cases/*.md docs/releases/*.md docs/screenshots/*.png skills/README.md skills/docgen/SKILL.md skills/docgen/references/*.md
var Docs embed.FS
