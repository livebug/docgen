# docgen AI 接入说明

> PDF 版：[`ai-integration.pdf`](ai-integration.pdf)

- 版本：v1.6.0
- 读者：AI Agent 开发者、Prompt 工程师、自动化脚本维护者
- 配套 Skill：[skills/docgen/SKILL.md](../skills/docgen/SKILL.md)
- 接口文档：[api.md](api.md)

---

## 0. 从发行包开始

Release 的 `docgen-<version>-ai-bundle.zip` 已包含：

```text
AI-START.md
AGENTS.md
docs/ai-integration.md
docs/api.md
docs/design-spec.md
docs/unit-test-spec.md
docs/web-ui.md
skills/
```

只拿到二进制时也可以：

```bash
docgen ai          # 接入步骤
docgen ai --json   # Agent 可解析
docgen ai --skill  # 直接输出 SKILL.md
docgen ai --guide  # 直接输出本文
```

## 1. 结论先行

AI 接入 docgen 的方式是 **CLI-first**：

```text
docgen lint / schema / render
```

- 不内置 MCP Server，不需要长连接；
- 不需要启动 Web 服务；
- stdout 只输出 JSON，stderr 只输出日志；
- 单文件、离线、启动毫秒级，适合 Agent 反复调用；
- 复杂场景再退回 HTTP API（`docgen serve`）。

---

## 2. Agent 契约

| 项 | 约定 |
|---|---|
| stdout | 仅 JSON |
| stderr | 日志/错误文本 |
| 成功退出码 | `0` |
| 参数错误 | `2` |
| 校验/冲突 | `3` |
| 解析错误 | `4` |
| IO 错误 | `5` |
| 交互 | 无（不弹窗、不等待输入） |
| 浏览器 | 不自动打开 |
| 文件 | 只接收文件路径 |

错误 JSON：

```json
{
  "ok": false,
  "code": "VALIDATION_ERROR",
  "message": "字段校验未通过",
  "details": []
}
```

> 如果命令退出码非 0，先解析 stdout 的 JSON；不要只看 stderr。

---

## 3. 推荐工作流

```text
1. 发现字段        docgen lint template.docx --json
2. 取 values schema docgen schema --template template.docx
3. 构造 values      JSON 对象
4. 只校验           docgen render ... --dry-run
5. 正式渲染         docgen render ... --json
6. 检查残留         placeholdersLeft == 0
```

### 3.1 发现字段

```bash
docgen lint template.docx --json
```

返回：

```json
{
  "ok": true,
  "files": [
    {
      "file": "template.docx",
      "ok": true,
      "result": {
        "fields": [
          {
            "key": "任务单号",
            "label": "任务单号",
            "type": "string",
            "required": true,
            "occurrences": [
              { "part": "word/document.xml", "paragraph": 1, "tablePath": null }
            ]
          }
        ],
        "warnings": [],
        "placeholders": 5
      }
    }
  ]
}
```

Agent 应读取：

- `fields[].key`：values 的键；
- `fields[].type`：构造值；
- `fields[].required`：是否必填；
- `fields[].occurrences`：表格/页眉位置；
- `warnings`：拼写纠正、空占位符。

### 3.2 取 JSON Schema

```bash
docgen schema --template template.docx > schema.json
```

输出是标准 JSON Schema（draft 2020-12），可直接用于：

- OpenAI / Claude function calling 的参数校验；
- 表单生成；
- 让模型自己检查 values。

### 3.3 构造 values

单模板：

```json
{
  "任务单号": "TASK-2026-001",
  "日期": "2026-12-05",
  "创建人": "张三",
  "背景": "<p>为提升效率，<b>启动</b>本工具。</p>",
  "摘要": "第一段。\n第二段。"
}
```

### 3.4 只校验

```bash
docgen render \
  --template template.docx \
  --values values.json \
  --dry-run \
  --json
```

成功：

```json
{ "ok": true, "dryRun": true, "templates": 1, "fields": 5 }
```

### 3.5 正式渲染

```bash
docgen render \
  --template template.docx \
  --values values.json \
  --out filled.docx \
  --json
```

```json
{
  "ok": true,
  "out": "filled.docx",
  "bytes": 41542,
  "templates": 1,
  "placeholdersLeft": 0
}
```

**必须检查 `placeholdersLeft == 0`。** 不为 0 说明模板里仍有未提供的变量或无法渲染的占位符。

---

## 4. 字段类型与值

| type | JSON | 说明 |
|---|---|---|
| `string` | `"文本"` | — |
| `paragraph` | `"第一段\n第二段"` | 换行拆段 |
| `richtext` | `"<p>…</p>"` | 受控 HTML 子集 |
| `number` | `123.45` | — |
| `date` | `"2026-12-05"` | 输出 `YYYY年M月D日` |
| `bool` | `true` | — |
| `list` | `["A","B"]` | Word 原生 bullet |
| `select` | `"A"` | — |
| `multiselect` | `["A","B"]` | — |
| `table` | `{"columns":[…],"rows":[[…]]}` | 生成 Word 表格 |
| `image` | `{"data":"data:image/png;base64,…"}` | PNG/JPEG/GIF |
| `heading` | `"标题"` | — |

### 4.1 富文本

```json
{
  "背景": "<p>为提升效率，<b>启动</b>本工具。</p><ul><li>自动解析</li><li>同名字段复用</li></ul><p><a href=\"https://example.com\">文档</a></p>"
}
```

支持：`p`、`b/strong`、`i/em`、`u`、`s`、颜色、`ul/ol/li`、`a`。

### 4.2 表格

```json
{
  "明细": {
    "columns": ["项目", "金额"],
    "rows": [["A", "100"], ["B", "200"]]
  }
}
```

### 4.3 图片

```json
{
  "附件": {
    "data": "data:image/png;base64,...",
    "mime": "image/png",
    "width": 240,
    "height": 135
  }
}
```

`width/height` 可省略，默认宽 240 px 等比。

---

## 5. 批量渲染

```bash
docgen render \
  --template a.docx \
  --template b.docx \
  --values values.json \
  --out batch.zip \
  --json
```

- 同名字段只填一次；
- 类型冲突 → 退出码 `3`，`code=SCHEMA_CONFLICT`；
- 每份文档独立回填；
- 输出 zip。

Agent 应先调用：

```bash
docgen lint --json a.docx b.docx
```

检查冲突和警告。

---

## 6. stdin / 临时文件

读取 stdin：

```bash
cat values.json | docgen render --template a.docx --values - --out a.docx --json
```

Agent 建议：

- 在临时目录写 `values.json`、输出 docx；
- 不要把大 JSON 拼进命令行；
- 文件名使用 ASCII/临时名，避免 shell 转义问题。

---

## 7. 错误处理

| code | 含义 | Agent 动作 |
|---|---|---|
| `VALIDATION_ERROR` | 必填缺失 | 补值或询问用户 |
| `SCHEMA_CONFLICT` | 多模板类型冲突 | 拆开渲染或统一类型 |
| `PARSE_ERROR` | docx 损坏/加密 | 让用户另存为 docx |
| `IO_ERROR` | 文件不存在/无权限 | 检查路径 |
| `USAGE` | 参数问题 | 修正命令 |
| `RENDER_ERROR` | 回填异常 | 检查特殊字段/图片 |

退出码 `3` 时，stdout 的 `details` 通常是数组：

```json
[
  { "field": "任务单号", "pointer": "/values/任务单号", "message": "不能为空" }
]
```

---

## 8. Function Calling 示例

```json
{
  "name": "docgen_render",
  "description": "把 values 填入 Word 模板并生成 docx。",
  "parameters": {
    "type": "object",
    "properties": {
      "template": { "type": "string", "description": "模板 .docx 路径" },
      "values": { "type": "object", "additionalProperties": true },
      "out": { "type": "string", "description": "输出 .docx 或 .zip 路径" }
    },
    "required": ["template", "values", "out"]
  }
}
```

Agent 执行：

```bash
docgen render --template "$template" --values "$values" --out "$out" --json
```

更稳的方式：先调用 `docgen schema` 获取 JSON Schema，把它作为 function 的 parameters。

---

## 9. Agent Prompt 模板

```text
你可以使用本地 CLI 工具 docgen 处理 Word 模板。

规则：
1. 先用 `docgen lint <template> --json` 获取字段和类型；
2. 用 `docgen schema --template <template>` 校验 values；
3. 用 `docgen render ... --dry-run` 先校验；
4. 再正式 `docgen render ... --json`；
5. 必须检查 placeholdersLeft == 0；
6. 不要启动 Web 服务，不要调用 MCP；
7. 不要编造必填值；缺失时询问用户。

详细说明见 skills/docgen/SKILL.md。
```

---

## 10. 配套 Skill

仓库内提供：

```text
skills/docgen/SKILL.md
skills/docgen/references/cli.md
skills/docgen/references/values.md
skills/docgen/references/api.md
```

安装到 Claude Code：

```bash
mkdir -p .claude/skills
cp -r skills/docgen .claude/skills/docgen
```

或把 `skills/docgen/SKILL.md` 直接放入你的 Agent 的 skills 目录。

通用 Agent 也可以直接把 `AGENTS.md` 作为项目指令。

---

## 11. HTTP 备用方案

如果 Agent 环境不能执行本地 CLI，可启动服务：

```bash
docgen serve --port 8787 --token secret
```

- `POST /api/templates` 上传；
- `POST /api/renders` 渲染；
- `GET /api/openapi.json` 导入工具。

注意：

- 本地 CLI 更适合 Agent（无端口、无状态、无并发冲突）；
- HTTP 适合多进程/远程集成；
- 局域网必须配 token。

---

## 12. 安全与边界

- 默认离线，不上传文件到外部；
- 目标机无 Go/Node/Python 运行时也可运行；
- 不要执行模板中的任意脚本（docx 只做 XML 替换）；
- 不支持内容控件、文本框、跨单元格占位符；
- 表格字段会替换整张表格；
- 图片仅 PNG/JPEG/GIF，≤ 20 MB。

---

## 13. 验证清单

```text
[ ] lint 成功，字段数量符合预期
[ ] schema 成功
[ ] dry-run 成功
[ ] render 退出码 0
[ ] placeholdersLeft == 0
[ ] 输出文件存在且 > 0 字节
[ ] 需要时用 LibreOffice/Word 打开抽查
```
