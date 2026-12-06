# AGENTS.md

本仓库是 docgen：本地 Word 模板填充工具（Go 单二进制 + 原生 Web）。

## 给 Coding Agent

- 构建：`make build`（输出 `dist/docgen`）
- 测试：`go test ./...`
- 静态检查：`go vet ./...`
- 前端无构建步骤，`web/*` 直接 `go:embed`
- 版本号：`internal/version/version.go`
- 文档：`docs/`

## 使用 docgen 处理 Word

优先使用 CLI，不要启动服务：

```bash
docgen lint template.docx --json
docgen schema --template template.docx
docgen render --template template.docx --values values.json --out filled.docx --json
```

必须检查 JSON 的 `placeholdersLeft == 0`。

只拿到二进制时：`docgen ai --skill`；Release 的 AI bundle 已内置 skills。  
完整技能见 `skills/docgen/SKILL.md`，AI 接入说明见 `docs/ai-integration.md`，接口见 `docs/api.md`。

## 约束

- 不要覆盖用户原模板；输出到新文件。
- 不要执行模板中的脚本。
- 不要编造必填业务值。
- 不引入 Node/Bun/Python 作为运行时。
- 保持单文件、离线、CLI-first。
