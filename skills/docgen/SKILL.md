---
name: docgen
description: Fill local Word .docx templates with docgen. Use when a task needs to inspect template placeholders, derive a values schema, validate or render a Word template, batch-fill multiple templates, or automate .docx generation from an AI/CLI workflow.
---

# docgen

本地 Word 模板填充工具。输入带 `{{字段名}}` / `{{字段名：类型}}` 的 `.docx`，把 JSON values 原位写回，输出新的 `.docx`；多模板输出 zip。

## 何时使用

- 用户给了一份 Word 模板，需要看有哪些变量；
- 需要按字段填一份或多份 Word；
- 需要让 AI 自动生成 docx，但不想接 MCP/服务；
- 需要校验 values、定位表格/页眉里的变量。

**CLI-first，不要启动 Web/MCP**，除非用户明确要求接口/页面。

## 先拿说明

```bash
docgen ai          # 接入步骤
docgen ai --json   # Agent 可解析
docgen ai --skill  # 本文件
docgen ai --guide  # AI 接入说明
```

Release 的 `docgen-<version>-ai-bundle.zip` 已包含本 Skill 与 AI/接口文档。

## 黄金流程

```bash
# 1. 发现字段
docgen lint template.docx --json

# 2. 取 values 的 JSON Schema
docgen schema --template template.docx

# 3. 先校验
docgen render --template template.docx --values values.json --dry-run --json

# 4. 正式渲染
docgen render --template template.docx --values values.json --out filled.docx --json
```

必须检查最终 JSON 的 `placeholdersLeft == 0`。  
如果非 0，说明还有变量没提供，或占位符在当前实现中不可渲染。

## 退出码

| 退出码 | 含义 | 动作 |
|---|---|---|
| 0 | 成功 | 继续 |
| 2 | 参数错误 | 修命令 |
| 3 | 校验/冲突 | 补 values 或拆模板 |
| 4 | 解析失败 | 检查 docx 是否损坏/加密 |
| 5 | IO 错误 | 检查路径/权限 |

stdout 只输出 JSON；stderr 是日志。错误也是 JSON：

```json
{ "ok": false, "code": "VALIDATION_ERROR", "message": "...", "details": [] }
```

## 值格式

```json
{
  "任务单号": "T-2026-001",
  "日期": "2026-12-05",
  "背景": "<p>加粗 <b>B</b></p><ul><li>A</li></ul>",
  "摘要": "第一段\n第二段",
  "明细": {
    "columns": ["项目", "金额"],
    "rows": [["A", "100"], ["B", "200"]]
  },
  "附件": {
    "data": "data:image/png;base64,...",
    "mime": "image/png",
    "width": 240,
    "height": 135
  }
}
```

字段类型以 `lint` 的 `type` 为准：

- `string` / `heading` → 字符串
- `paragraph` → 多行字符串
- `richtext` → 受控 HTML
- `number` → 数字
- `date` → `YYYY-MM-DD`
- `bool` → true/false
- `list` / `multiselect` → string[]
- `table` → `{columns, rows}`
- `image` → data URL / base64 对象

## 规则

1. **先 lint 再构造 values**，不要猜字段名。
2. **不要编造必填值**；缺失时询问用户。
3. 输出文件不要覆盖模板，用新路径。
4. 文件名含中文/空格时，命令行加引号。
5. 批量用重复 `--template`，输出 `.zip`。
6. 多模板类型冲突（`SCHEMA_CONFLICT`）时不要硬渲染，先拆开或统一类型。
7. 表格字段会替换整张最近表格；普通单元格变量才只替换单元格。
8. 富文本只支持受控子集：`p/b/i/u/s/ul/ol/li/a/span`，不支持图片/表格嵌套。

## 批量

```bash
docgen render \
  --template a.docx \
  --template b.docx \
  --values values.json \
  --out batch.zip \
  --json
```

同名字段只填一次；冲突会以退出码 3 拒绝。

## 从 stdin 读

```bash
cat values.json | docgen render --template a.docx --values - --out a.docx --json
```

## 参考

- `references/cli.md`：命令细节
- `references/values.md`：字段/值/表格/图片
- `references/api.md`：HTTP 备用方案
- 仓库文档：`docs/ai-integration.md`、`docs/api.md`
