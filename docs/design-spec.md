# docgen 开发设计说明书

> PDF 版：[`design-spec.pdf`](design-spec.pdf)

- 文档版本：1.0
- 对应产品版本：v1.6.0
- 日期：2026-12-05
- 状态：已实现
- 读者：开发、测试、运维、AI 集成方

---

## 1. 引言

### 1.1 编写目的

说明 docgen 的总体架构、模块职责、数据结构、关键流程、接口与部署方式，作为开发、测试、维护和二次开发的依据。

### 1.2 项目范围

docgen 是本地优先的 Word 模板填充工具：

- 输入：带 `{{字段名}}` / `{{字段名：类型}}` 占位符的 `.docx`；
- 处理：解析字段、生成表单 schema、把 values 原位写回；
- 输出：保持原格式的 `.docx`；多模板时打包 `.zip`；
- 入口：Web、CLI、HTTP API；
- 分发：单个 Go 二进制，内嵌 Web，目标机无运行时依赖。

### 1.3 术语

| 术语 | 说明 |
|---|---|
| 占位符 | `{{字段名}}` 或 `{{字段名：类型}}` |
| 字段 | 同名占位符聚合后的逻辑字段 |
| 锚点 | 一处占位符在文档中的位置 |
| 表格字段 | `type=table`，value 为 `{columns, rows}` |
| 富文本 | 受控 HTML 子集，转换成 OOXML run |
| 关系 | OOXML `.rels` 中的 Relationship |
| TTY | 交互式终端 |

### 1.4 参考文档

- [需求说明](requirements.md)
- [架构简版](architecture.md)
- [HTTP API](api.md)
- [开发指南](development.md)
- [表格变量案例](cases/table-vars-case.md)
- [单元测试说明书](unit-test-spec.md)

---

## 2. 总体设计

### 2.1 系统上下文

```text
┌──────────┐      ┌──────────────┐      ┌───────────────┐
│ 浏览器   │─────▶│ docgen 单文件 │─────▶│ 本地 docx 文件 │
└──────────┘ HTTP └──────┬───────┘      └───────────────┘
                          │
┌──────────┐   CLI/JSON   │
│ AI Agent │─────────────▶│
└──────────┘              │
┌──────────┐   REST       │
│ 业务系统 │─────────────▶│
└──────────┘              │
                          ▼
                    data/index.json + files
```

### 2.2 部署形态

| 形态 | 启动方式 | 说明 |
|---|---|---|
| Web + API | `docgen serve` 或 TTY 下直接 `docgen` | 默认 `127.0.0.1:8787` |
| CLI | `docgen lint/schema/render` | 文件路径输入，stdout JSON |
| 局域网 | `docgen serve --host 0.0.0.0 --token ...` | 需 Bearer token |
| 单文件 | 直接运行发行二进制 | 无 Go/Node/Python/Bun |

### 2.3 技术选型

| 层 | 选型 | 原因 |
|---|---|---|
| 语言 | Go 1.20+ | 单文件、启动快、内存小、跨平台交叉编译 |
| HTTP | `net/http` | 标准库，零外部依赖 |
| 压缩 | `archive/zip` | docx 本质是 zip |
| XML | 自研轻量 DOM（`RawToken`） | 保留 `w:` 前缀，避免命名空间被重写 |
| 富文本 | 自研 HTML 子集解析 | 只支持需要的标签，离线可构建 |
| 前端 | 原生 HTML/CSS/JS | 无 Node/npm、无构建步骤，`go:embed` 内嵌 |
| 持久化 | JSON 索引 + 文件 | 单机单用户足够，零依赖 |
| 图片 | 标准库 `image` | PNG/JPEG/GIF 尺寸识别 |

---

## 3. 模块设计

### 3.1 目录与职责

```text
cmd/docgen/             入口：TTY 检测、serve、CLI 分发
internal/placeholder/   占位符语法、类型词表、拼写纠正
internal/ooxml/         zip、XML DOM、media/rels/content-types
internal/docx/          扫描、段落/run、HTML、富文本、回填、表格/图片/编号
internal/merge/         多模板字段合并
internal/schema/        values JSON Schema
internal/store/         JSON 索引 + 文件持久化
internal/server/        HTTP API、OpenAPI、鉴权、内嵌 Web
internal/cli/           lint/inspect/schema/render/version
internal/format/        日期/数字/布尔格式化
internal/version/       版本号
web/                    index.html / app.js / styles.css
testdata/fixtures/      basic/advanced/table/table-vars
```

依赖方向：

```text
cmd ─▶ cli/server ─▶ docx/merge/schema ─▶ ooxml/placeholder
store ─▶ docx
web  ─▶ /api（不直接依赖 Go 包）
```

### 3.2 占位符模块

- 正则粗提取：`\{\{([^{}\n]+?)\}\}`；
- 类型判定：取最后一个冒号，右侧命中类型词表才算类型；
- 类型别名：`字符串/文本/text`、`富文本/复杂段落`、`日期/date` 等；
- 拼写纠正：编辑距离 1，例如 `字符传` → `字符串`，产生 `TYPE_TYPO` 警告；
- 空占位符/空字段名：产生 `EMPTY_PLACEHOLDER` / `EMPTY_NAME` 警告；
- key 归一化：去首尾空格、折叠空白、大小写不敏感；中文内部空格保留。

### 3.3 OOXML 模块

- `Package`：zip 包读取、部件读取/替换/新增、重新打包；
- `Node`：保留前缀的 XML DOM；`Parse`/`Encode` 往返不丢 `w:` 前缀；
- `TextParts`：正文 + 页眉/页脚 + 脚注/尾注；
- `media.go`：
  - `AddMedia`：写入 `word/media/imageN.ext`，补 `[Content_Types].xml`；
  - `AddRelationship` / `AddHyperlinkRelationship`：在部件 `.rels` 中新增关系；
  - `EnsureOverride`：补 Content-Type Override。

### 3.4 文档扫描模块

- `collectParagraphs` 递归遍历 `w:p`、`w:tbl → w:tr → w:tc`；
- 记录 `paraInfo{Node, Parent, TablePath, Heading, Table, TableParent}`；
- `paragraphText` 拼接 `w:t` / `w:tab` / `w:br`，并记录每个 `w:t` 的字符区间；
- `placeholder.Find` 匹配后生成 `Occurrence`：
  - `Part`、`Paragraph`、`TablePath`、`Heading`、`Start/End`、`Raw/Context`；
- 同名 key 聚合为一个 `Field`，多处锚点共享值；
- 文本框 `w:txbxContent` 暂不扫描。

### 3.5 回填模块

- `RenderBytes`：打开包 → 逐部件逐段落扫描 → 替换 → 重新打包；
- 每替换一个占位符后重新扫描，避免偏移失效；
- 行内替换：
  - 取占位符覆盖的 `w:t` 区间；
  - 重建 `prefix run + value run(s) + suffix run`；
  - 克隆 `w:rPr` 保留字体/字号/加粗；
- 块级替换：
  - 富文本：整段替换为多个 `w:p`，继承 `pPr` 与首个 run 的 `rPr`；
  - 列表：生成原生编号 `w:numPr`（必要时创建 `numbering.xml`）；
  - 表格：生成 `<w:tbl>`，继承原 `tblPr`；
  - 图片：生成 `w:drawing/wp:inline` + media + rel；
- 多行文本：`<w:br/>`；
- 未提供的变量：保留占位符，CLI 输出 `placeholdersLeft`。

### 3.6 富文本模块

支持标签：

```text
p, div, h1-h6, ul, ol, li, br,
b/strong, i/em, u, s/strike/del,
a, span, font
```

- 段落 → `w:p`；
- 标题 → 加粗 + 字号（`h2` 28 half-points）；
- 颜色 → `w:color`；`background-color` 不当成文字颜色；
- 列表 → `w:numPr`；
- 链接 → `w:hyperlink`：
  - 外部 URL：`r:id` + `TargetMode="External"`；
  - `#anchor`：`w:anchor`；
  - 允许 http/https/mailto/tel；
- 未识别标签递归处理子节点。

### 3.7 表格字段

- value：

```json
{"columns":["项目","金额"],"rows":[["A","100"],["B","200"]]}
```

- 块级占位符：
  - 若在表格单元格内：替换最近的整张表格；
  - 否则：替换当前段落为 `<w:tbl>`；
- 表头行：`w:tblHeader` + 底纹 + 加粗；
- 列宽：9000 twips 均分；继承原 `tblPr`；
- 单元格文本支持 `\n` → `w:br`；
- 空 rows/columns：删除占位符。

### 3.8 图片字段

- value：data URL / Base64 / 对象 `{data,mime,width,height}`；
- 解码尺寸：`image.DecodeConfig`；
- 支持 PNG/JPEG/GIF，≤ 20 MB；
- 宽度默认 240 px，等比缩放；EMU = px × 9525；
- 写入 `word/media`、`.rels`、`[Content_Types].xml`；
- 生成 `w:drawing/wp:inline`；
- 块级占位符替换为图片段落；单元格内也可用。

### 3.9 多模板合并

- 输入：多个 `ScanResult`；
- 同名字段：
  - 合并锚点，保留 templateId/templateName；
  - `required` 取或；
  - 类型合并规则：
    - 相同 → 不变；
    - `string` → 具体类型；
    - `paragraph ↔ richtext` → `richtext`；
    - `heading` 可与段落/富文本合并；
    - 其他不兼容 → conflict；
- 冲突时 CLI/API 返回校验错误，Web 弹窗列出各模板类型。

### 3.10 持久化

```text
data/
  index.json        模板元数据 + 解析结果
  files/<id>.docx   原文件
```

- 启动加载索引，跳过缺失文件；
- 新增：写文件 → 更新索引（临时文件 + rename）；
- 删除：删文件 + 更新索引；
- 并发：`sync.RWMutex`；
- CLI 不使用存储，按路径读取。

### 3.11 CLI

命令：

```text
docgen                          TTY → Web；非 TTY → help
docgen serve [--port] [--host] [--token]
docgen lint <files> [--json] [--strict]
docgen inspect <file>
docgen schema --template <file>
docgen render --template ... --values ... --out ...
docgen version [--json]
docgen help
```

- stdout 只输出 JSON；
- 错误 JSON：`{ok:false,code,message,details}`；
- 退出码：0/2/3/4/5；
- `lint` 参数可在文件前后（已修复）。

### 3.12 HTTP / OpenAPI / 鉴权

- `net/http` + `ServeMux` 风格路由；
- API：
  - `GET /api/health`
  - `GET/POST /api/templates`
  - `GET/DELETE /api/templates/{id}`
  - `POST /api/schemas/merge`
  - `POST /api/renders`
  - `GET /api/openapi.json`
- 静态 Web：`go:embed` 的 `index.html/app.js/styles.css`；
- token：`--token` / `DOCGEN_TOKEN`；
  - `/api/health`、`/api/openapi.json` 开放；
  - 其余 `/api/*` 要求 `Authorization: Bearer`；
  - Web 用 `?token=` 写入 localStorage；
- CORS 允许 `Content-Type, Authorization`。

### 3.13 Web 前端（单页工作台）

- 布局：左侧 332px 侧栏 + 右侧主区，`display:grid`；
- 左栏：模板列表、上传/拖拽、搜索、多选、全选、批量入口、删除；
- 右栏：当前模板表单；点击模板只更新右栏，不跳转、不使用 hash 路由；
- 勾选 2+ 模板：右侧自动变为合并填写；
- 表单：书签 Tab、单页长表单、进度、校验；
- 字段控件：文本、日期、数字、段落、富文本、列表、表格、图片、布尔；
- 分组设置：改名、上/下移、移动字段；localStorage 按模板记忆；
- 富文本：contenteditable + 工具栏；
- 文档层：Appbar「文档」、左目录/右 Markdown、源码切换、离线；
- 请求：`fetch`，token 自动加头；
- 下载：Blob + `<a download>`；
- Appbar：AI 接入/接口弹窗，命令复制，OpenAPI/文档链接；
- 空状态：上传/AI/接口快捷卡片；
- 移动端 <860px：侧栏折叠到顶部。

---

## 4. 数据设计

### 4.1 字段模型

```go
type Field struct {
    Key, Label string
    Type Type
    TypeName, Control string
    Required bool
    Occurrences []Occurrence
}
type Occurrence struct {
    Part string; Paragraph int; TablePath []int
    Heading string; Start, End int; Raw, Context string
}
```

### 4.2 values

| 类型 | JSON |
|---|---|
| 字符串/段落/富文本 | string |
| 数字 | number |
| 日期 | `"YYYY-MM-DD"` |
| 布尔 | boolean |
| 列表/多选 | string[] |
| 表格 | `{columns:string[],rows:string[][]}` |
| 图片 | `{data:string,mime?:string,width?:number,height?:number}` |

### 4.3 index.json

```json
{
  "templates": [
    {
      "id": "b828cce1829494c4",
      "name": "立项申请.docx",
      "file": "b828cce1829494c4.docx",
      "sha256": "...",
      "createdAt": "2026-12-05T10:00:00Z",
      "scan": { "fields": [], "warnings": [], "placeholders": 5 }
    }
  ]
}
```

### 4.4 关系与媒体

- 图片关系：`.../image`，Target `media/imageN.ext`；
- 超链接：`.../hyperlink`，TargetMode `External`；
- 编号：`.../numbering`；
- Content Types：图片 Default、numbering Override。

---

## 5. 关键流程

### 5.1 解析

```text
docx bytes → Open → TextParts → XML DOM → collectParagraphs
→ paragraphText → placeholder.Find → Field/Occurrence → warnings
```

### 5.2 回填

```text
values → 归一化 key → 逐部件/段落重扫
→ 匹配 → 行内/块级替换 → 重新扫描
→ Encode → zip repack → Analyze（CLI 统计残留）
```

### 5.3 多模板

```text
上传/选择 N 个模板 → merge → fields/conflicts
→ 合并表单 → 一次 values → 每个模板 RenderBytes
→ 单模板 docx / 多模板 zip
```

### 5.4 持久化

```text
POST /api/templates → 解析 → 写 files/ + 更新 index.json
GET /api/templates → index 内存列表
DELETE → 删文件 + 更新索引
```

---

## 6. 接口设计

### 6.1 CLI 契约

```bash
docgen lint template.docx --json
docgen schema --template template.docx
docgen render --template template.docx --values values.json --out filled.docx --json
docgen render --template a.docx --template b.docx --values values.json --out batch.zip
docgen render --template a.docx --values - --dry-run
```

### 6.2 HTTP 契约

详见 [api.md](api.md)。错误码：

| HTTP | code |
|---|---|
| 400 | NO_FILE / NO_TEMPLATE / BAD_REQUEST |
| 401 | UNAUTHORIZED |
| 404 | TEMPLATE_NOT_FOUND |
| 413 | FILE_TOO_LARGE / TOO_MANY_FILES / TOO_MANY_TEMPLATES |
| 422 | UNSUPPORTED_TYPE / PARSE_ERROR / SCHEMA_CONFLICT / VALIDATION_ERROR |
| 500 | RENDER_ERROR / ZIP_ERROR / STORE_ERROR |

### 6.3 OpenAPI

`GET /api/openapi.json` 返回 OpenAPI 3.1，包含上传、合并、渲染、错误结构、Bearer 安全方案。

---

## 7. 非功能设计

| 维度 | 设计 |
|---|---|
| 体积 | Linux ~8.5 MB / Windows ~8.7 MB |
| 内存 | 服务约 12 MB；CLI 约 11 MB |
| 启动 | CLI 2–5 ms |
| 并发 | store 读写锁；渲染无全局状态（除图片 ID 计数） |
| 兼容 | Word 2016+ / WPS / LibreOffice |
| 安全 | 默认 127.0.0.1；上传 20 MB/20 个；zip 解压上限 128 MB；token 可选 |
| 离线 | 无外网依赖；Web 静态内嵌 |

---

## 8. 错误处理与日志

- 解析错误：`ErrNotDocx` 区分空文件、加密、缺部件；
- 渲染错误：保留原占位符，CLI 输出残留数；
- HTTP：统一 JSON 错误；
- 日志：服务启动打印地址/数据目录；CLI 日志走 stderr；
- 失败原子性：批量渲染任一失败整批失败，不返回半成品。

---

## 8.1 AI 接入命令

- `docgen ai`：文本接入步骤；
- `docgen ai --json`：version/skill/guide/commands；
- `docgen ai --skill`：输出内嵌 SKILL.md；
- `docgen ai --guide`：输出 AI 接入说明；
- Release 平台包只含二进制 + `使用说明.md`；文档/Skill 内嵌。

## 9. 构建与发布

```bash
go test ./...
go vet ./...
make release
```

产物：

```text
dist/docgen-<v>-linux-x64
dist/docgen-<v>-windows-x64.exe
dist/docgen-<v>-linux-x64.tar.gz
dist/docgen-<v>-windows-x64.zip
dist/docgen-<v>-dev-offline.tar.gz
dist/docgen-<v>-dev-offline.zip
dist/USAGE.zh-CN.md
dist/SHA256SUMS.txt
```

- `-trimpath -ldflags="-s -w"`；
- 无 CGO、无外部 Go 依赖；
- 目标机直接运行。

---

## 10. 扩展点与限制

### 扩展点

- `internal/placeholder/types.go` 增加类型；
- `internal/docx/render.go` 增加块级渲染；
- `web/app.js` 增加控件；
- `internal/schema/schema.go` 增加 JSON Schema；
- `internal/server/openapi.go` 增加接口描述。

### 限制

- 文本框、脚注、内容控件覆盖有限；
- 跨单元格占位符不支持；
- 窄屏下侧栏折叠为顶部块，批量入口隐藏；
- 分组布局存浏览器 localStorage，不跨设备；
- 单一 Bearer token，无用户体系；
- Windows 二进制未实机验证。

---

## 11. 关键设计决策

| 决策 | 理由 |
|---|---|
| 只替换不重建 | 保留页眉页脚、编号、样式、表格边框 |
| 自研 DOM | `encoding/xml` 会重写 `w:` 前缀，Word 敏感 |
| 原生 HTML→OOXML | altChunk 在 LibreOffice 丢内容 |
| 表格字段替换整表 | 语义明确，保留原表格样式 |
| 图片走 media + rel | 标准 OOXML，Word/WPS/LibreOffice 兼容 |
| 列表用 `w:numPr` | 真正的 Word 项目符号 |
| TTY 判定 | 人双击启动 Web，AI 裸调不挂起 |
| 无 MCP | Agent 直接调 CLI 更简单 |

---

## 12. 追踪矩阵

| 需求 | 模块 | 测试 |
|---|---|---|
| 占位符/类型 | placeholder | TestParseContent/Find/NormalizeKey/TypeAliases |
| 表格变量 | docx/analyze/render | TestRenderTableVariables |
| 富文本 | docx/htmlparse/richtext | TestHTMLToBlocks/TestRenderBasic |
| 表格字段 | docx/table | TestRenderTable |
| 图片字段 | docx/image | TestRenderImage |
| 原生编号 | docx/numbering | TestRenderNativeList/BulletNumberingCreatesPart |
| 超链接 | docx/richtext | TestRenderHyperlink |
| 多模板 | merge | TestMerge* |
| 持久化 | store | TestStorePersistence |
| 页眉页脚 | docx | TestRenderHeaderFooter |
| CLI/API | cli/server | 手工/E2E（见测试说明书） |
