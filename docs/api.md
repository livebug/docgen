# HTTP API

> Base URL（开发）：`http://127.0.0.1:8787/api`
> 所有响应为 JSON，文件下载除外；错误统一为 `{ ok:false, code, message, details? }`。

## 约定

- 只监听 `127.0.0.1`，默认无鉴权；CORS 允许所有来源（本地工具）。
- 上传限制：单文件 ≤ 20 MB、单次 ≤ 20 个文件、仅 `.docx`。
- 模板保存在内存中，重启 API 后丢失，需要重新上传。
- 时间使用 ISO 8601；文件名用 `filename*=UTF-8''` 编码。
- 值对象 `values` 的 key 用字段 `key`（归一化名称），value 类型见下表。

| 类型 | values 形态 | 示例 |
|---|---|---|
| string / paragraph / heading | string | `"TASK-2026-001"` |
| number | number 或数字字符串 | `123` |
| date | `YYYY-MM-DD` | `"2026-12-05"` |
| bool | boolean | `true` |
| select | string | `"选项A"` |
| multiselect | string[] | `["A","B"]` |
| list | string[] | `["条目一","条目二"]` |
| richtext | HTML 字符串（受控子集） | `"<p>带 <b>格式</b></p>"` |
| table / image | 暂未实现渲染 | — |

## 健康检查

```http
GET /api/health
```

```json
{ "ok": true, "service": "docgen", "version": "0.2.0-dev", "templates": 3 }
```

## 上传模板

```http
POST /api/templates
Content-Type: multipart/form-data
```

字段名：`files`（可重复）。

```bash
curl -X POST http://127.0.0.1:8787/api/templates \
  -F "files=@testdata/fixtures/basic.docx" \
  -F "files=@testdata/fixtures/advanced.docx"
```

`201 Created`：

```json
{
  "ok": true,
  "templates": [
    {
      "id": "23e04c82-921e-424e-bcd0-c1712ae3053f",
      "name": "basic.docx",
      "fieldCount": 5,
      "placeholders": 5,
      "fields": [
        {
          "key": "任务单号",
          "label": "任务单号",
          "type": "string",
          "typeName": "字符串",
          "control": "input",
          "required": true,
          "occurrences": [
            {
              "part": "word/document.xml",
              "paragraph": 1,
              "tablePath": [],
              "heading": "立项申请",
              "start": 5,
              "end": 13,
              "raw": "{{任务单号}}",
              "context": "任务单号：{{任务单号}}  日期：{{日期：日期}}"
            }
          ]
        }
      ],
      "warnings": [],
      "createdAt": "2026-12-05T05:20:00.000Z"
    }
  ]
}
```

## 模板列表 / 详情 / 删除

```http
GET    /api/templates
GET    /api/templates/{id}
DELETE /api/templates/{id}
```

`GET /api/templates` → `{ "ok": true, "templates": [ ... ] }`
`GET /api/templates/{id}` → `{ "ok": true, "template": { ... } }`
`DELETE` → `{ "ok": true }`

## 合并字段模型（多模板）

```http
POST /api/schemas/merge
Content-Type: application/json

{ "templateIds": ["<id1>", "<id2>"] }
```

```json
{
  "ok": true,
  "templates": [
    { "id": "<id1>", "name": "立项申请.docx" },
    { "id": "<id2>", "name": "立项申请-研发.docx" }
  ],
  "fields": [
    {
      "key": "任务单号",
      "label": "任务单号",
      "type": "string",
      "typeName": "字符串",
      "control": "input",
      "required": true,
      "templateIds": ["<id1>", "<id2>"],
      "occurrences": [
        { "part": "word/document.xml", "paragraph": 1, "raw": "{{任务单号}}", "templateId": "<id1>", "templateName": "立项申请.docx" },
        { "part": "word/document.xml", "paragraph": 1, "raw": "{{任务单号}}", "templateId": "<id2>", "templateName": "立项申请-研发.docx" }
      ]
    }
  ],
  "warnings": [],
  "conflicts": []
}
```

冲突示例：

```json
{
  "conflicts": [
    {
      "key": "金额",
      "label": "金额",
      "types": [
        { "templateId": "a", "templateName": "A.docx", "type": "number", "typeName": "数字" },
        { "templateId": "b", "templateName": "B.docx", "type": "image", "typeName": "图片" }
      ]
    }
  ]
}
```

规则：

- 同名 key 去重（忽略英文大小写与多余空格）；
- `string` 让位于具体类型；`paragraph ↔ richtext → richtext`；
- 其余不兼容类型进入 `conflicts`，**阻断批量渲染**。

## 渲染

```http
POST /api/renders
Content-Type: application/json
```

单模板：

```json
{
  "templateId": "<id>",
  "values": {
    "任务单号": "TASK-2026-001",
    "日期": "2026-12-05",
    "创建人": "张三",
    "背景": "<p>为提升效率，<b>启动</b>本工具。</p>",
    "摘要": "第一段。\n第二段。"
  }
}
```

- `200` + `application/vnd.openxmlformats-officedocument.wordprocessingml.document`
- `Content-Disposition: attachment; filename*=UTF-8''...`

多模板（批量）：

```json
{
  "templateIds": ["<id1>", "<id2>"],
  "values": { "任务单号": "T1", "日期": "2026-12-05", "创建人": "张三", "背景": "<p>富文本</p>", "摘要": "摘要" }
}
```

- `200` + `application/zip`
- zip 内每份文件名 `<原名>_已填.docx`（UTF-8 标志位）
- 任一模板失败则整批失败，不返回半成品

### 校验

- 字段类型冲突 → `422 SCHEMA_CONFLICT`，`details` 为冲突列表；
- 必填缺失 → `422 VALIDATION_ERROR`，`details` 为 `[{ field, pointer, message }]`；
- 渲染异常 → `500 RENDER_ERROR`。

## 错误码

| HTTP | code | 场景 |
|---|---|---|
| 400 | `NO_FILE` | 上传未带文件 |
| 400 | `NO_TEMPLATE` | 渲染未带模板 id |
| 404 | `TEMPLATE_NOT_FOUND` | id 不存在或已重启 |
| 413 | `FILE_TOO_LARGE` / `TOO_MANY_FILES` / `TOO_MANY_TEMPLATES` | 超出限制 |
| 422 | `UNSUPPORTED_TYPE` | 非 `.docx` |
| 422 | `PARSE_ERROR` | docx 损坏/加密/非法 |
| 422 | `SCHEMA_CONFLICT` | 多模板字段类型冲突 |
| 422 | `VALIDATION_ERROR` | 必填缺失 |
| 500 | `RENDER_ERROR` | 回填失败 |

## curl 全流程

```bash
# 1. 上传
curl -s -X POST http://127.0.0.1:8787/api/templates \
  -F "files=@testdata/fixtures/basic.docx" > /tmp/up.json

# 2. 取 id
ID=$(python3 -c "import json;print(json.load(open('/tmp/up.json'))['templates'][0]['id'])")

# 3. 渲染
curl -X POST http://127.0.0.1:8787/api/renders \
  -H 'Content-Type: application/json' \
  -d "{\"templateId\":\"$ID\",\"values\":{\"任务单号\":\"T1\",\"日期\":\"2026-12-05\",\"创建人\":\"张三\",\"背景\":\"<p>富文本</p>\",\"摘要\":\"摘要\"}}" \
  -o /tmp/filled.docx
```

## 待补

- OpenAPI / Swagger UI
- `capabilities`、values JSON Schema、`llms.txt`
- API Token 与局域网访问
- 持久化（当前内存存储）
