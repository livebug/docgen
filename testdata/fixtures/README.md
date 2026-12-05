# 测试 docx

这里的 `.docx` 已提交到仓库，跑测试不需要安装 Python 或其它运行时。

| 文件 | 内容 |
|---|---|
| `basic.docx` | 5 个字段：任务单号、日期、创建人、背景（富文本）、摘要（段落）；含被 Word 拆成两个 run 的占位符；标题用于章节归属测试 |
| `advanced.docx` | 字符串单元格占位符、列表项、图片字段、标题、页眉页脚、重复字段、类型拼写错误（`字符传`）、空占位符、字段名含冒号（`备注：补充说明`） |
| `table.docx` | 在 basic 基础上增加块级表格字段 `{{明细：表格}}`，用于验证列/行生成 |
| `table-vars.docx` | Word 表格单元格内的普通变量（含同一单元格内前后文本），用于验证表格内变量替换 |

Go 测试：

- `internal/docx/analyze_test.go`：字段、类型、表格路径、章节、警告
- `internal/docx/render_test.go`：回填、富文本、页眉页脚
- `internal/merge/merge_test.go`：多模板同名字段合并
- `internal/store/store_test.go`：持久化

新增 fixture：用 Word/WPS 按 `{{字段名}}` / `{{字段名：类型}}` 写占位符，放到本目录，并在对应 `_test.go` 里补断言。
