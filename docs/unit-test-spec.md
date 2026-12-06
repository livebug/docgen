# docgen 开发单元测试说明书

> PDF 版：[`unit-test-spec.pdf`](unit-test-spec.pdf)

- 文档版本：1.0
- 对应产品版本：v1.6.0
- 日期：2026-12-05
- 测试框架：Go `testing`
- 状态：34 个测试函数全部通过

---

## 1. 目的与范围

### 1.1 目的

验证 docgen 核心模块在单元层面的正确性，覆盖：

- 占位符语法与类型；
- XML/DOM 与 zip 部件；
- 文档扫描、表格路径、页眉页脚；
- 回填、富文本、表格、图片、编号、超链接；
- 多模板合并；
- JSON 持久化。

### 1.2 范围

**包含**：`internal/` 下的 Go 单元测试。  
**不包含**：浏览器 E2E、LibreOffice 版面检查、CLI/HTTP 集成测试、跨平台实机测试（见第 9 节）。

### 1.3 测试层级

| 层级 | 工具 | 内容 |
|---|---|---|
| 单元测试 | `go test` | 纯函数、XML/zip、扫描、回填 |
| 静态检查 | `go vet` | 可疑代码 |
| 构建检查 | `go build` | 编译通过 |
| E2E（非本说明书） | Puppeteer / curl / LibreOffice | 页面、API、版面 |

---

## 2. 测试环境

| 项 | 值 |
|---|---|
| OS | Linux x64（开发机 / GitHub Actions Ubuntu） |
| Go | 1.24.4 |
| 外部依赖 | 无 |
| 前端 | 不参与 Go 单元测试 |
| 测试数据 | `testdata/fixtures/*.docx` |
| 临时目录 | `t.TempDir()`，测试后自动清理 |

### 2.1 执行命令

```bash
# 全量
go test ./...

# 详细
go test ./... -v

# 指定包/用例
go test ./internal/docx -run TestRenderTableVariables -v

# 禁用缓存
go test ./... -count=1

# 静态检查
go vet ./...
```

### 2.2 CI

`.github/workflows/ci.yml`：

```text
go test ./...
go vet ./...
go build -trimpath -o /tmp/docgen ./cmd/docgen
```

---

## 3. 测试策略

1. **表驱动**：占位符、类型合并规则用表驱动覆盖边界；
2. **构造最小 docx**：`buildTestDocx` 直接拼 XML + zip，避免依赖 Word；
3. **真实 fixture**：`basic/advanced/table/table-vars` 覆盖真实 Word 结构；
4. **输出再扫描**：渲染后用 `AnalyzeBytes` 验证 `Placeholders == 0`，防止残留；
5. **结构断言**：不仅查文本，还查 `<w:tbl>`、`<w:drawing>`、`<w:numPr>`、`<w:hyperlink>`、`.rels`、`[Content_Types].xml`；
6. **隔离性**：store 用临时目录；不修改 fixture。

---

## 4. 测试数据

| Fixture | 字段数 | 用途 |
|---|---|---|
| `basic.docx` | 5 | 字符串/日期/富文本/段落、跨 run |
| `advanced.docx` | 9 | 表格单元格字符串、列表、图片、页眉页脚、重复字段、拼写错误、空占位符 |
| `table.docx` | 6 | 块级表格字段 `{{明细：表格}}` |
| `table-vars.docx` | 7 | Word 表格单元格普通变量 |

字段清单见 [testdata/fixtures/README.md](../testdata/fixtures/README.md)。

---

## 5. 测试用例

### 5.1 占位符模块（UT-PL）

| ID | 测试函数 | 验证点 | 预期 | 状态 |
|---|---|---|---|---|
| UT-PL-001 | `TestParseContent` | 15 组输入：名称、类型、显式类型、别名、拼写纠正、空名称、空占位符 | 名称/类型/警告码全部匹配 | PASS |
| UT-PL-002 | `TestFind` | 两个占位符的 Start/End/Raw/Type | 位置与类型正确 | PASS |
| UT-PL-003 | `TestFindEmpty` | `{{}}`、`{{  }}` | 均产生 `EMPTY_PLACEHOLDER` | PASS |
| UT-PL-004 | `TestNormalizeKey` | 空格/大小写/中文内部空格 | 空格折叠、大小写不敏感、中文内部空格保留 | PASS |
| UT-PL-005 | `TestTypeAliases` | 文本/TEXT/复杂段落/枚举/是否/照片/title | 全部映射正确 | PASS |

**UT-PL-001 重点子用例**：

| 输入 | 预期名称 | 类型 | 警告 |
|---|---|---|---|
| `任务单号` | 任务单号 | string | — |
| `日期:日期` | 日期 | date | — |
| `背景：富文本` | 背景 | richtext | — |
| `备注：补充说明` | 备注：补充说明 | string | — |
| `日期：日期：日期` | 日期：日期 | date | — |
| `负责人：字符传` | 负责人 | string | TYPE_TYPO |
| `：字符串` | — | — | EMPTY_NAME |
| `   ` | — | — | EMPTY_PLACEHOLDER |

### 5.2 OOXML 模块（UT-OX）

| ID | 测试函数 | 验证点 | 预期 | 状态 |
|---|---|---|---|---|
| UT-OX-001 | `TestParseRoundTripPreservesPrefixes` | 解析→序列化 | `w:`/`r:` 前缀保留，属性不丢 | PASS |
| UT-OX-002 | `TestParseRejectsEmpty` | 空 XML | 返回错误 | PASS |
| UT-OX-003 | `TestAttrHelpers` | `Attr`/`SetAttr`/`FirstChild` | 查找与覆盖正确 | PASS |

### 5.3 文档扫描（UT-DX）

| ID | 测试函数 | 验证点 | 预期 | 状态 |
|---|---|---|---|---|
| UT-DX-001 | `TestAnalyzeSplitRunsAndTable` | 跨 run、表格、章节、显式类型、拼写纠正、空占位符 | 5 字段、6 占位符；`tablePath=[0,0,0]`；警告两类 | PASS |
| UT-DX-002 | `TestAnalyzeHeader` | 页眉部件 | 正文+页眉 2 字段，页眉 Part 正确 | PASS |
| UT-DX-003 | `TestAnalyzeDuplicateField` | 同名一次隐式 + 一次显式 | 合并为 1 字段、2 锚点、类型升级 | PASS |
| UT-DX-004 | `TestFixtureBasic` | basic.docx | 5 字段、日期/富文本/段落类型、无警告 | PASS |
| UT-DX-005 | `TestFixtureAdvanced` | advanced.docx | 9 字段、重复锚点、heading/list/image、表格锚点、两类警告 | PASS |

### 5.4 HTML/富文本（UT-DX）

| ID | 测试函数 | 验证点 | 预期 | 状态 |
|---|---|---|---|---|
| UT-DX-006 | `TestHTMLToBlocks` | p/b/ul/li/h2 | 4 block；加粗/列表/标题字号 | PASS |
| UT-DX-007 | `TestHTMLToBlocksColorAndInline` | 文字颜色 vs 背景色、inline 段落合并 | `C00000`；背景色不生效；`one\ntwo` | PASS |
| UT-DX-008 | `TestHTMLToBlocksEmpty` | 空输入、htmlToText | 空 block；纯文本正确 | PASS |

### 5.5 回填（UT-DX）

| ID | 测试函数 | 验证点 | 预期 | 状态 |
|---|---|---|---|---|
| UT-DX-009 | `TestRenderBasic` | 字符串/日期/富文本/多行/列表 | 值存在、日期格式化、`<w:b>`、无残留 | PASS |
| UT-DX-010 | `TestRenderDateAndInline` | 行内颜色/斜体、显式类型 | `C00000`、`<w:i>`、日期格式 | PASS |
| UT-DX-011 | `TestRenderHeaderFooter` | 页眉/页脚 | `DOC-2026-001`、`第 1 页` | PASS |
| UT-DX-012 | `TestRenderTable` | 表格字段 | `<w:tbl>`、表头/数据、无残留 | PASS |
| UT-DX-013 | `TestRenderImage` | 图片字段 | media、`<w:drawing>`、image 关系、png Content-Type | PASS |
| UT-DX-014 | `TestRenderNativeList` | 列表字段 | `<w:numPr>`、无 `• ` 前缀、numbering bullet | PASS |
| UT-DX-015 | `TestBulletNumberingCreatesPart` | 无 numbering 的文档 | 创建 numbering.xml、关系、Override | PASS |
| UT-DX-016 | `TestRenderHyperlink` | 富文本链接 | `<w:hyperlink r:id>`、External、URL | PASS |
| UT-DX-017 | `TestRenderTableVariables` | 表格单元格变量 | 值替换、无 `{{`、占位符 0 | PASS |

**UT-DX-017 详细步骤**：

1. 读取 `table-vars.docx`；
2. values 填 7 字段；
3. `RenderBytes`；
4. `documentText` 断言包含：
   - `智慧园区`
   - `负责人：李四`
   - `编号：T-2026-001`
5. 断言不含 `{{`；
6. `AnalyzeBytes` 断言 `Placeholders == 0`。

### 5.6 多模板合并（UT-MG）

| ID | 测试函数 | 验证点 | 预期 | 状态 |
|---|---|---|---|---|
| UT-MG-001 | `TestMergeSameTemplate` | 两份相同模板 | 5 字段、每字段 2 锚点、无冲突 | PASS |
| UT-MG-002 | `TestMergeUnion` | basic + advanced | 13 字段、任务单号 3 锚点、无冲突 | PASS |
| UT-MG-003 | `TestMergeTypeRules` | 6 组类型组合 | string/paragraph/heading 提升；date×number、image×table 冲突 | PASS |

### 5.7 文档与 Markdown（UT-MD / UT-DOC）

| ID | 测试函数 | 验证点 | 预期 | 状态 |
|---|---|---|---|---|
| UT-MD-001 | `TestRenderBlocksAndInline` | 标题/粗体/行内 code/表格/代码块/链接/图片 | 全部生成对应 HTML，图片 data URI | PASS |
| UT-MD-002 | `TestRenderMissingImage` | 图片无法解析 | 输出 `md-missing-image` 占位 | PASS |
| UT-DOC-001 | `TestCatalogLoadAndOfflineImages` | 目录加载、API 文档、README 截图 | ≥15 篇；HTML/源码正确；图片为 data URI、无外链 | PASS |

### 5.8 CLI AI 命令（UT-CLI）

| ID | 测试函数 | 验证点 | 预期 | 状态 |
|---|---|---|---|---|
| UT-CLI-001 | `TestAICommandJSON` | `docgen ai --json` | 退出 0；skill/guide/commands 正确 | PASS |
| UT-CLI-002 | `TestAICommandSkill` | `docgen ai --skill` | 输出 SKILL.md 内容 | PASS |

### 5.9 持久化（UT-ST）

| ID | 测试函数 | 验证点 | 预期 | 状态 |
|---|---|---|---|---|
| UT-ST-001 | `TestStorePersistence` | Add → Open 重载 → Get → Delete | ID/SHA/字段/文件可恢复；删除后文件不存在 | PASS |

---

## 6. 执行结果

### 6.1 汇总

| 包 | 测试函数 | 结果 |
|---|---:|---|
| `internal/placeholder` | 5 | PASS |
| `internal/ooxml` | 3 | PASS |
| `internal/docx` | 17 | PASS |
| `internal/markdown` | 2 | PASS |
| `internal/docs` | 1 | PASS |
| `internal/cli` | 2 | PASS |
| `internal/merge` | 3 | PASS |
| `internal/store` | 1 | PASS |
| **合计** | **34** | **PASS** |

### 6.2 命令输出（摘要）

```text
ok  docgen/internal/docx
ok  docgen/internal/merge
ok  docgen/internal/ooxml
ok  docgen/internal/placeholder
ok  docgen/internal/store
```

`go vet ./...` 无输出。

### 6.3 子测试

`TestParseContent` 包含 15 个子用例，全部通过。

---

## 7. 覆盖矩阵

| 功能 | 单元测试 |
|---|---|
| 占位符/类型/纠错 | UT-PL-001~005 |
| XML 前缀保留 | UT-OX-001~003 |
| 跨 run 扫描 | UT-DX-001 |
| 表格锚点 | UT-DX-001/005/017 |
| 页眉页脚 | UT-DX-002/011 |
| 同名合并 | UT-DX-003 |
| 富文本 | UT-DX-006~010/016 |
| 表格字段 | UT-DX-012 |
| 图片字段 | UT-DX-013 |
| 原生编号 | UT-DX-014/015 |
| 超链接 | UT-DX-016 |
| 表格变量 | UT-DX-017 |
| 多模板 | UT-MG-001~003 |
| 持久化 | UT-ST-001 |

---

## 8. 未覆盖项与风险

| 项 | 说明 | 补偿措施 |
|---|---|---|
| CLI 业务命令 | `internal/cli` 的 lint/render 仍主要靠手工；`ai` 已覆盖 | 手工命令 + 退出码检查 |
| HTTP API | `internal/server` 无 httptest | curl / 浏览器 E2E |
| OpenAPI | 无 schema 校验单测 | 手工 JSON 解析 |
| 前端 JS | 无 JS 单测 | Puppeteer E2E |
| 图片格式 | 只测 PNG | 手工 JPEG/GIF |
| 页眉图片 | 未单独测 | 手工 |
| Word 实机 | 未在 Microsoft Word 验证 | LibreOffice + 人工 |
| Windows | 仅交叉编译 | 待实机冒烟 |
| 覆盖率 | 未统计 statement coverage | 后续加 `go test -cover` |

---

## 9. 非单元测试（补充）

以下不属于本说明书，但发布前执行：

1. **CLI**：`lint/schema/render`，单模板/批量/stdin/dry-run；
2. **API**：上传、merge、render、401/token、OpenAPI；
3. **浏览器 E2E**：上传、表格、图片、分组、批量 zip；
4. **LibreOffice**：生成 docx 转 PDF，检查表格/图片/超链接/编号；
5. **离线**：`env -i` 运行单文件。

---

## 10. 准入/准出

### 准入

- Go 1.24+；
- fixtures 已提交；
- 代码可编译。

### 准出

- `go test ./...` 全绿；
- `go vet ./...` 无输出；
- CI 通过；
- 新增功能有对应测试或说明未覆盖原因；
- 缺陷修复附回归用例。

---

## 11. 回归与缺陷流程

1. 发现缺陷 → 写最小复现 fixture/XML；
2. 增加失败测试；
3. 修复；
4. 全量测试；
5. 提交信息引用测试名；
6. 发布前跑 E2E + LibreOffice。

---

## 12. 附录：测试函数索引

```text
internal/placeholder/parse_test.go
  TestParseContent
  TestFind
  TestFindEmpty
  TestNormalizeKey
  TestTypeAliases

internal/ooxml/dom_test.go
  TestParseRoundTripPreservesPrefixes
  TestParseRejectsEmpty
  TestAttrHelpers

internal/docx/analyze_test.go
  TestAnalyzeSplitRunsAndTable
  TestAnalyzeHeader
  TestAnalyzeDuplicateField

internal/docx/fixture_test.go
  TestFixtureBasic
  TestFixtureAdvanced

internal/docx/htmlparse_test.go
  TestHTMLToBlocks
  TestHTMLToBlocksColorAndInline
  TestHTMLToBlocksEmpty

internal/docx/render_test.go
  TestRenderBasic
  TestRenderDateAndInline
  TestRenderHeaderFooter

internal/docx/table_image_test.go
  TestRenderTable
  TestRenderImage
  TestRenderNativeList
  TestBulletNumberingCreatesPart
  TestRenderHyperlink
  TestRenderTableVariables

internal/merge/merge_test.go
  TestMergeSameTemplate
  TestMergeUnion
  TestMergeTypeRules

internal/store/store_test.go
  TestStorePersistence

internal/markdown/markdown_test.go
  TestRenderBlocksAndInline
  TestRenderMissingImage

internal/docs/docs_test.go
  TestCatalogLoadAndOfflineImages

internal/cli/cli_test.go
  TestAICommandJSON
  TestAICommandSkill
```
