# docgen 需求（v1.6）

- 版本：1.6.0
- 日期：2026-12-06
- 定位：本地优先的 Word 模板填充工具
- 形态：**单二进制**（Go 内核 + 内嵌 Web），CLI 与 Web 双入口

## 1. 目标

输入带 `{{字段名}}` / `{{字段名：类型}}` 占位符的 `.docx`，自动生成表单；填写后把值写回文档，保持原有格式。同一套能力同时服务：

1. **人**：启动 Web，上传、填写、下载；
2. **AI Agent / 脚本**：CLI + JSON，非交互；
3. **系统集成**：HTTP API。

约束：离线内网、目标机无 Go/Node/Python、单文件分发、兼容 Word / WPS / LibreOffice。

## 2. 入口与模式

| 入口 | 用法 | 说明 |
|---|---|---|
| Web | `docgen serve` 或 TTY 下直接 `docgen` | 单页工作台：左侧模板，右侧填写/批量/下载 |
| CLI | `docgen lint/schema/render ...` | AI 主入口，stdout 只输出 JSON |
| API | `POST /api/templates`、`/api/renders` | 与 Web 同一服务 |

无参数行为：

- stdout 是 TTY → 启动 Web（人双击/终端直接用）；
- 非 TTY → 打印 help（AI/脚本裸调不会挂起）；
- `serve` 永远启动服务，`help` 永远打印帮助。

## 3. 占位符语法

```text
{{字段名}}
{{字段名：类型}}
```

- 无前缀，支持中文、空格、括号、`/`、`-`；
- 全角 `：` 与半角 `:` 等价；类型可省，默认字符串；
- 取最后一个冒号；右侧命中类型词表才算类型，否则整段是字段名；
- 字段名可含冒号，例如 `{{备注：补充说明}}`；
- 同一文档同名占位符合并；跨 run、表格、页眉页脚均可识别；
- 拼写纠错：与已知类型编辑距离 1 时自动纠正并告警（`字符传` → `字符串`）。

正则（粗提取，类型在代码中判定）：

```regex
\{\{([^{}\n]+?)\}\}
```

## 4. 类型

| 类型 | 别名 | 控件 | 值 |
|---|---|---|---|
| 字符串 | 文本、text | 单行输入 | string |
| 段落 | 多行文本、textarea | 多行文本 | string（换行拆段） |
| 富文本 | 复杂段落、richtext | contenteditable | HTML 子集 |
| 数字 | number | 数字输入 | number |
| 日期 | date | 日期选择 | YYYY-MM-DD |
| 单选 | select | 下拉 | string |
| 多选 | multiselect | 复选 | string[] |
| 布尔 | bool/checkbox | 勾选 | boolean |
| 列表 | list | 条目编辑 + Word 原生编号 | string[] |
| 表格 | table | 行列编辑 / 生成 Word 表格 | `{columns, rows}` |
| 图片 | image | 上传 / 嵌入 | `{data, mime, width?, height?}` |
| 标题 | heading | 单行输入 | string |

富文本支持：段落、粗、斜、下划线、删除线、颜色、列表、链接（真实 `w:hyperlink` 关系，PDF/Word 可点击）。

表格值：

```json
{"columns":["项目","金额"],"rows":[["A","100"],["B","200"]]}
```

图片值：

```json
{"data":"data:image/png;base64,...","mime":"image/png","width":240,"height":135}
```

图片支持 PNG / JPEG / GIF；未给尺寸时按宽度 240px 等比缩放。

## 5. 工作台与表单

### 5.0 单页工作台

- 左侧固定侧栏：模板列表、上传/拖拽、多选、批量入口；
- 右侧主区：当前模板表单；点击左栏模板只替换右侧内容；
- 不进行模板页/表单页跳转，不使用 hash 路由；
- 勾选 2 个及以上模板时，右侧自动切换为合并填写；
- 移动端（<860px）侧栏折叠到顶部；
- 侧栏支持模板名搜索、匹配计数、全选过滤结果；
- Appbar 提供「AI 接入」「接口」弹窗，命令可复制，不跳页；
- 空状态提供上传/AI/接口快捷入口；
- Appbar「文档」在页内打开离线文档层：左侧目录、右侧渲染 Markdown；
- 文档内 `.md` 链接在文档层内切换，外部链接不请求网络；
- 文档与截图全部编译进二进制，断网可浏览。

### 5.1 书签 Tab

- 小控件（字符串/数字/日期/单选/多选/布尔/标题）→「基本信息」一页；
- 大控件（段落/富文本/列表/表格/图片）各自一个 Tab；
- Tab 显示完成度；校验失败跳到出错 Tab；
- 支持自定义分组：改名、排序、移动字段（上/下移）；
- 分组配置存浏览器 localStorage，按模板 id 记忆；
- 批量填写使用默认分组。

### 5.2 单页长表单

- 与 Tab 相同的分组，渲染为分节；
- 右侧分组导航；短字段双列，大字段占满整行；
- 底部固定操作栏。

两种布局共享同一份值与校验状态。

## 6. 多模板

- 勾选 2 个以上模板 → `POST /api/schemas/merge` 合并字段；
- 同名字段去重、锚点合并；
- 类型规则：`string` 让位于具体类型；`paragraph ↔ richtext → richtext`；`heading` 可与段落/富文本合并；
- 不兼容类型（date vs number、image vs table）进入冲突，阻断渲染并列出各模板类型；
- 生成时每个模板各出一份 docx，打包 zip。

## 7. 持久化

- 数据目录默认 `./data`，可用 `--data-dir` / `DOCGEN_DATA_DIR`；
- `data/index.json` 保存模板元数据与解析结果；`data/files/<id>.docx` 保存原文件；
- 写入原子化（tmp + rename）；重启后模板仍在；
- CLI 只吃路径，不依赖该存储。

## 8. CLI 契约

```bash
docgen lint <file.docx>... --json
docgen inspect <file.docx>
docgen schema --template <file.docx>
docgen render --template <file.docx> [--template ...] \
              --values <json|-> --out <docx|zip> [--json] [--dry-run]
docgen serve [--port 8787] [--data-dir data]
docgen version [--json]
docgen help
```

- stdout 只输出 JSON；日志 stderr；
- 错误 JSON：`{ ok:false, code, message, details }`；
- 退出码：0 / 2 / 3 / 4 / 5；
- 非交互、不自动开浏览器、不覆盖确认。

## 8.1 链接与布局

- 富文本 `<a href="https://...">` → `w:hyperlink r:id` + External 关系；`#anchor` → `w:anchor`；
- 只允许 http/https/mailto/tel；
- Tab 分组设置：Web 「分组」按钮，改名/排序/移动字段，保存后立即生效。

## 8.2 AI 接入与 Skills

- 文档：`docs/ai-integration.md`；
- 技能包：`skills/docgen/SKILL.md`；
- 项目指令：`AGENTS.md`；
- 原则：CLI-first、无 MCP、先 lint/schema、再 dry-run/render，检查 `placeholdersLeft`。

## 8.3 离线文档

- `content` 嵌入 README/docs/案例/发布记录/Skills 与截图；
- `internal/docs` 提供目录、Markdown、渲染 HTML；
- 图片转 data URI，不发外部请求；
- `GET /api/docs`、`GET /api/docs/{id}`；
- Web「文档」层直接展示，不跳转。

## 8.4 发行包与 AI 接入

- `make release` 生成裸二进制、Linux tar.gz、Windows zip、使用说明；
- 平台包只含二进制 + `使用说明.md`；
- 完整文档/接口/AI/Skill 编译进二进制，Web「文档」或 `docgen ai` 读取；
- `docgen ai` 在无文档文件时输出接入步骤/Skill/Guide；
- 版本 1.6.1 起不再提供 ai-bundle；
- 版本 1.6.2 新增源码离线开发包（Go 1.20+，无外部依赖）。

## 9. API

见 [api.md](api.md)。核心：

- `GET /api/health`
- `POST/GET /api/templates`、`GET/DELETE /api/templates/{id}`
- `POST /api/schemas/merge`
- `POST /api/renders`（单模板 docx / 多模板 zip）
- `GET /api/openapi.json`（OpenAPI 3.1）
- 可选 Bearer token：`Authorization: Bearer <token>`；Web 用 `?token=`
- 非 `/api` GET → 内嵌 Web

## 10. 非功能

| 维度 | 要求 |
|---|---|
| 体积 | Linux 8.5 MB / Windows 8.7 MB |
| 内存 | 服务 ~16 MB；CLI ~11 MB |
| 启动 | CLI 2–5 ms |
| 平台 | Linux / Windows x64（交叉编译） |
| 安全 | 默认只监听 127.0.0.1；`--host 0.0.0.0` 需配 `--token`；上传 ≤ 20 MB/20 个；zip 解压上限 |
| 兼容 | Word 2016+ / WPS / LibreOffice |
| 离线 | 无外网、无运行时安装 |

## 11. 验收

- 测试模板 5 字段全部识别，类型正确；
- 渲染后 LibreOffice/Word 打开无损坏，字体/标题/页眉保留；
- 富文本加粗、颜色、列表可见；
- 表格按列/行生成，LibreOffice 打开正常；
- 图片嵌入 media + 关系，LibreOffice 可见；
- 超链接在 PDF 中可点击；
- 分组改名/移动字段后刷新仍保留；
- 列表使用 Word 原生 `numPr`，不出现文本 `• ` 前缀；
- 两个同名字段模板合并后只填一次，zip 内两份都正确；
- 无 Go/Bun/Node 环境运行单文件，Web 与 CLI 均可用；
- 重启服务后模板仍在。

## 12. 里程碑

| 版本 | 内容 |
|---|---|
| v1.0 ✅ | 解析/回填/富文本/多模板/Web/CLI/API/持久化/单文件 |
| v1.1 ✅ | 表格/图片字段、Word 原生编号、表格/图片 Web 编辑器 |
| v1.2 ✅ | Tab 改名/排序/移动字段、真实超链接、OpenAPI、Bearer token、局域网监听 |
| v1.3 ✅ | 单页工作台：左侧模板/配置，右侧填写，取消模板页/表单页跳转 |
| v1.4 ✅ | 页面搜索/帮助弹窗、接口说明、AI 接入说明、Skills 包 |
| v1.5 ✅ | 离线内嵌文档/截图、Web 内文档层、Markdown 源码切换 |
| v1.6 ✅ | 平台发行包 + AI bundle + `docgen ai` 接入命令 |
| v1.6.1 ✅ | 发行包简化为二进制 + 使用说明；文档/Skill 内嵌 |
| v1.6.2 ✅ | 源码离线开发包：只需 Go 1.20+，无网络/无第三方库 |
| v1.7 | 用户体系、跨设备布局同步、文本框/脚注覆盖 |
