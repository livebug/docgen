# 具体案例：Word 表格内变量替换

> PDF 版：[`table-vars-case.pdf`](table-vars-case.pdf)

- 文档版本：1.0
- 对应产品：docgen v1.2.0
- 测试模板：`testdata/fixtures/table-vars.docx`
- 回归用例：`TestRenderTableVariables`

## 1. 业务场景

一份项目立项/验收单的主体信息放在 Word 表格里，业务人员希望保留现有表格样式，只把变量替换成实际值，而不是重新生成整张表。

模板中的表格：

| 项目名称 | 负责人 |
|---|---|
| `{{项目名称}}` | 负责人：`{{负责人}}` |
| 编号：`{{任务单号}}` | 日期：`{{日期}}` |

要求：

1. 单元格里的变量原位替换；
2. 变量前后的固定文字保留（例如“负责人：”“编号：”“日期：”）；
3. 表格边框、列宽、字体保持原样；
4. 同一变量在正文和表格中重复出现时共用一个值；
5. 生成后的 docx 能正常被 Word / WPS / LibreOffice 打开。

## 2. 字段识别

执行：

```bash
docgen lint testdata/fixtures/table-vars.docx --json
```

实际识别到 7 个字段、9 处占位符：

| 字段 | 类型 | 锚点数 | 位置 |
|---|---|---|---|
| 任务单号 | string | 2 | 正文 + 表格 |
| 日期 | date | 2 | 正文 + 表格 |
| 创建人 | string | 1 | 正文 |
| 背景 | richtext | 1 | 正文 |
| 摘要 | paragraph | 1 | 正文 |
| 项目名称 | string | 1 | 表格 row 1 / cell 0 |
| 负责人 | string | 1 | 表格 row 1 / cell 1 |

`项目名称` 的锚点：

```json
{
  "part": "word/document.xml",
  "paragraph": 9,
  "tablePath": [0, 1, 0],
  "heading": "",
  "raw": "{{项目名称}}"
}
```

`tablePath` 的含义：

```text
[表格序号, 行号, 单元格号]
[0,       1,    0]   -> 第 1 张表、第 2 行、第 1 格
```

## 3. 输入 values

```json
{
  "任务单号": "T-2026-001",
  "日期": "2026-12-05",
  "创建人": "张三",
  "背景": "背景内容",
  "摘要": "摘要内容",
  "项目名称": "智慧园区",
  "负责人": "李四"
}
```

## 4. 执行渲染

```bash
docgen render \
  --template testdata/fixtures/table-vars.docx \
  --values /tmp/table-vars-values.json \
  --out /tmp/table-vars-filled.docx \
  --json
```

输出：

```json
{
  "ok": true,
  "out": "/tmp/table-vars-filled.docx",
  "bytes": 41459,
  "templates": 1,
  "placeholdersLeft": 0
}
```

`placeholdersLeft: 0` 表示没有残留占位符。

## 5. 替换结果

表格部分变为：

| 项目名称 | 负责人 |
|---|---|
| 智慧园区 | 负责人：李四 |
| 编号：T-2026-001 | 日期：2026 年 12 月 5 日 |

LibreOffice 转 PDF 后的文本：

```text
项目名称
智慧园区
编号：T-2026-001

负责人
负责人：李四
日期：2026 年 12 月 5 日
```

![表格内变量替换结果](../screenshots/19-table-vars.png)

可以看到：

- 单元格中的 `{{项目名称}}` 被替换为“智慧园区”；
- `负责人：{{负责人}}` 只替换变量部分，前缀“负责人：”保留；
- 日期按 `date` 类型格式化为 `2026 年 12 月 5 日`；
- 表格边框、列宽没有重建。

## 6. 实现路径

```text
AnalyzeBytes
  └─ collectParagraphs
       └─ 遍历 w:tbl → w:tr → w:tc
            └─ 记录 tablePath [table, row, cell]
                 └─ paragraphText 拼接 w:t
                      └─ placeholder.Find
                           └─ Field + Occurrence

RenderBytes
  └─ 逐段落重新扫描
       └─ replaceInline
            ├─ 取占位符覆盖的 w:t 区间
            ├─ 重建 prefix run + value run + suffix run
            └─ 保留原 rPr（字体/字号/加粗）
```

关键代码：

- 表格遍历：`internal/docx/analyze.go` 的 `collectParagraphs`
- 字符区间：`paragraphText`
- 原位替换：`internal/docx/render.go` 的 `replaceInline`
- 表格变量回归：`TestRenderTableVariables`

## 7. Web / API 等价操作

### Web

1. 上传 `table-vars.docx`；
2. 打开表单，填写 7 个字段；
3. 点击「生成文档」；
4. 下载 `table-vars_已填.docx`。

### API

```http
POST /api/renders
Content-Type: application/json

{
  "templateId": "<id>",
  "values": {
    "任务单号": "T-2026-001",
    "日期": "2026-12-05",
    "创建人": "张三",
    "背景": "背景内容",
    "摘要": "摘要内容",
    "项目名称": "智慧园区",
    "负责人": "李四"
  }
}
```

返回 `application/vnd.openxmlformats-officedocument.wordprocessingml.document`。

## 8. 支持范围与边界

### 支持

- 普通单元格变量；
- 变量前后有固定文字；
- 跨 run 的变量；
- 合并单元格中的段落；
- 嵌套表格中的段落；
- 页眉/页脚中的表格；
- 同一变量在正文、表格、页眉页脚中重复出现。

### 不支持 / 注意

| 场景 | 行为 |
|---|---|
| 表格字段 `{{明细：表格}}` 单独放在单元格 | 替换整个最近的表格，生成新表；不是只填一格 |
| `{{` 在单元格 A、`}}` 在单元格 B | 不支持，按普通文本处理 |
| 内容控件（`w:sdt`）内的变量 | 当前不扫描 |
| 文本框（`w:txbxContent`）内的变量 | 当前不扫描 |
| 跨表格的占位符 | 不支持 |

如果只是“把某一格填上值”，请使用普通字符串变量；如果要“生成整张明细表”，请使用表格字段。

## 9. 回归验证

```bash
go test ./internal/docx -run TestRenderTableVariables -v
```

断言：

1. 输出文本包含“智慧园区”“负责人：李四”“编号：T-2026-001”；
2. 输出文本不包含 `{{`；
3. 重新扫描输出，`Placeholders == 0`。

## 10. 结论

Word 表格单元格中的普通变量可以替换，且保留原表格样式、前后缀文字和同一字段的多处复用。该能力已纳入自动化回归测试，不依赖人工检查。
