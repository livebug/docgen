# 开发指南

## 环境

- **Go ≥ 1.24**
- 可选：LibreOffice（人工检查 docx 版式）
- **不需要 Node / npm / Bun / Python**

Web 是原生 HTML/CSS/JS，`go:embed` 内嵌，没有前端构建步骤。

## 构建与运行

```bash
make build          # -> dist/docgen
./dist/docgen       # TTY：启动 Web；非 TTY：help
./dist/docgen serve # 显式启动 Web + API
```

打开 <http://127.0.0.1:8787>。

数据目录默认 `./data`：

```bash
./dist/docgen serve --port 8787 --data-dir /var/lib/docgen
# 局域网 + token
./dist/docgen serve --host 0.0.0.0 --token secret
# 或
DOCGEN_DATA_DIR=/var/lib/docgen DOCGEN_TOKEN=secret ./dist/docgen serve
```

## 常用命令

| 命令 | 作用 |
|---|---|
| `make build` | 当前平台二进制 |
| `make release` | Linux/Windows + 平台包 + 使用说明 + SHA256SUMS |
| `make test` | `go test ./...` |
| `make vet` | `go vet ./...` |
| `make run` | `go run ./cmd/docgen serve` |
| `go test ./... -v` | 详细测试 |
| `./dist/docgen lint ...` | CLI |

## TTY 规则

- `docgen` 无参数：
  - stdout 是终端 → 启动 Web（人双击/终端直接用）；
  - 非终端 → 打印 help（AI/脚本裸调不挂起）。
- `docgen serve` 永远启动服务；
- `docgen help` 永远打印帮助。

实现：`os.Stdout.Stat()` + `os.ModeCharDevice`。

## 目录

```text
cmd/docgen/          入口：TTY / serve / CLI
internal/
  placeholder/       占位符、类型词表
  ooxml/             zip、XML DOM
  docx/              扫描、HTML 解析、富文本、回填
  merge/             多模板合并
  schema/            values JSON Schema
  store/             index.json + files
  server/            API + 内嵌 Web
  cli/               命令
  format/            格式化
web/                 index.html / app.js / styles.css
testdata/fixtures/   已提交 docx（basic/advanced/table）
docs/                文档
```

修改 Web 直接改 `web/*`，重新 `make build` 即可（embed 在编译时打包）。

## 测试

```bash
go test ./...
go vet ./...
```

覆盖：

- 占位符语法、类型判定、拼写纠正、空占位符
- 跨 run、表格路径、页眉页脚
- 回填：字符串/日期/段落/富文本（颜色、列表）
- 表格生成、图片嵌入（media/rels/content-types）、原生编号
- 富文本超链接（w:hyperlink + External 关系）
- 多模板合并、类型提升、冲突
- JSON 持久化：写入、重载、删除

人工检查 docx：

```bash
./dist/docgen render --template testdata/fixtures/basic.docx \
  --values /tmp/values.json --out /tmp/filled.docx
soffice --headless --convert-to pdf --outdir /tmp/check /tmp/filled.docx
pdftotext /tmp/check/filled.pdf - | head -40
```

## CLI 契约

```bash
docgen lint <file.docx> --json
docgen schema --template <file.docx>
docgen render --template <file.docx> --values <json|-> --out <docx|zip> [--json] [--dry-run]
docgen render --template a.docx --template b.docx --values values.json --out batch.zip
docgen serve [--port 8787] [--data-dir data]
```

- stdout 只输出 JSON，日志 stderr；
- 错误 JSON `{ok:false,code,message,details}`；
- 退出码 0/2/3/4/5。

## 发布

```bash
make release
```

```text
dist/docgen-<version>-linux-x64
dist/docgen-<version>-windows-x64.exe
dist/docgen-<version>-linux-x64.tar.gz   # 二进制 + 使用说明.md
dist/docgen-<version>-windows-x64.zip    # 二进制 + 使用说明.md
dist/使用说明.md
dist/SHA256SUMS.txt
```

- 版本在 `internal/version/version.go`；
- Makefile 自动读取；
- Windows 交叉编译，需在 Windows 实机冒烟；
- Web 改动会直接进二进制，无需额外构建。

## 常见问题

**端口占用**：`docgen serve --port 8788`。

**局域网访问**：`serve --host 0.0.0.0 --token secret`；Web 打开 `http://host:8787/?token=secret`，API 加 `Authorization: Bearer secret`。

**双击没反应**：无参数在 Windows 控制台应判为 TTY 并启动 Web；如被重定向（如服务方式）则打印 help，显式用 `serve`。

**模板没保存**：确认 `--data-dir` 可写；看 `data/index.json` 与 `data/files/`。

**Web 改动没生效**：重新 `make build`，`go:embed` 是编译期打包。

**zip 文件名乱码**：Go 写入 UTF-8 标志位；Windows/7-Zip 正常，旧版 Info-ZIP 可能按本地编码显示。

**换机器迁移**：拷贝整个 `data/` 目录即可。
