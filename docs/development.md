# 开发指南

## 环境

- **Go ≥ 1.24**（内核、CLI、服务、打包）
- **Node ≥ 20 + npm**（只用于构建 React 前端）
- 可选：LibreOffice（人工检查生成的 docx 版式）
- **不需要 Python / Bun / venv**

## 安装与启动

```bash
npm ci                 # 只装前端构建依赖
npm run build:web      # 生成 web/dist，go:embed 需要它
make build             # -> dist/docgen

./dist/docgen serve --port 8787
# 打开 http://127.0.0.1:8787
```

前端热更新（可选）：

```bash
# 终端 1
go run ./cmd/docgen serve --port 8787

# 终端 2（Vite 5173，代理 /api 到 8787）
npm run dev:web
```

## 常用命令

| 命令 | 作用 |
|---|---|
| `make build` | 构建 Web + 当前平台二进制 |
| `make release` | 构建 Linux/Windows 单文件 + SHA256SUMS |
| `make test` | `go test ./...` |
| `make vet` | `go vet ./...` |
| `npm run typecheck` | 前端 TS 检查 |
| `npm run build:web` | Vite 构建到 `web/dist` |
| `./dist/docgen` | 无参数：help |
| `./dist/docgen serve` | Web + API |

## 目录约定

```text
cmd/docgen/        只做 CLI/serve 分发
internal/*         领域逻辑；不 import React，不依赖 HTTP
web/src/           React；lib/ 放 API/类型，components/ 放组件
web/dist/          构建产物，提交到仓库供 go:embed
testdata/fixtures/ 已提交的 docx，测试直接用
docs/              需求、架构、API、开发、变更、release notes
```

新增字段类型时，改：

1. `internal/placeholder/types.go`（类型、别名、控件）
2. `internal/docx/render.go` / `richtext.go`（值渲染）
3. `web/src/components/FormPage.tsx`（表单控件）
4. `internal/schema/schema.go`（JSON Schema）
5. `test/` 或 `internal/**/*_test.go`

## CLI 契约

```bash
docgen lint <file.docx> --json
docgen schema --template <file.docx> --json
docgen render --template <file.docx> --values values.json|- --out out.docx --json
docgen render --template a.docx --template b.docx --values values.json --out batch.zip --json
docgen render ... --dry-run
docgen serve [--port 8787]
docgen version|help --json
```

- stdout 只输出 JSON；日志 stderr；
- 错误也输出 JSON `{ ok:false, code, message, details }`；
- 退出码：0 成功 / 2 参数 / 3 校验 / 4 解析 / 5 IO；
- 不弹交互、不自动开浏览器。

## 测试

```bash
go test ./...
go vet ./...
npm run typecheck
npm run build:web
```

覆盖：

- 占位符语法、拼写纠正、空占位符
- 跨 run、表格路径、页眉页脚
- 回填：字符串/日期/段落/富文本（颜色、列表）
- 多模板合并、类型提升、冲突检测

人工检查：

```bash
./dist/docgen render --template testdata/fixtures/basic.docx \
  --values /tmp/values.json --out /tmp/filled.docx
soffice --headless --convert-to pdf --outdir /tmp/check /tmp/filled.docx
pdftotext /tmp/check/filled.pdf - | head -40
```

重点：值位置、原字体/标题/表格/页眉、富文本加粗/列表、Word 打开不报损坏。

## 发布

```bash
make release
```

产物：

```text
dist/docgen-<version>-linux-x64
dist/docgen-<version>-windows-x64.exe
dist/SHA256SUMS.txt
```

- 版本号在 `internal/version/version.go`，`Makefile` 自动读取；
- Windows 为交叉编译，需在 Windows 实机冒烟；
- 前端有改动时先 `npm run build:web`，并把 `web/dist` 一起提交。

## 常见问题

**端口被占用**：`docgen serve --port 8788`。

**刷新后模板没了**：服务是内存存储，重启即清空；持久化在 M7。

**Web 修改没生效**：`go:embed` 在编译时打包，改完前端要 `npm run build:web` 并重新 `make build`。

**Linux 解压 zip 文件名乱码**：Go 写入 UTF-8 标志位（`0x808`），Windows/7-Zip/Python 正常；旧版 Info-ZIP 可能按本地编码显示，内容不受影响。

**Windows 双击没反应**：无参数默认打印 help（对 AI 安全），请用 `docgen.exe serve` 或创建快捷方式并附加 `serve`。
