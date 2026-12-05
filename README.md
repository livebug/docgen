# docgen

本地优先的 Word 模板填充工具：上传带 `{{字段名}}` / `{{字段名：类型}}` 占位符的 `.docx`，自动解析字段、生成表单，填写后回填并下载；同一套 TS 内核提供 **Web / HTTP API / CLI** 三种入口。

> 当前状态（2026-12-05）：**可用的 MVP**
>
> - ✅ 占位符解析、字段聚合、同名去重、跨 run 识别
> - ✅ 回填：字符串 / 日期 / 数字 / 段落 / 富文本（加粗、斜体、下划线、颜色、列表、链接）
> - ✅ React + TypeScript Web：上传、模板库、书签 Tab / 单页长表单、富文本编辑、生成下载
> - ✅ 多模板：勾选 2 个及以上，同名字段合并、一次填写、批量 zip 下载
> - ✅ REST API：上传模板、模板列表、schema 合并、单/批量渲染下载
> - ✅ CLI：`lint` / `inspect` / `types` / `render`
> - ✅ 离线单文件：Bun 编译，内嵌 Web + API，目标机无需 Bun/Node/Python
> - ⏳ 表格 / 图片字段渲染、OpenAPI、MCP

![模板库](docs/screenshots/10-react-templates.png)

![书签 Tab 表单](docs/screenshots/11-react-form.png)

![勾选多个模板一起填写](docs/screenshots/14-batch-select.png)

![批量填写：同名字段只填一次](docs/screenshots/15-batch-form.png)

![生成的 Word（LibreOffice 打开验证）](docs/screenshots/13-render-result.png)

## 技术栈

- **TypeScript 全栈**：Bun + React 19 + Vite
- core 无框架依赖：`fflate`（zip）+ `@xmldom/xmldom`（保留命名空间的 XML DOM）+ `node-html-parser`（富文本）
- 前端复用同一份字段模型，表单值直接提交给本地 API
- 离线分发：`bun build --compile` 单文件（Linux ~105 MB、Windows ~111 MB），内嵌 Bun 运行时与 Web，目标机零安装

### 关于富文本：为什么不用 altChunk

试过把富文本存成 HTML 部件、用 OOXML `w:altChunk` 让 Word 自己转换：

- Word 支持，但 **LibreOffice 25.2 转 PDF 时整段内容消失**（实测），WPS 大概率也不认；
- 只能放块级位置，行内占位符会被打断；
- 未来 AI/服务端用 LibreOffice 转 PDF 或抽文本时，内容不可见。

因此采用**受控子集的原生 HTML → OOXML 转换**：段落、加粗/斜体/下划线/删除线、颜色、列表、链接（视觉）、图片字段后续单独做。这样 Word / WPS / LibreOffice 都能正确显示。

## 快速开始

```bash
# 1. 安装依赖（需要 Bun 1.4+）
bun install

# 2. 启动本地 API（127.0.0.1:8787）
bun run dev:api

# 3. 另开终端，启动 Web（127.0.0.1:5173，已代理 /api）
bun run dev:web
```

打开 <http://127.0.0.1:5173>，拖入 `testdata/fixtures/basic.docx` 即可看到表单。

## 离线内网使用

Release 提供单文件可执行程序，**目标机不需要 Bun / Node / Python**，也不需要 `web/dist`：

| 平台 | 文件 | 启动 |
|---|---|---|
| Windows x64 | `docgen-0.2.1-windows-x64.exe` | 双击 |
| Linux x64 | `docgen-0.2.1-linux-x64` | `chmod +x && ./...` |

打开 <http://127.0.0.1:8787> 即 Web 界面；API 同端口。换端口用 `PORT=9000 ./docgen-...`。

自行构建：

```bash
bun run build:release
# dist/docgen-<version>-linux-x64
# dist/docgen-<version>-windows-x64.exe
# dist/SHA256SUMS.txt
```

> 生产构建：`bun run build:web` 会把 Vite 产物内联成单 HTML；`bun run build:release` 生成离线单文件。

## CLI

```bash
# 检查模板：字段、类型、警告
bun run cli lint testdata/fixtures/basic.docx

# 机器可读
bun run cli lint --json testdata/fixtures/basic.docx

# 查看字段锚点
bun run cli inspect testdata/fixtures/advanced.docx

# 类型词表
bun run cli types --json

# 渲染
bun run cli render \
  --template testdata/fixtures/basic.docx \
  --values /tmp/values.json \
  --out /tmp/filled.docx
```

`values.json` 示例：

```json
{
  "任务单号": "TASK-2026-001",
  "日期": "2026-12-05",
  "创建人": "张三",
  "背景": "<p>为提升交付效率，<b>启动</b>本工具建设。</p><ul><li>模板自动解析</li></ul>",
  "摘要": "第一段。\n第二段。"
}
```

## API

```bash
# 上传模板
curl -X POST http://127.0.0.1:8787/api/templates \
  -F "files=@testdata/fixtures/basic.docx"

# 模板列表
curl http://127.0.0.1:8787/api/templates

# 合并多个模板的字段模型（同名字段去重 + 类型冲突检测）
curl -X POST http://127.0.0.1:8787/api/schemas/merge \
  -H 'Content-Type: application/json' \
  -d '{"templateIds":["<id1>","<id2>"]}'

# 渲染（templateId 来自上传响应）
curl -X POST http://127.0.0.1:8787/api/renders \
  -H 'Content-Type: application/json' \
  -d '{"templateId":"<id>","values":{"任务单号":"T1","日期":"2026-12-05","创建人":"张三","背景":"<p>富文本</p>","摘要":"摘要"}}' \
  -o filled.docx

# 批量：传 templateIds，返回 zip（每个模板一份填充后的 docx）
curl -X POST http://127.0.0.1:8787/api/renders \
  -H 'Content-Type: application/json' \
  -d '{"templateIds":["<id1>","<id2>"],"values":{"任务单号":"T1","日期":"2026-12-05","创建人":"张三","背景":"<p>富文本</p>","摘要":"摘要"}}' \
  -o batch.zip
```

同名字段按归一化名称合并（中英文、空格、大小写）；类型不兼容时返回 `422 SCHEMA_CONFLICT` 并列出各模板的类型。

## 测试

```bash
bun test          # 29 个用例：占位符、扫描、回填、页眉页脚、富文本、多模板合并
bun run typecheck
```

浏览器端到端（Puppeteer）已验证单模板与多模板两条链路；生成的 docx 用 LibreOffice 转 PDF 检查过版式。

## 文档

- [需求与设计](docs/requirements.md)
- [架构说明](docs/architecture.md)
- [HTTP API](docs/api.md)
- [开发指南](docs/development.md)
- [变更记录](docs/CHANGELOG.md)
- 测试 docx 说明：[testdata/fixtures/README.md](testdata/fixtures/README.md)

## 目录

```text
src/
  core/                 纯领域逻辑（不依赖 React/Web）
    placeholder.ts      占位符语法、类型词表、拼写纠正
    merge.ts            多模板字段合并与冲突检测
    docx/zip.ts         docx 解包/打包
    docx/xml.ts         保留命名空间前缀的 XML DOM
    docx/text.ts        段落文本与 run 区间
    docx/scan.ts        正文/表格/页眉页脚扫描、字段聚合
    docx/richtext.ts    HTML 子集 → OOXML
    docx/render.ts      回填引擎
  generated/            内联后的 Web 单文件（build:web 生成）
  server.ts             REST API + 内嵌 Web（Bun.serve）
  cli.ts                CLI
scripts/                build-web.ts / build-release.ts
web/src/
  components/           TemplatesPage / FormPage / RichText / icons
  lib/                  API 客户端与前端类型
  App.tsx               全局状态与路由
test/                   Bun 测试
testdata/fixtures/      已提交的 docx 样例（无 Python 依赖）
docs/                   需求、架构、API、开发指南、截图
```

> 仓库不需要 Python / venv：早期用于生成 fixture 的 Python 环境已移除，`.docx` 直接提交。

## 路线

- M4：Tab 分组自定义（拖拽/改名/合并）
- M5 ✅：多文档勾选、同名字段复用、批量 zip（已实现）
- M6：表格 / 图片字段、真正的 Word 编号列表
- M7：OpenAPI、JSON Schema、capabilities、幂等、MCP
- M8 ✅：Bun 单文件打包、Web/API 内嵌、离线分发（安全加固后续）
