# HTTP API（v1.2）

Base：`http://127.0.0.1:8787/api`  
除文件下载外均为 JSON；错误统一 `{ ok:false, code, message, details? }`。

## 鉴权

`serve --token secret` 后，除 `/api/health` 与 `/api/openapi.json` 外都需要：

```http
Authorization: Bearer secret
```

Web 打开 `http://host:8787/?token=secret` 即可。

## OpenAPI

```http
GET /api/openapi.json
```

返回 OpenAPI 3.1 文档（含上传、合并、渲染、错误结构）。

## 健康检查

```http
GET /api/health
```

```json
{ "ok": true, "service": "docgen", "version": "1.2.0", "templates": 2 }
```

## 上传模板

```http
POST /api/templates
Content-Type: multipart/form-data
```

字段名 `files`，可重复；单文件 ≤ 20 MB，一次 ≤ 20 个，仅 `.docx`。

```bash
curl -X POST http://127.0.0.1:8787/api/templates \
  -F "files=@testdata/fixtures/basic.docx"
```

`201`：

```json
{
  "ok": true,
  "templates": [
    {
      "id": "b828cce1829494c4",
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
            { "part": "word/document.xml", "paragraph": 1, "start": 15, "end": 31, "raw": "{{任务单号}}", "context": "任务单号：{{任务单号}}" }
          ]
        }
      ],
      "warnings": [],
      "createdAt": "2026-12-05T10:00:00Z"
    }
  ]
}
```

模板会持久化到数据目录，重启后仍在。

## 列表 / 详情 / 删除

```http
GET    /api/templates
GET    /api/templates/{id}
DELETE /api/templates/{id}
```

- 列表：`{ "ok": true, "templates": [ ... ] }`
- 详情：`{ "ok": true, "template": { ... } }`
- 删除：`{ "ok": true }`

## 合并字段（多模板）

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
        { "part": "word/document.xml", "paragraph": 1, "raw": "{{任务单号}}", "templateId": "<id1>", "templateName": "立项申请.docx" }
      ]
    }
  ],
  "warnings": [],
  "conflicts": []
}
```

冲突：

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
- `Content-Disposition` 带 UTF-8 文件名

表格字段：

```json
{
  "明细": {
    "columns": ["项目", "金额"],
    "rows": [["A", "100"], ["B", "200"]]
  }
}
```

图片字段：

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

- 图片支持 png/jpeg/gif，≤ 20 MB；宽高可选，默认宽 240 等比；
- Web 编辑器会把图片转成 data URL 后提交；
- 富文本里的 `<a href="https://...">` 会写成真实 `w:hyperlink` 关系。

多模板：

```json
{ "templateIds": ["<id1>", "<id2>"], "values": { ... } }
```

- `200` + `application/zip`
- 每份 `<原名>_已填.docx`
- 任一失败整批失败，不返回半成品

校验：

- 类型冲突 → `422 SCHEMA_CONFLICT`
- 必填缺失 → `422 VALIDATION_ERROR`，`details` 为 `[{field, pointer, message}]`
- 渲染异常 → `500 RENDER_ERROR`

## 错误码

| HTTP | code | 场景 |
|---|---|---|
| 400 | `NO_FILE` / `NO_TEMPLATE` / `BAD_REQUEST` | 参数问题 |
| 404 | `TEMPLATE_NOT_FOUND` | id 不存在 |
| 413 | `FILE_TOO_LARGE` / `TOO_MANY_FILES` / `TOO_MANY_TEMPLATES` | 超限 |
| 422 | `UNSUPPORTED_TYPE` / `PARSE_ERROR` | 非 docx / 损坏 / 加密 |
| 422 | `SCHEMA_CONFLICT` / `VALIDATION_ERROR` | 合并冲突 / 必填 |
| 500 | `RENDER_ERROR` / `ZIP_ERROR` / `STORE_ERROR` | 内部错误 |

## 静态页面

非 `/api` 的 GET 返回内嵌 Web（`index.html` 兜底）。  
因此 `http://127.0.0.1:8787/` 就是 Web 界面，无需另外的静态服务器。
