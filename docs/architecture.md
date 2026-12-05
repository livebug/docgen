# 架构设计

> 适用版本：2026-12-05（TS MVP + 多模板）
> 相关文档：[需求](requirements.md) · [API](api.md) · [开发](development.md)

## 1. 目标

把"带占位符的 Word 模板"变成可填写的表单，并把值**原地**写回 docx，尽量不破坏原格式；同一套内核提供 Web、HTTP API、CLI 三种入口。

约束：

- 纯本地、离线、单机；后续要能打成单个可执行文件；
- 兼容 Word / WPS / LibreOffice；
- 支持中文占位符、跨 run、表格、页眉页脚；
- 富文本回填不能依赖 Word 专属能力。

## 2. 分层

```text
src/
  core/                       纯领域逻辑，不依赖 Web/CLI
    types.ts                  FieldType / Field / Occurrence / ScanResult
    placeholder.ts            占位符语法、类型词表、拼写纠正
    format.ts                 日期/数字/布尔等值格式化
    merge.ts                  多模板字段合并与冲突检测
    values.ts                 值归一化、空值判断
    docx/
      zip.ts                  docx 解包/打包（fflate）、部件枚举
      xml.ts                  xmldom 封装、w: 元素构造
      text.ts                 段落文本 + run 字符区间
      scan.ts                 正文/表格/页眉页脚扫描、字段聚合
      richtext.ts             HTML 子集 → OOXML
      render.ts               回填引擎
  server.ts                   Bun.serve REST API
  cli.ts                      lint / inspect / types / render
web/src/
  App.tsx                     路由与全局状态（模板、选择、批量、冲突）
  main.tsx                    入口
  components/
    TemplatesPage.tsx         模板库、上传、多选
    FormPage.tsx              单模板/批量表单、Tab/长表单
    RichText.tsx              contenteditable 富文本编辑器
    icons.tsx                 SVG 图标
  lib/
    api.ts                    API 客户端
    types.ts                  与 core 对齐的前端类型
test/                         Bun 单测
testdata/fixtures/            已提交的 docx 样例
```

依赖方向：`web → api → core`，`cli → core`，`server → core`。`core` 不 import Web/CLI/React。

## 3. 数据模型

```ts
type FieldType = 'string' | 'paragraph' | 'richtext' | 'number' | 'date'
               | 'select' | 'multiselect' | 'bool' | 'list' | 'table'
               | 'image' | 'heading';

interface Field {
  key: string;        // 归一化后的去重键（折叠空白、小写）
  label: string;      // 展示名（默认继承占位符名称）
  type: FieldType;
  control: string;    // input / textarea / richtext / ...
  required: boolean;
  occurrences: Occurrence[];  // 字段在文档中的所有锚点
}

interface Occurrence {
  part: string;       // word/document.xml、word/header1.xml ...
  paragraph: number;  // 该部件内第 n 个 w:p
  tablePath: number[];// [表, 行, 单元格, ...]
  heading?: string;   // 最近上级标题
  start: number; end: number;  // 段落文本中的字符区间
  raw: string;
  context?: string;
}
```

不变量：

1. 一个模板内同名字段只产生一个 `Field`，多个锚点共享一个值。
2. 类型冲突时优先保留显式类型；跨模板合并时按 `merge.ts` 规则提升或报冲突。
3. 锚点只描述位置，不复制文档内容；渲染时重新扫描。

## 4. 解析流程

```text
docx bytes
  └─ unzip (fflate)
      └─ 读取 word/document.xml + header*/footer*/footnotes/endnotes
          └─ xmldom 解析（保留 w:/r:/mc: 等前缀）
              └─ 遍历 w:p（含 w:tbl 内的段落）
                  └─ paragraphText：拼接 w:t / w:tab / w:br，并记录 text node 区间
                      └─ findPlaceholders：正则粗提取 + 类型词表判定
                          └─ 按归一化 key 聚合字段
```

关键点：

- **跨 run**：Word 常把 `{{任务单号}}` 拆成多个 run。解析前按段落拼接文本，匹配后再把字符区间映射回 `w:t` 文本节点。
- **类型判定**：取最后一个冒号；右侧命中词表才算类型，否则整段是字段名。因此 `{{备注：补充说明}}` 是名字，不是未知类型。
- **拼写纠正**：与已知类型编辑距离为 1 时自动纠正并告警（`字符传` → `字符串`）。
- **位置**：表格路径、所属标题、上下文都记入锚点，供前端展示与后续分组。
- **文本框**（`w:txbxContent`）v1 暂不扫描，避免重复。

## 5. 回填流程

```text
values
  └─ 按归一化 key 建索引
      └─ 逐部件、逐段落：重新扫描段落文本与 run 区间
          └─ 对每个占位符（每次替换后重扫，避免区间失效）
              ├─ 块级富文本：整段替换为多个 w:p（继承 pPr 与首个 run 的 rPr）
              ├─ 块级列表：生成带 • / 序号 + 缩进的 w:p
              └─ 行内值：重建 run 区间
                    prefix run（首个 run 的 rPr）
                    value run(s)（多行用 w:br）
                    suffix run（末个 run 的 rPr）
```

为什么重建 run 区间：

- 占位符可能跨 run，直接改一个 `w:t` 会丢格式或残留字符；
- 克隆 `w:rPr` 能保留字体、字号、加粗等原格式；
- 前缀/后缀单独成 run，保证"占位符前后的文字不动"。

富文本仅支持受控子集：段落、`b/strong`、`i/em`、`u`、`s`、`span style=color`、`ul/ol/li`、`a`（视觉链接）。表格/图片块暂不转换。

## 6. 多模板合并

```text
template A scan ─┐
template B scan ─┼─ mergeScans ─► fields（去重）+ warnings + conflicts
template C scan ─┘
```

- 同名字段取第一个标签，合并锚点（带 templateId/templateName）。
- `string` 让位于任何更具体的类型；`paragraph ↔ richtext → richtext`；`heading` 可与段落/富文本合并。
- 不兼容类型（如 `date` vs `number`、`image` vs `table`）进入 `conflicts`，批量渲染返回 422，前端弹窗列出每个模板的类型。
- 渲染时用合并后的类型表回填所有模板，保证同一字段在所有文档中按同一规则格式化。

## 7. API 与 Web

- `server.ts` 用内存 `Map` 保存模板（id、bytes、scan、createdAt）；无数据库，重启即清空。
- Web 只通过 `/api` 访问；Vite 开发服务器把 `/api` 代理到 8787。
- 表单值以 `{ 字段key: 值 }` 平铺提交；富文本为 HTML 字符串。
- 多模板渲染在服务端逐个 `renderDocx`，用 `fflate.zipSync` 打包；ZIP 文件名带 UTF-8 标志位。
- **生产/单文件**：`scripts/build-web.ts` 把 Vite 产物内联成单个 HTML 写入 `src/generated/web-assets.ts`；`server.ts` 对非 `/api` 的 GET 直接返回该 HTML，因此 UI 与 API 同源、共用 8787 端口。`bun build --compile` 把该字符串与 Bun 运行时一起打进可执行文件。

## 8. 关键决策

| 决策 | 原因 |
|---|---|
| 不用 `w:altChunk` 承载富文本 | 实测 LibreOffice 25.2 转 PDF 时整段内容消失；且只能块级、仅 Word |
| 不用 python-docx / docxtpl | 运行时要零外部依赖；docx 本质是 zip + XML，自己控制更稳 |
| 用 xmldom 而非 HTML DOM | 需要保留 `w:` 前缀与 OOXML 结构；序列化后仍能被 Word/LibreOffice 打开 |
| 只替换、不重建文档 | 重建会丢页眉页脚、编号、样式、表格边框 |
| 每次替换后重扫段落 | 跨 run 替换会改变节点树，缓存区间会失效 |

## 9. 扩展指南

### 新增字段类型

1. `core/types.ts`：加 `FieldType`；
2. `core/placeholder.ts`：加 `TYPE_INFOS`（名称、别名、控件、large）；
3. `core/docx/render.ts` 或 `richtext.ts`：加值渲染；
4. `web/src/components/FormPage.tsx`：加控件；
5. `test/`：补解析/渲染用例。

### 新增存储

`server.ts` 的 `templates` Map 可替换为 SQLite/JSON 索引；`StoredTemplate` 是唯一需要持久化的结构。模板文件按 hash 存 `data/files/`，元数据存 `data/index.json`。

### 新增 API

在 `server.ts` 的 `Bun.serve.fetch` 里加路由，保持错误结构 `{ ok:false, code, message, details }`。后续补 OpenAPI 时以 `docs/api.md` 为准。

## 10. 已知限制

- 表格/图片字段只有扫描与占位，没有编辑/渲染（M6）。
- 列表用 `•` / `1.` 文本前缀 + 缩进，不是 Word 原生编号。
- 链接只做视觉样式，未写入 `w:hyperlink` relationship。
- 页眉页脚支持；文本框、脚注、内容控件（部分）未覆盖。
- 模板存内存，重启丢失；无鉴权，只监听 127.0.0.1。
- 批量 zip 的中文文件名带 UTF-8 标志；Linux 旧版 `unzip` 可能显示乱码，但文件内容正确（Windows/7-Zip/Python 正常）。
- 离线单文件约 105–111 MB（Bun 运行时占大头）；Windows 交叉编译产物尚未在 Windows 实机验证。
