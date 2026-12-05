# 架构设计

> 版本：v0.3.0（2026-12-05）
> 相关：[需求](requirements.md) · [API](api.md) · [开发](development.md)

## 1. 目标

把带占位符的 `.docx` 变成可填写的表单/CLI 输入，并把值**原地**写回，尽量不破坏原格式。

约束：

- 离线内网，目标机**没有** Go / Node / Bun / Python；
- 单文件分发，体积尽量小；
- CLI 是 AI 的主入口，Web 给人用，HTTP API 给系统集成；
- 兼容 Word / WPS / LibreOffice。

## 2. 分层

```text
cmd/docgen/            入口：无参数 -> help；serve -> Web/API；其余 -> CLI
internal/
  placeholder/         占位符语法、类型词表、拼写纠正
  ooxml/               docx zip 读写、保留命名空间前缀的 XML DOM
  docx/                段落/run 扫描、富文本 HTML 解析、回填
  merge/               多模板同名字段合并与冲突检测
  schema/              values 的 JSON Schema
  cli/                 lint/inspect/schema/render/version
  server/              REST API + go:embed 的 Web
  format/              日期/数字/布尔格式化
  version/             版本号
web/                   React 19 + TS + Vite；dist 提交并由 go:embed 嵌入
testdata/fixtures/     测试 docx
```

依赖方向：`cmd → cli/server → docx/merge/schema → ooxml/placeholder`。  
`internal/*` 不依赖 React；前端只通过 `/api` 交互。

## 3. 数据模型

```go
type Type string // string/paragraph/richtext/number/date/select/...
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

不变量：

1. 同一模板内同名占位符只产生一个 `Field`，多个锚点共享值；
2. 类型冲突优先保留显式类型；跨模板合并按规则提升或报冲突；
3. 锚点只记录位置，渲染时重新扫描。

## 4. 解析流程

```text
docx bytes
  └─ ooxml.Open：解 zip，校验 [Content_Types].xml / word/document.xml
      └─ TextParts：document.xml + header*/footer*/footnotes/endnotes
          └─ XML DOM（保留 w:/r:/mc: 前缀）
              └─ collectParagraphs：遍历 w:p（含 w:tbl 内段落）
                  └─ paragraphText：拼接 w:t/w:tab/w:br，记录字符区间
                      └─ placeholder.Find：正则 + 类型词表
                          └─ 按归一化 key 聚合字段
```

关键点：

- **跨 run**：先按段落拼接，匹配后把区间映射回 `w:t`；
- **类型判定**：取最后一个冒号，右侧命中词表才算类型，否则整段是名字；
- **拼写纠正**：编辑距离 1 自动纠正并告警；
- **位置**：表格路径、最近标题、上下文写入锚点；
- 文本框（`w:txbxContent`）v1 不扫描。

## 5. 回填流程

```text
values -> 归一化 key
  └─ 逐部件、逐段落：重新扫描文本/segments
      └─ 每次替换一个占位符，替换后重扫
          ├─ 块级富文本：整段替换成多个 w:p（继承 pPr 与首个 run 的 rPr）
          ├─ 块级列表：生成 • / 序号 + 缩进的 w:p
          └─ 行内值：重建 run 区间
                prefix run + value run(s) + suffix run
```

- 重建 run 区间而不是改单个 `w:t`，避免跨 run 时丢格式/残留字符；
- 克隆 `w:rPr` 保留字体、字号、加粗；
- 多行值用 `<w:br/>`；
- 富文本只支持受控子集：段落、`b/strong`、`i/em`、`u`、`s`、`span style=color`、`ul/ol/li`、`a`（视觉链接）；表格/图片忽略。

## 6. 多模板合并

```text
A scan ─┐
B scan ─┼─ merge.Merge ─► fields + warnings + conflicts
C scan ─┘
```

- 同名字段取第一个标签，合并锚点（带 templateId/templateName）；
- `string` 让位于具体类型；`paragraph ↔ richtext → richtext`；`heading` 可与段落/富文本合并；
- 不兼容类型（date vs number、image vs table）进入 conflicts，CLI/API 拒绝渲染；
- 渲染时用合并后的类型表回填所有模板。

## 7. CLI 与 HTTP

`cmd/docgen`：

```text
docgen                    -> help（AI 安全，避免误启服务）
docgen serve --port 8787  -> Web + API
docgen lint/schema/render -> CLI，stdout 只输出 JSON
```

- `lint`：字段、类型、警告；
- `schema`：values 的 JSON Schema；
- `render`：可重复 `--template`，`--values -` 读 stdin，`--dry-run` 只校验；
- 退出码：0/2/3/4/5。

HTTP：

- `POST /api/templates`、`GET /api/templates`、`GET/DELETE /api/templates/{id}`；
- `POST /api/schemas/merge`；
- `POST /api/renders`：单模板 docx，多模板 zip；
- 静态 UI：`go:embed web/dist`，非 `/api` GET 返回 `index.html`。

## 8. 单文件构建

```text
npm run build:web        -> web/dist（HTML/JS/CSS）
go build ./cmd/docgen    -> 单文件（go:embed 把 dist 编进去）
```

- 目标机不需要 Node/Go；二进制 6.8–6.9 MB；
- 跨平台：`GOOS=linux/windows GOARCH=amd64`；
- `make release` 产出两个平台 + SHA256SUMS。

## 9. 关键决策

| 决策 | 原因 |
|---|---|
| 从 TS/Bun 迁回 Go | Bun 单文件 105 MB / 50–80 MB 内存；Go 6.8 MB / ~16 MB |
| CLI-first，不做 MCP | AI Agent 直接跑 shell 最稳；MCP 多一层协议/进程，收益低 |
| 无参数打印 help | AI 误执行不会挂起；`serve` 显式启动 |
| 不用 `w:altChunk` | LibreOffice 25.2 实测丢内容；只能块级、仅 Word |
| 自研 HTML 解析 | 只支持受控子集，避免外部依赖，保持单文件与离线构建 |
| 只替换、不重建文档 | 重建会丢页眉页脚、编号、样式、表格边框 |

## 10. 已知限制

- 表格/图片字段只扫描不渲染（M6）；
- 列表用 `•` / `序号` 前缀 + 缩进，不是 Word 原生编号；
- 链接只做视觉样式，未写 `w:hyperlink` relationship；
- 文本框、脚注、内容控件未完整覆盖；
- 模板存内存，重启丢失；无鉴权，仅监听 127.0.0.1；
- Windows 二进制已交叉编译，未在 Windows 实机验证。
