# docgen

本地优先的 Word 模板填充工具：上传/指定带 `{{字段名}}` / `{{字段名：类型}}` 占位符的 `.docx`，自动解析字段、生成表单，填写后无损回填。

**CLI-first**：AI/脚本用 CLI + JSON；人用 Web；系统集成用 HTTP API。  
**Go 内核 + React 前端**：一个 6.8 MB 的单文件，内嵌运行时、Web 和 API，目标机不需要 Go / Node / Bun / Python。

## 状态（v0.3.0）

- ✅ 占位符解析：中文、无前缀、跨 run、表格路径、页眉页脚、同名去重、拼写纠正
- ✅ 回填：字符串 / 日期 / 数字 / 多行段落 / 富文本（粗、斜、下划线、删除线、颜色、列表、链接）
- ✅ 多模板：同名字段合并、一次填写、批量 zip
- ✅ CLI：`lint` / `inspect` / `schema` / `render` / `serve` / `version`
- ✅ REST：上传、列表、schema 合并、单/批量渲染
- ✅ 单文件离线分发：Linux 6.8 MB / Windows 6.9 MB，内嵌 Web + API
- ⏳ 表格/图片字段、持久化、OpenAPI（M6/M7）

![模板库](docs/screenshots/10-react-templates.png)

![书签 Tab 表单](docs/screenshots/11-react-form.png)

![批量填写](docs/screenshots/15-batch-form.png)

![生成的 Word（LibreOffice 验证）](docs/screenshots/13-render-result.png)

## 为什么用 Go

同一台机器实测（完整应用）：

| | TS + Bun 单文件 | Go 单文件 |
|---|---|---|
| 体积 | 105–111 MB | **6.8–6.9 MB** |
| CLI 启动 | 66–83 ms | **约 2–5 ms** |
| CLI 峰值内存 | 47–77 MB | **约 11 MB** |
| 服务常驻 | 49–79 MB | **约 16 MB** |

Bun 编译只能解决“目标机没 Bun”，解决不了体积和内存；Go 方案更适合内网/AI 高频调用。

## 快速开始（源码）

构建只需要 Go 1.24+ 和 Node 20+（Node 只用于构建前端，运行不需要）：

```bash
npm ci
npm run build:web
make build          # -> dist/docgen

./dist/docgen            # 打印 help
./dist/docgen serve      # Web + API: http://127.0.0.1:8787
```

Windows：

```powershell
.\dist\docgen.exe            # help
.\dist\docgen.exe serve      # Web + API
```

> 无参数默认打印 help（对 AI 更安全），`serve` 才启动服务。

## CLI（AI 主入口）

```bash
# 1. 看字段
docgen lint template.docx --json

# 2. 拿 values 的 JSON Schema
docgen schema --template template.docx --json

# 3. 渲染（values 从文件或 stdin）
docgen render --template template.docx \
              --values values.json --out filled.docx --json

# 批量：--template 可重复，输出 zip
docgen render --template a.docx --template b.docx \
              --values values.json --out batch.zip --json

# 只校验 / 从 stdin 读
docgen render --template a.docx --values - --dry-run
```

约定：

- stdout 只输出 JSON；日志走 stderr；
- 错误也是 JSON：`{ ok:false, code, message, details }`；
- 退出码：`0` 成功、`2` 参数、`3` 校验/冲突、`4` 解析、`5` IO；
- 只吃文件路径，不依赖模板库/数据库。

## Web

```bash
docgen serve --port 8787
```

打开 <http://127.0.0.1:8787>。支持：

- 拖拽上传多个 `.docx`；
- 书签 Tab / 单页长表单切换；
- 富文本工具栏；
- 勾选多个模板 → 同名字段合并 → 一次填写 → zip 下载。

## API

```bash
# 上传
curl -X POST http://127.0.0.1:8787/api/templates -F "files=@template.docx"

# 合并 schema
curl -X POST http://127.0.0.1:8787/api/schemas/merge \
  -H 'Content-Type: application/json' \
  -d '{"templateIds":["<id1>","<id2>"]}'

# 渲染（单模板返回 docx；多模板返回 zip）
curl -X POST http://127.0.0.1:8787/api/renders \
  -H 'Content-Type: application/json' \
  -d '{"templateIds":["<id1>","<id2>"],"values":{...}}' \
  -o out.zip
```

完整契约见 [docs/api.md](docs/api.md)。

## 离线发行

`make release` 产出：

```text
dist/docgen-0.3.0-linux-x64
dist/docgen-0.3.0-windows-x64.exe
dist/SHA256SUMS.txt
```

目标机直接运行，无需安装任何运行时：

```bash
chmod +x docgen-0.3.0-linux-x64
./docgen-0.3.0-linux-x64 serve
```

## 测试

```bash
go test ./...        # 解析、回填、富文本、合并、页眉页脚
go vet ./...
npm run typecheck    # Web
npm run build:web
```

测试 docx 在 `testdata/fixtures/`，已提交，不需要 Python。

## 目录

```text
cmd/docgen/             入口：CLI / serve 分发
internal/
  placeholder/          占位符语法、类型词表
  ooxml/                docx 解包、XML DOM、重新打包
  docx/                 扫描、段落/run、富文本、回填
  merge/                多模板字段合并
  schema/               values JSON Schema
  cli/                  命令实现
  server/               HTTP API + 内嵌 Web
  format/               日期/数字等格式化
  version/              版本号
web/                    React + TS + Vite（构建产物 web/dist 提交）
testdata/fixtures/      测试 docx
docs/                   需求、架构、API、开发、变更
```

## 文档

- [需求与设计](docs/requirements.md)
- [架构说明](docs/architecture.md)
- [HTTP API](docs/api.md)
- [开发指南](docs/development.md)
- [变更记录](docs/CHANGELOG.md)

## 路线

- M6：表格 / 图片字段、真正的 Word 编号列表
- M7：OpenAPI、capabilities、持久化、鉴权
- M8 ✅：单文件打包、Web/API 内嵌、离线分发
